package nfsserver

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/stackitcloud/stackit-sdk-go/core/oapierror"
	sfs "github.com/stackitcloud/stackit-sdk-go/services/sfs/v1api"
	"github.com/stackitcloud/stackit-sdk-go/services/sfs/v1api/wait"

	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/conversion"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/core"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/utils"
	listplanmodifierUtils "github.com/stackitcloud/terraform-provider-stackit/stackit/internal/utils/planmodifiers/listplanmodifier"
	stringplanmodifierUtils "github.com/stackitcloud/terraform-provider-stackit/stackit/internal/utils/planmodifiers/stringplanmodifier"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/validate"
)

var (
	_ resource.Resource                = &nfsServerResource{}
	_ resource.ResourceWithImportState = &nfsServerResource{}
	_ resource.ResourceWithConfigure   = &nfsServerResource{}
	_ resource.ResourceWithModifyPlan  = &nfsServerResource{}
)

type Model struct {
	Id                     types.String   `tfsdk:"id"` // needed by TF
	ProjectId              types.String   `tfsdk:"project_id"`
	Region                 types.String   `tfsdk:"region"`
	NfsServerId            types.String   `tfsdk:"nfs_server_id"`
	Name                   types.String   `tfsdk:"name"`
	AvailabilityZone       types.String   `tfsdk:"availability_zone"`
	Description            types.String   `tfsdk:"description"`
	Labels                 types.Map      `tfsdk:"labels"`
	Network                types.Object   `tfsdk:"network"`
	ResourcePoolEncryption types.Object   `tfsdk:"resource_pool_encryption"`
	Timeouts               timeouts.Value `tfsdk:"timeouts"`
}

type NetworkModel struct {
	Address types.String `tfsdk:"address"`
	Vpc     types.Object `tfsdk:"vpc"`
	Sna     types.Object `tfsdk:"sna"`
}

type NetworkTargetModel struct {
	Id types.String `tfsdk:"id"`
}

type ResourcePoolEncryptionModel struct {
	PlatformManaged types.Object `tfsdk:"platform_managed"`
	Kmip            types.Object `tfsdk:"kmip"`
}

type KmipModel struct {
	PrimaryKeyServers      types.List   `tfsdk:"primary_key_servers"`
	SecondaryKeyServers    types.List   `tfsdk:"secondary_key_servers"`
	ServerCaCerts          types.List   `tfsdk:"server_ca_certs"`
	ServerCaCertProperties types.List   `tfsdk:"server_ca_cert_properties"`
	ClientIdentity         types.Object `tfsdk:"client_identity"`
}

type ClientIdentityModel struct {
	Cert                types.String `tfsdk:"cert"`
	PrivateKeyWo        types.String `tfsdk:"private_key_wo"`
	PrivateKeyWoVersion types.Int64  `tfsdk:"private_key_wo_version"`
	ExpiresAt           types.String `tfsdk:"expires_at"`
	IssuerName          types.String `tfsdk:"issuer_name"`
	SubjectName         types.String `tfsdk:"subject_name"`
}

type CertPropertiesModel struct {
	ExpiresAt   types.String `tfsdk:"expires_at"`
	IssuerName  types.String `tfsdk:"issuer_name"`
	SubjectName types.String `tfsdk:"subject_name"`
}

var (
	networkTargetTypes = map[string]attr.Type{
		"id": types.StringType,
	}

	networkTypes = map[string]attr.Type{
		"address": types.StringType,
		"vpc":     types.ObjectType{AttrTypes: networkTargetTypes},
		"sna":     types.ObjectType{AttrTypes: networkTargetTypes},
	}

	platformManagedTypes = map[string]attr.Type{}

	certPropertiesTypes = map[string]attr.Type{
		"expires_at":   types.StringType,
		"issuer_name":  types.StringType,
		"subject_name": types.StringType,
	}

	clientIdentityTypes = map[string]attr.Type{
		"cert":                   types.StringType,
		"private_key_wo":         types.StringType,
		"private_key_wo_version": types.Int64Type,
		"expires_at":             types.StringType,
		"issuer_name":            types.StringType,
		"subject_name":           types.StringType,
	}

	kmipTypes = map[string]attr.Type{
		"primary_key_servers":       types.ListType{ElemType: types.StringType},
		"secondary_key_servers":     types.ListType{ElemType: types.StringType},
		"server_ca_certs":           types.ListType{ElemType: types.StringType},
		"server_ca_cert_properties": types.ListType{ElemType: types.ObjectType{AttrTypes: certPropertiesTypes}},
		"client_identity":           types.ObjectType{AttrTypes: clientIdentityTypes},
	}

	resourcePoolEncryptionTypes = map[string]attr.Type{
		"platform_managed": types.ObjectType{AttrTypes: platformManagedTypes},
		"kmip":             types.ObjectType{AttrTypes: kmipTypes},
	}
)

func NewNFSServerResource() resource.Resource {
	return &nfsServerResource{}
}

type nfsServerResource struct {
	client       sfs.DefaultAPI
	providerData core.ProviderData
}

func (r *nfsServerResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) { //nolint:gocritic // defined by terraform api
	var configModel Model
	// skip initial empty configuration to avoid follow-up errors
	if req.Config.Raw.IsNull() {
		return
	}

	resp.Diagnostics.Append(req.Config.Get(ctx, &configModel)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var planModel Model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &planModel)...)
	if resp.Diagnostics.HasError() {
		return
	}

	utils.AdaptRegion(ctx, configModel.Region, &planModel.Region, r.providerData.GetRegion(), resp)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.Plan.Set(ctx, planModel)...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *nfsServerResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_sfs_nfs_server"
}

func (r *nfsServerResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	providerData, clients, ok := core.ParseProviderData(ctx, req.ProviderData, &resp.Diagnostics)
	if !ok {
		return
	}

	r.providerData = providerData
	r.client = clients.SfsV1Client

	tflog.Info(ctx, "SFS client configured")
}

func (r *nfsServerResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	description := "SFS NFS server resource schema. Must have a `region` specified in the provider configuration."
	clientIdentityUnchanged := stringplanmodifierUtils.UnchangedPaths(
		path.MatchRoot("resource_pool_encryption").AtName("kmip").AtName("client_identity").AtName("cert"),
		path.MatchRoot("resource_pool_encryption").AtName("kmip").AtName("client_identity").AtName("private_key_wo_version"),
	)

	resp.Schema = schema.Schema{
		MarkdownDescription: description,
		Description:         description,
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Terraform's internal resource ID. It is structured as \"`project_id`,`region`,`nfs_server_id`\".",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"project_id": schema.StringAttribute{
				Description: "STACKIT project ID to which the NFS server is associated.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					validate.UUID(),
					validate.NoSeparator(),
				},
			},
			"region": schema.StringAttribute{
				Description: "The resource region. If not defined, the provider region is used.",
				Optional:    true,
				// must be computed to allow for storing the override value from the provider
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"nfs_server_id": schema.StringAttribute{
				Description: "NFS server ID.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					validate.UUID(),
					validate.NoSeparator(),
				},
			},
			"name": schema.StringAttribute{
				Description: "Name of the NFS server.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"availability_zone": schema.StringAttribute{
				Description: "Availability zone.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"description": schema.StringAttribute{
				Description: "Description of the NFS server.",
				Optional:    true,
			},
			"labels": schema.MapAttribute{
				Description: "Labels are key-value string pairs which can be attached to the resource.",
				ElementType: types.StringType,
				Optional:    true,
				Validators:  validate.LabelValidators(),
			},
			"network": schema.SingleNestedAttribute{
				Description: "Network configuration for the NFS server. Exactly one of `vpc` or `sna` must be set.",
				Required:    true,
				Attributes: map[string]schema.Attribute{
					"address": schema.StringAttribute{
						Description: "IP address of the NFS server. May be unset until a resource pool is attached to the NFS server.",
						Computed:    true,
					},
					"vpc": schema.SingleNestedAttribute{
						Description: "VPC network configuration. Mutually exclusive with `sna`.",
						Optional:    true,
						PlanModifiers: []planmodifier.Object{
							objectplanmodifier.RequiresReplace(),
						},
						Validators: []validator.Object{
							objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("sna")),
						},
						Attributes: map[string]schema.Attribute{
							"id": schema.StringAttribute{
								Description: "ID of the VPC to use. Must be part of the project in which the NFS server is created.",
								Required:    true,
								PlanModifiers: []planmodifier.String{
									stringplanmodifier.RequiresReplace(),
								},
								Validators: []validator.String{
									validate.UUID(),
								},
							},
						},
					},
					"sna": schema.SingleNestedAttribute{
						Description: "SNA (STACKIT Network Area) network configuration. Mutually exclusive with `vpc`.",
						Optional:    true,
						PlanModifiers: []planmodifier.Object{
							objectplanmodifier.RequiresReplace(),
						},
						Validators: []validator.Object{
							objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("vpc")),
						},
						Attributes: map[string]schema.Attribute{
							"id": schema.StringAttribute{
								Description: "ID of the SNA to use.",
								Required:    true,
								PlanModifiers: []planmodifier.String{
									stringplanmodifier.RequiresReplace(),
								},
								Validators: []validator.String{
									validate.UUID(),
								},
							},
						},
					},
				},
			},
			"resource_pool_encryption": schema.SingleNestedAttribute{
				Description: "Resource pool encryption configuration for the NFS server. Exactly one of `platform_managed` or `kmip` must be set when configured. If omitted, the API defaults to `platform_managed`.",
				Optional:    true,
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplaceIf(
						func(ctx context.Context, req planmodifier.ObjectRequest, resp *objectplanmodifier.RequiresReplaceIfFuncResponse) {
							if req.StateValue.IsNull() || req.PlanValue.IsUnknown() {
								return
							}

							stateHasKmip := hasKmipEncryption(ctx, req.StateValue)
							planHasKmip := hasKmipEncryption(ctx, req.PlanValue)
							resp.RequiresReplace = stateHasKmip != planHasKmip
						},
						"Switching between platform-managed and KMIP encryption requires replacing the NFS server.",
						"Switching between platform-managed and KMIP encryption requires replacing the NFS server.",
					),
				},
				Attributes: map[string]schema.Attribute{
					"platform_managed": schema.SingleNestedAttribute{
						Description: "Use platform-managed encryption keys. Mutually exclusive with `kmip`.",
						Optional:    true,
						Validators: []validator.Object{
							objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("kmip")),
						},
						Attributes: map[string]schema.Attribute{},
					},
					"kmip": schema.SingleNestedAttribute{
						Description: "KMIP (Key Management Interoperability Protocol) encryption configuration. Mutually exclusive with `platform_managed`.",
						Optional:    true,
						Validators: []validator.Object{
							objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("platform_managed")),
						},
						Attributes: map[string]schema.Attribute{
							"primary_key_servers": schema.ListAttribute{
								Description: "List of primary KMIP key server addresses.",
								ElementType: types.StringType,
								Required:    true,
								PlanModifiers: []planmodifier.List{
									listplanmodifier.RequiresReplace(),
								},
								Validators: []validator.List{
									listvalidator.SizeAtLeast(1),
								},
							},
							"secondary_key_servers": schema.ListAttribute{
								Description: "Optional list of secondary KMIP key server addresses.",
								ElementType: types.StringType,
								Optional:    true,
							},
							"server_ca_certs": schema.ListAttribute{
								Description: "List of PEM-encoded root CA certificates used to trust the KMIP servers.",
								ElementType: types.StringType,
								Required:    true,
								Validators: []validator.List{
									listvalidator.SizeAtLeast(1),
								},
							},
							"server_ca_cert_properties": schema.ListNestedAttribute{
								Description: "Metadata of the configured KMIP server CA certificates returned by the API.",
								Computed:    true,
								PlanModifiers: []planmodifier.List{
									listplanmodifierUtils.UseStateForUnknownIf(
										listplanmodifierUtils.ListUnchanged(
											path.Root("resource_pool_encryption").AtName("kmip").AtName("server_ca_certs"),
										),
										"sets `UseStateForUnknown` only if `server_ca_certs` has not changed",
									),
								},
								NestedObject: schema.NestedAttributeObject{
									Attributes: map[string]schema.Attribute{
										"expires_at": schema.StringAttribute{
											Description: "Timestamp of the certificate expiry time (RFC3339).",
											Computed:    true,
										},
										"issuer_name": schema.StringAttribute{
											Description: "Distinguished name of the certificate issuer.",
											Computed:    true,
										},
										"subject_name": schema.StringAttribute{
											Description: "Distinguished name of the public key owner.",
											Computed:    true,
										},
									},
								},
							},
							"client_identity": schema.SingleNestedAttribute{
								Description: "Client certificate and write-only private key used to authenticate against the KMIP servers.",
								Required:    true,
								Attributes: map[string]schema.Attribute{
									"cert": schema.StringAttribute{
										Description: "PEM-encoded client certificate.",
										Required:    true,
										Validators: []validator.String{
											stringvalidator.LengthAtLeast(1),
										},
									},
									"private_key_wo": schema.StringAttribute{
										Description: "PEM-encoded private key belonging to the client certificate. Write-only: never stored in Terraform state and never returned by the API. To rotate the key, update this value and increment `private_key_wo_version`. Changing this field alone will NOT trigger an update.",
										Required:    true,
										WriteOnly:   true,
										Sensitive:   true,
										Validators: []validator.String{
											stringvalidator.LengthAtLeast(1),
										},
									},
									"private_key_wo_version": schema.Int64Attribute{
										Description: "User-managed rotation counter for `private_key_wo`. Must be incremented every time `private_key_wo` changes so Terraform triggers an update. Changing `private_key_wo` alone will NOT trigger an update because it is write-only and never stored in state.",
										Required:    true,
										Validators: []validator.Int64{
											int64validator.AtLeast(1),
										},
									},
									"expires_at": schema.StringAttribute{
										Description: "Timestamp of the client certificate expiry time (RFC3339).",
										Computed:    true,
										PlanModifiers: []planmodifier.String{
											stringplanmodifierUtils.UseStateForUnknownIf(
												clientIdentityUnchanged,
												"sets `UseStateForUnknown` only if `cert` and `private_key_wo_version` have not changed",
											),
										},
									},
									"issuer_name": schema.StringAttribute{
										Description: "Distinguished name of the client certificate issuer.",
										Computed:    true,
										PlanModifiers: []planmodifier.String{
											stringplanmodifierUtils.UseStateForUnknownIf(
												clientIdentityUnchanged,
												"sets `UseStateForUnknown` only if `cert` and `private_key_wo_version` have not changed",
											),
										},
									},
									"subject_name": schema.StringAttribute{
										Description: "Distinguished name of the client certificate public key owner.",
										Computed:    true,
										PlanModifiers: []planmodifier.String{
											stringplanmodifierUtils.UseStateForUnknownIf(
												clientIdentityUnchanged,
												"sets `UseStateForUnknown` only if `cert` and `private_key_wo_version` have not changed",
											),
										},
									},
								},
							},
						},
					},
				},
			},
			"timeouts": timeouts.AttributesAll(ctx),
		},
	}
}

func (r *nfsServerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) { //nolint:gocritic // function signature required by Terraform
	var planModel Model

	diags := req.Plan.Get(ctx, &planModel)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var configModel Model

	diags = req.Config.Get(ctx, &configModel)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	waiterTimeout := wait.CreateNFSServerWaitHandler(ctx, r.client, "", "", "").GetTimeout() //nolint:tfctxinit,tfwriteid // false positive - only called to read the default wait handler timeout
	createTimeout, diags := planModel.Timeouts.Create(ctx, waiterTimeout+core.DefaultTimeoutMargin)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := context.WithTimeout(ctx, createTimeout)
	defer cancel()

	projectId := planModel.ProjectId.ValueString()
	region := planModel.Region.ValueString()
	ctx = tflog.SetField(ctx, "project_id", projectId)
	ctx = tflog.SetField(ctx, "region", region)

	ctx = core.InitProviderContext(ctx)

	payload, err := toCreatePayload(ctx, &planModel, &configModel)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error creating NFS server", fmt.Sprintf("Cannot create payload: %v", err))
		return
	}

	createResp, err := r.client.CreateNFSServer(ctx, projectId, region).
		CreateNFSServerPayload(*payload).
		Execute()
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error creating NFS server", fmt.Sprintf("Calling API: %v", err))
		return
	}

	ctx = core.LogResponse(ctx)

	if createResp == nil || createResp.NfsServer.Id == "" {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error creating NFS server", "Calling API: Incomplete response (id missing)")
		return
	}

	nfsServerId := createResp.NfsServer.Id

	ctx = utils.SetAndLogStateFields(ctx, &resp.Diagnostics, &resp.State, map[string]any{
		"project_id":    projectId,
		"region":        region,
		"nfs_server_id": nfsServerId,
	})
	if resp.Diagnostics.HasError() {
		return
	}

	waitResp, err := wait.CreateNFSServerWaitHandler(ctx, r.client, projectId, region, nfsServerId).
		WaitWithContext(ctx)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error creating NFS server",
			fmt.Sprintf("NFS server creation waiting: %v%s", err, utils.TimeoutHint(ctx, "create", createTimeout)))
		return
	}

	if waitResp == nil || waitResp.NfsServer.Id == "" {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error creating NFS server", "Response did not contain an ID")
		return
	}

	ctx = tflog.SetField(ctx, "nfs_server_id", waitResp.NfsServer.Id)

	err = mapFields(ctx, region, &waitResp.NfsServer, &planModel)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error creating NFS server", fmt.Sprintf("Processing API payload: %v", err))
		return
	}

	diags = resp.State.Set(ctx, planModel)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "SFS NFS server created")
}

func (r *nfsServerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) { //nolint:gocritic // function signature required by Terraform
	var model Model

	diags := req.State.Get(ctx, &model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	readTimeout, diags := model.Timeouts.Read(ctx, core.DefaultOperationTimeout)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()

	projectId := model.ProjectId.ValueString()

	nfsServerId := model.NfsServerId.ValueString()
	if nfsServerId == "" {
		// Resource not yet created; ID is unknown.
		resp.State.RemoveResource(ctx)
		return
	}

	region := r.providerData.GetRegionWithOverride(model.Region)
	ctx = tflog.SetField(ctx, "project_id", projectId)
	ctx = tflog.SetField(ctx, "nfs_server_id", nfsServerId)
	ctx = tflog.SetField(ctx, "region", region)

	ctx = core.InitProviderContext(ctx)

	response, err := r.client.GetNFSServer(ctx, projectId, region, nfsServerId).Execute()
	if err != nil {
		if openapiError, ok := errors.AsType[*oapierror.GenericOpenAPIError](err); ok {
			if openapiError.StatusCode == http.StatusNotFound || openapiError.StatusCode == http.StatusGone {
				resp.State.RemoveResource(ctx)
				return
			}
		}

		core.LogAndAddError(ctx, &resp.Diagnostics, "Error reading NFS server", fmt.Sprintf("Calling API: %v", err))

		return
	}

	ctx = core.LogResponse(ctx)

	if response == nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error reading NFS server", "Calling API: empty response")
		return
	}

	err = mapFields(ctx, region, &response.NfsServer, &model)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error reading NFS server", fmt.Sprintf("Processing API payload: %v", err))
		return
	}

	diags = resp.State.Set(ctx, model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "SFS NFS server read")
}

func (r *nfsServerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) { //nolint:gocritic // function signature required by Terraform
	var planModel Model

	diags := req.Plan.Get(ctx, &planModel)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var stateModel Model

	diags = req.State.Get(ctx, &stateModel)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var configModel Model

	diags = req.Config.Get(ctx, &configModel)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	waiterTimeout := wait.UpdateNFSServerWaitHandler(ctx, r.client, "", "", "").GetTimeout() //nolint:tfctxinit // false positive - only called to read the default wait handler timeout
	updateTimeout, diags := planModel.Timeouts.Update(ctx, waiterTimeout+core.DefaultTimeoutMargin)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := context.WithTimeout(ctx, updateTimeout)
	defer cancel()

	projectId := planModel.ProjectId.ValueString()
	nfsServerId := planModel.NfsServerId.ValueString()
	region := planModel.Region.ValueString()
	ctx = tflog.SetField(ctx, "project_id", projectId)
	ctx = tflog.SetField(ctx, "nfs_server_id", nfsServerId)
	ctx = tflog.SetField(ctx, "region", region)

	ctx = core.InitProviderContext(ctx)

	payload, err := toUpdatePayload(ctx, &planModel, &stateModel, &configModel)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error updating NFS server", fmt.Sprintf("Cannot create payload: %v", err))
		return
	}

	_, err = r.client.UpdateNFSServer(ctx, projectId, region, nfsServerId).
		UpdateNFSServerPayload(*payload).
		Execute()
	if err != nil {
		if openapiError, ok := errors.AsType[*oapierror.GenericOpenAPIError](err); ok {
			if openapiError.StatusCode == http.StatusNotFound {
				resp.State.RemoveResource(ctx)
				return
			}
		}

		core.LogAndAddError(ctx, &resp.Diagnostics, "Error updating NFS server", fmt.Sprintf("Calling API: %v", err))

		return
	}

	ctx = core.LogResponse(ctx)

	waitResp, err := wait.UpdateNFSServerWaitHandler(ctx, r.client, projectId, region, nfsServerId).
		WaitWithContext(ctx)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error updating NFS server",
			fmt.Sprintf("NFS server update waiting: %v%s", err, utils.TimeoutHint(ctx, "update", updateTimeout)))
		return
	}

	if waitResp == nil || waitResp.NfsServer.Id == "" {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error updating NFS server", "Response did not contain an ID")
		return
	}

	err = mapFields(ctx, region, &waitResp.NfsServer, &planModel)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error updating NFS server", fmt.Sprintf("Processing API payload: %v", err))
		return
	}

	diags = resp.State.Set(ctx, planModel)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "SFS NFS server updated")
}

func (r *nfsServerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) { //nolint:gocritic // function signature required by Terraform
	var model Model

	diags := req.State.Get(ctx, &model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	waiterTimeout := wait.DeleteNFSServerWaitHandler(ctx, r.client, "", "", "").GetTimeout() //nolint:tfctxinit // false positive - only called to read the default wait handler timeout
	deleteTimeout, diags := model.Timeouts.Delete(ctx, waiterTimeout+core.DefaultTimeoutMargin)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := context.WithTimeout(ctx, deleteTimeout)
	defer cancel()

	projectId := model.ProjectId.ValueString()
	nfsServerId := model.NfsServerId.ValueString()
	region := model.Region.ValueString()
	ctx = tflog.SetField(ctx, "project_id", projectId)
	ctx = tflog.SetField(ctx, "nfs_server_id", nfsServerId)
	ctx = tflog.SetField(ctx, "region", region)

	ctx = core.InitProviderContext(ctx)

	_, err := r.client.DeleteNFSServer(ctx, projectId, region, nfsServerId).Execute()
	if err != nil {
		if openapiError, ok := errors.AsType[*oapierror.GenericOpenAPIError](err); ok {
			if openapiError.StatusCode == http.StatusNotFound {
				return
			}
		}

		core.LogAndAddError(ctx, &resp.Diagnostics, "Error deleting NFS server", fmt.Sprintf("Calling API: %v", err))

		return
	}

	ctx = core.LogResponse(ctx)

	_, err = wait.DeleteNFSServerWaitHandler(ctx, r.client, projectId, region, nfsServerId).
		WaitWithContext(ctx)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error deleting NFS server",
			fmt.Sprintf("NFS server deletion waiting: %v%s", err, utils.TimeoutHint(ctx, "delete", deleteTimeout)))
		return
	}

	tflog.Info(ctx, "SFS NFS server deleted")
}

func (r *nfsServerResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	idParts := strings.Split(req.ID, core.Separator)
	if len(idParts) != 3 || idParts[0] == "" || idParts[1] == "" || idParts[2] == "" {
		core.LogAndAddError(ctx, &resp.Diagnostics,
			"Error importing NFS server",
			fmt.Sprintf("Expected import identifier with format [project_id],[region],[nfs_server_id], got %q", req.ID),
		)

		return
	}

	ctx = utils.SetAndLogStateFields(ctx, &resp.Diagnostics, &resp.State, map[string]any{
		"project_id":    idParts[0],
		"region":        idParts[1],
		"nfs_server_id": idParts[2],
	})
	tflog.Info(ctx, "SFS NFS server imported")
}

func mapFields(ctx context.Context, region string, nfsServer *sfs.NFSServer, model *Model) error {
	if nfsServer == nil {
		return fmt.Errorf("NFS server empty in response")
	}

	if model == nil {
		return fmt.Errorf("model input is nil")
	}

	if nfsServer.Id == "" {
		return fmt.Errorf("NFS server id not present")
	}

	model.Region = types.StringValue(region)
	model.Id = utils.BuildInternalTerraformId(
		model.ProjectId.ValueString(),
		region,
		utils.Coalesce(model.NfsServerId, types.StringValue(nfsServer.Id)).ValueString(),
	)
	model.NfsServerId = types.StringValue(nfsServer.Id)
	model.Name = types.StringValue(nfsServer.Name)
	model.AvailabilityZone = types.StringValue(nfsServer.AvailabilityZone)
	if nfsServer.Description == nil || *nfsServer.Description == "" {
		if model.Description.IsNull() || model.Description.IsUnknown() {
			model.Description = types.StringNull()
		} else {
			model.Description = types.StringValue("")
		}
	} else {
		model.Description = types.StringValue(*nfsServer.Description)
	}

	labels, err := utils.MapLabels(ctx, nfsServer.Labels, model.Labels)
	if err != nil {
		return err
	}

	model.Labels = labels

	networkObj, err := mapNetworkOutput(nfsServer.Network)
	if err != nil {
		return fmt.Errorf("mapping network: %w", err)
	}

	model.Network = networkObj

	encObj, err := mapResourcePoolEncryptionOutput(ctx, nfsServer.ResourcePoolEncryption, model.ResourcePoolEncryption)
	if err != nil {
		return fmt.Errorf("mapping resource pool encryption: %w", err)
	}

	model.ResourcePoolEncryption = encObj

	return nil
}

func mapNetworkOutput(network sfs.NFSServerNetworkOutput) (basetypes.ObjectValue, error) {
	vpcVal := types.ObjectNull(networkTargetTypes)
	snaVal := types.ObjectNull(networkTargetTypes)
	addressVal := types.StringNull()

	switch {
	case network.NFSServerNetworkOutputVPC != nil:
		vpc := network.NFSServerNetworkOutputVPC

		var diags diag.Diagnostics

		vpcVal, diags = types.ObjectValue(networkTargetTypes, map[string]attr.Value{
			"id": types.StringValue(vpc.Id),
		})
		if diags.HasError() {
			return types.ObjectNull(networkTypes), fmt.Errorf("creating vpc object: %w", core.DiagsToError(diags))
		}

		if vpc.Address != nil && *vpc.Address != "" {
			addressVal = types.StringValue(*vpc.Address)
		}
	case network.NFSServerNetworkOutputSNA != nil:
		sna := network.NFSServerNetworkOutputSNA

		var diags diag.Diagnostics

		snaVal, diags = types.ObjectValue(networkTargetTypes, map[string]attr.Value{
			"id": types.StringValue(sna.Id),
		})
		if diags.HasError() {
			return types.ObjectNull(networkTypes), fmt.Errorf("creating sna object: %w", core.DiagsToError(diags))
		}

		if sna.Address != nil && *sna.Address != "" {
			addressVal = types.StringValue(*sna.Address)
		}
	default:
		return types.ObjectNull(networkTypes), fmt.Errorf("network output contains neither vpc nor sna")
	}

	networkObj, diags := types.ObjectValue(networkTypes, map[string]attr.Value{
		"address": addressVal,
		"vpc":     vpcVal,
		"sna":     snaVal,
	})
	if diags.HasError() {
		return types.ObjectNull(networkTypes), fmt.Errorf("creating network object: %w", core.DiagsToError(diags))
	}

	return networkObj, nil
}

func mapResourcePoolEncryptionOutput(
	ctx context.Context,
	output *sfs.NFSServerResourcePoolEncryptionOutput,
	current types.Object,
) (basetypes.ObjectValue, error) {
	if output == nil {
		return types.ObjectNull(resourcePoolEncryptionTypes), nil
	}

	platformManagedVal := types.ObjectNull(platformManagedTypes)
	kmipVal := types.ObjectNull(kmipTypes)

	switch {
	case output.NFSServerResourcePoolEncryptionOutputPlatformManaged != nil:
		// Terraform Plugin Framework disallows Computed on a nested attribute containing a WriteOnly child,
		// so resource_pool_encryption is Optional-only. When omitted in config (current is null), the API
		// defaults to platform-managed; keep null in state to prevent inconsistent-result errors.
		if current.IsNull() {
			return types.ObjectNull(resourcePoolEncryptionTypes), nil
		}

		var diags diag.Diagnostics

		platformManagedVal, diags = types.ObjectValue(platformManagedTypes, map[string]attr.Value{})
		if diags.HasError() {
			return types.ObjectNull(resourcePoolEncryptionTypes), fmt.Errorf("creating platform_managed object: %w", core.DiagsToError(diags))
		}
	case output.NFSServerResourcePoolEncryptionOutputKMIP != nil:
		kmipOut := output.NFSServerResourcePoolEncryptionOutputKMIP

		// Preserve inputs that the API does not return (cert, server_ca_certs, private_key_wo_version, secondary_key_servers null-vs-empty).
		var prevKmip *KmipModel

		var prevClientId *ClientIdentityModel

		if !utils.IsUndefined(current) {
			var prevEnc ResourcePoolEncryptionModel
			if diags := current.As(ctx, &prevEnc, basetypes.ObjectAsOptions{}); !diags.HasError() && !utils.IsUndefined(prevEnc.Kmip) {
				var k KmipModel
				if diags := prevEnc.Kmip.As(ctx, &k, basetypes.ObjectAsOptions{}); !diags.HasError() {
					prevKmip = &k

					if !utils.IsUndefined(k.ClientIdentity) {
						var c ClientIdentityModel
						if diags := k.ClientIdentity.As(ctx, &c, basetypes.ObjectAsOptions{}); !diags.HasError() {
							prevClientId = &c
						}
					}
				}
			}
		}

		primaryList, diags := types.ListValueFrom(ctx, types.StringType, kmipOut.PrimaryKeyServers)
		if diags.HasError() {
			return types.ObjectNull(resourcePoolEncryptionTypes), fmt.Errorf("mapping primary_key_servers: %w", core.DiagsToError(diags))
		}

		secondaryList := types.ListNull(types.StringType)
		if len(kmipOut.SecondaryKeyServers) > 0 {
			secondaryList, diags = types.ListValueFrom(ctx, types.StringType, kmipOut.SecondaryKeyServers)
			if diags.HasError() {
				return types.ObjectNull(resourcePoolEncryptionTypes), fmt.Errorf("mapping secondary_key_servers: %w", core.DiagsToError(diags))
			}
		} else if prevKmip != nil && !prevKmip.SecondaryKeyServers.IsNull() && !prevKmip.SecondaryKeyServers.IsUnknown() {
			secondaryList = types.ListValueMust(types.StringType, []attr.Value{})
		}

		serverCaCerts := types.ListNull(types.StringType)
		if prevKmip != nil && !utils.IsUndefined(prevKmip.ServerCaCerts) {
			serverCaCerts = prevKmip.ServerCaCerts
		}

		certPropsList, err := mapCertPropertiesList(kmipOut.ServerCACerts)
		if err != nil {
			return types.ObjectNull(resourcePoolEncryptionTypes), fmt.Errorf("mapping server_ca_cert_properties: %w", err)
		}

		certVal := types.StringNull()
		woVersionVal := types.Int64Null()

		if prevClientId != nil {
			certVal = prevClientId.Cert
			woVersionVal = prevClientId.PrivateKeyWoVersion
		}

		clientIdObj, diags := types.ObjectValue(clientIdentityTypes, map[string]attr.Value{
			"cert":                   certVal,
			"private_key_wo":         types.StringNull(), // Write-only attribute must always be null in state
			"private_key_wo_version": woVersionVal,
			"expires_at":             formatCertTime(kmipOut.ClientIdentity.ExpiresAt),
			"issuer_name":            types.StringValue(kmipOut.ClientIdentity.IssuerName),
			"subject_name":           types.StringValue(kmipOut.ClientIdentity.SubjectName),
		})
		if diags.HasError() {
			return types.ObjectNull(resourcePoolEncryptionTypes), fmt.Errorf("creating client_identity object: %w", core.DiagsToError(diags))
		}

		kmipVal, diags = types.ObjectValue(kmipTypes, map[string]attr.Value{
			"primary_key_servers":       primaryList,
			"secondary_key_servers":     secondaryList,
			"server_ca_certs":           serverCaCerts,
			"server_ca_cert_properties": certPropsList,
			"client_identity":           clientIdObj,
		})
		if diags.HasError() {
			return types.ObjectNull(resourcePoolEncryptionTypes), fmt.Errorf("creating kmip object: %w", core.DiagsToError(diags))
		}
	default:
		return types.ObjectNull(resourcePoolEncryptionTypes), fmt.Errorf("resourcePoolEncryption output contains neither platform-managed nor kmip")
	}

	encObj, diags := types.ObjectValue(resourcePoolEncryptionTypes, map[string]attr.Value{
		"platform_managed": platformManagedVal,
		"kmip":             kmipVal,
	})
	if diags.HasError() {
		return types.ObjectNull(resourcePoolEncryptionTypes), fmt.Errorf("creating resource_pool_encryption object: %w", core.DiagsToError(diags))
	}

	return encObj, nil
}

func mapCertPropertiesList(certs []sfs.CertProperties) (basetypes.ListValue, error) {
	if len(certs) == 0 {
		return types.ListValueMust(types.ObjectType{AttrTypes: certPropertiesTypes}, []attr.Value{}), nil
	}

	elems := make([]attr.Value, 0, len(certs))
	for i, c := range certs {
		obj, diags := types.ObjectValue(certPropertiesTypes, map[string]attr.Value{
			"expires_at":   formatCertTime(c.ExpiresAt),
			"issuer_name":  types.StringValue(c.IssuerName),
			"subject_name": types.StringValue(c.SubjectName),
		})
		if diags.HasError() {
			return types.ListNull(types.ObjectType{AttrTypes: certPropertiesTypes}), fmt.Errorf("creating cert properties object at index %d: %w", i, core.DiagsToError(diags))
		}

		elems = append(elems, obj)
	}

	listVal, diags := types.ListValue(types.ObjectType{AttrTypes: certPropertiesTypes}, elems)
	if diags.HasError() {
		return types.ListNull(types.ObjectType{AttrTypes: certPropertiesTypes}), fmt.Errorf("creating cert properties list: %w", core.DiagsToError(diags))
	}

	return listVal, nil
}

func formatCertTime(t time.Time) types.String {
	if t.IsZero() {
		return types.StringNull()
	}

	return types.StringValue(t.Format(time.RFC3339))
}

func hasKmipEncryption(ctx context.Context, encObj types.Object) bool {
	if utils.IsUndefined(encObj) {
		return false
	}

	var enc ResourcePoolEncryptionModel
	if diags := encObj.As(ctx, &enc, basetypes.ObjectAsOptions{}); diags.HasError() {
		return false
	}

	return !utils.IsUndefined(enc.Kmip)
}

func toCreatePayload(ctx context.Context, planModel, configModel *Model) (*sfs.CreateNFSServerPayload, error) {
	if planModel == nil {
		return nil, fmt.Errorf("nil plan model")
	}

	if configModel == nil {
		return nil, fmt.Errorf("nil config model")
	}

	networkInput, err := toCreateNetworkInput(ctx, planModel.Network)
	if err != nil {
		return nil, fmt.Errorf("converting network: %w", err)
	}

	var labelsPtr *map[string]string
	if !utils.IsUndefined(planModel.Labels) {
		labels, err := utils.LabelsToPayload(ctx, planModel.Labels)
		if err != nil {
			return nil, fmt.Errorf("converting labels: %w", err)
		}

		labelsPtr = &labels
	}

	encInput, err := toCreateResourcePoolEncryptionInput(ctx, planModel.ResourcePoolEncryption, configModel.ResourcePoolEncryption)
	if err != nil {
		return nil, fmt.Errorf("converting resource_pool_encryption: %w", err)
	}

	return &sfs.CreateNFSServerPayload{
		AvailabilityZone:       planModel.AvailabilityZone.ValueString(),
		Description:            conversion.StringValueToPointer(planModel.Description),
		Labels:                 labelsPtr,
		Name:                   planModel.Name.ValueString(),
		Network:                networkInput,
		ResourcePoolEncryption: encInput,
	}, nil
}

func toCreateNetworkInput(ctx context.Context, networkObj types.Object) (sfs.CreateNFSServerNetworkInput, error) {
	if utils.IsUndefined(networkObj) {
		return sfs.CreateNFSServerNetworkInput{}, fmt.Errorf("network is not set")
	}

	var netModel NetworkModel
	if diags := networkObj.As(ctx, &netModel, basetypes.ObjectAsOptions{}); diags.HasError() {
		return sfs.CreateNFSServerNetworkInput{}, fmt.Errorf("extracting network model: %w", core.DiagsToError(diags))
	}

	if !utils.IsUndefined(netModel.Vpc) {
		var vpcModel NetworkTargetModel
		if diags := netModel.Vpc.As(ctx, &vpcModel, basetypes.ObjectAsOptions{}); diags.HasError() {
			return sfs.CreateNFSServerNetworkInput{}, fmt.Errorf("extracting vpc model: %w", core.DiagsToError(diags))
		}

		return sfs.CreateNFSServerNetworkInput{
			CreateNFSServerNetworkInputVPC: &sfs.CreateNFSServerNetworkInputVPC{
				Id:   vpcModel.Id.ValueString(),
				Type: sfs.CREATENFSSERVERNETWORKINPUTVPCTYPE_VPC,
			},
		}, nil
	}

	if !utils.IsUndefined(netModel.Sna) {
		var snaModel NetworkTargetModel
		if diags := netModel.Sna.As(ctx, &snaModel, basetypes.ObjectAsOptions{}); diags.HasError() {
			return sfs.CreateNFSServerNetworkInput{}, fmt.Errorf("extracting sna model: %w", core.DiagsToError(diags))
		}

		return sfs.CreateNFSServerNetworkInput{
			CreateNFSServerNetworkInputSNA: &sfs.CreateNFSServerNetworkInputSNA{
				Id:   snaModel.Id.ValueString(),
				Type: sfs.CREATENFSSERVERNETWORKINPUTSNATYPE_SNA,
			},
		}, nil
	}

	return sfs.CreateNFSServerNetworkInput{}, fmt.Errorf("network must specify either vpc or sna")
}

func toCreateResourcePoolEncryptionInput(
	ctx context.Context,
	planEncObj types.Object,
	configEncObj types.Object,
) (*sfs.CreateNFSServerResourcePoolEncryptionInput, error) {
	if utils.IsUndefined(planEncObj) {
		return nil, nil
	}

	var planEnc ResourcePoolEncryptionModel
	if diags := planEncObj.As(ctx, &planEnc, basetypes.ObjectAsOptions{}); diags.HasError() {
		return nil, fmt.Errorf("extracting resource_pool_encryption model: %w", core.DiagsToError(diags))
	}

	if !utils.IsUndefined(planEnc.PlatformManaged) {
		return &sfs.CreateNFSServerResourcePoolEncryptionInput{
			CreateNFSServerResourcePoolEncryptionInputPlatformManaged: &sfs.CreateNFSServerResourcePoolEncryptionInputPlatformManaged{
				Type: sfs.CREATENFSSERVERRESOURCEPOOLENCRYPTIONINPUTPLATFORMMANAGEDTYPE_PLATFORM_MANAGED,
			},
		}, nil
	}

	if !utils.IsUndefined(planEnc.Kmip) {
		var planKmip KmipModel
		if diags := planEnc.Kmip.As(ctx, &planKmip, basetypes.ObjectAsOptions{}); diags.HasError() {
			return nil, fmt.Errorf("extracting kmip model: %w", core.DiagsToError(diags))
		}

		primaryServers, err := utils.ListValueToStringSlice(planKmip.PrimaryKeyServers)
		if err != nil {
			return nil, fmt.Errorf("converting primary_key_servers: %w", err)
		}

		var secondaryServers []string
		if !utils.IsUndefined(planKmip.SecondaryKeyServers) {
			secondaryServers, err = utils.ListValueToStringSlice(planKmip.SecondaryKeyServers)
			if err != nil {
				return nil, fmt.Errorf("converting secondary_key_servers: %w", err)
			}
		}

		serverCaCerts, err := utils.ListValueToStringSlice(planKmip.ServerCaCerts)
		if err != nil {
			return nil, fmt.Errorf("converting server_ca_certs: %w", err)
		}

		var planClientId ClientIdentityModel
		if diags := planKmip.ClientIdentity.As(ctx, &planClientId, basetypes.ObjectAsOptions{}); diags.HasError() {
			return nil, fmt.Errorf("extracting client_identity from plan: %w", core.DiagsToError(diags))
		}

		privateKeyWo, err := extractPrivateKeyWoFromConfig(ctx, configEncObj)
		if err != nil {
			return nil, err
		}

		return &sfs.CreateNFSServerResourcePoolEncryptionInput{
			CreateNFSServerResourcePoolEncryptionInputKMIP: &sfs.CreateNFSServerResourcePoolEncryptionInputKMIP{
				Type: sfs.CREATENFSSERVERRESOURCEPOOLENCRYPTIONINPUTKMIPTYPE_KMIP,
				ClientIdentity: sfs.CertKeyPair{
					Cert:       planClientId.Cert.ValueString(),
					PrivateKey: privateKeyWo,
				},
				PrimaryKeyServers:   primaryServers,
				SecondaryKeyServers: secondaryServers,
				ServerCACerts:       serverCaCerts,
			},
		}, nil
	}

	return nil, fmt.Errorf("resource_pool_encryption must specify either platform_managed or kmip")
}

func toUpdatePayload(ctx context.Context, planModel, stateModel, configModel *Model) (*sfs.UpdateNFSServerPayload, error) {
	if planModel == nil {
		return nil, fmt.Errorf("nil plan model")
	}

	if stateModel == nil {
		return nil, fmt.Errorf("nil state model")
	}

	if configModel == nil {
		return nil, fmt.Errorf("nil config model")
	}

	labels, err := utils.LabelsToPayload(ctx, planModel.Labels)
	if err != nil {
		return nil, fmt.Errorf("converting labels: %w", err)
	}

	encInput, err := toUpdateResourcePoolEncryptionInput(ctx, planModel.ResourcePoolEncryption, stateModel.ResourcePoolEncryption, configModel.ResourcePoolEncryption)
	if err != nil {
		return nil, fmt.Errorf("converting resource_pool_encryption: %w", err)
	}

	// Always send description (using "" when null) so removing description in config clears it on the API.
	description := planModel.Description.ValueString()

	return &sfs.UpdateNFSServerPayload{
		Description:            &description,
		Labels:                 &labels,
		Name:                   conversion.StringValueToPointer(planModel.Name),
		ResourcePoolEncryption: encInput,
	}, nil
}

func toUpdateResourcePoolEncryptionInput(
	ctx context.Context,
	planEncObj types.Object,
	stateEncObj types.Object,
	configEncObj types.Object,
) (*sfs.UpdateNFSServerResourcePoolEncryptionInput, error) {
	if utils.IsUndefined(planEncObj) {
		return nil, nil
	}

	var planEnc ResourcePoolEncryptionModel
	if diags := planEncObj.As(ctx, &planEnc, basetypes.ObjectAsOptions{}); diags.HasError() {
		return nil, fmt.Errorf("extracting plan resource_pool_encryption: %w", core.DiagsToError(diags))
	}

	// Platform-managed has no mutable sub-fields; switching encryption mode triggers Replace.
	if utils.IsUndefined(planEnc.Kmip) {
		return nil, nil
	}

	var planKmip KmipModel
	if diags := planEnc.Kmip.As(ctx, &planKmip, basetypes.ObjectAsOptions{}); diags.HasError() {
		return nil, fmt.Errorf("extracting plan kmip: %w", core.DiagsToError(diags))
	}

	var stateKmip *KmipModel
	if !utils.IsUndefined(stateEncObj) {
		var stateEnc ResourcePoolEncryptionModel
		if diags := stateEncObj.As(ctx, &stateEnc, basetypes.ObjectAsOptions{}); diags.HasError() {
			return nil, fmt.Errorf("extracting state resource_pool_encryption: %w", core.DiagsToError(diags))
		}

		if !utils.IsUndefined(stateEnc.Kmip) {
			var k KmipModel
			if diags := stateEnc.Kmip.As(ctx, &k, basetypes.ObjectAsOptions{}); diags.HasError() {
				return nil, fmt.Errorf("extracting state kmip: %w", core.DiagsToError(diags))
			}

			stateKmip = &k
		}
	}

	kmipUpdate := &sfs.UpdateNFSServerResourcePoolEncryptionInputKMIP{
		Type: sfs.UPDATENFSSERVERRESOURCEPOOLENCRYPTIONINPUTKMIPTYPE_KMIP,
	}
	hasKmipChange := false

	// Check secondary_key_servers changes
	if stateKmip == nil || !planKmip.SecondaryKeyServers.Equal(stateKmip.SecondaryKeyServers) {
		hasKmipChange = true

		if !utils.IsUndefined(planKmip.SecondaryKeyServers) {
			secondaryServers, err := utils.ListValueToStringSlice(planKmip.SecondaryKeyServers)
			if err != nil {
				return nil, fmt.Errorf("converting secondary_key_servers: %w", err)
			}

			kmipUpdate.SecondaryKeyServers = secondaryServers
		} else {
			kmipUpdate.SecondaryKeyServers = []string{}
		}
	}

	// Check server_ca_certs changes
	if stateKmip == nil || !planKmip.ServerCaCerts.Equal(stateKmip.ServerCaCerts) {
		hasKmipChange = true

		serverCaCerts, err := utils.ListValueToStringSlice(planKmip.ServerCaCerts)
		if err != nil {
			return nil, fmt.Errorf("converting server_ca_certs: %w", err)
		}

		kmipUpdate.ServerCACerts = serverCaCerts
	}

	// Check client_identity changes (either cert changed OR private_key_wo_version changed)
	var planClientId ClientIdentityModel
	if diags := planKmip.ClientIdentity.As(ctx, &planClientId, basetypes.ObjectAsOptions{}); diags.HasError() {
		return nil, fmt.Errorf("extracting plan client_identity: %w", core.DiagsToError(diags))
	}

	clientIdentityChanged := true
	if stateKmip != nil && !utils.IsUndefined(stateKmip.ClientIdentity) {
		var stateClientId ClientIdentityModel
		if diags := stateKmip.ClientIdentity.As(ctx, &stateClientId, basetypes.ObjectAsOptions{}); diags.HasError() {
			return nil, fmt.Errorf("extracting state client_identity: %w", core.DiagsToError(diags))
		}

		clientIdentityChanged = !planClientId.Cert.Equal(stateClientId.Cert) ||
			!planClientId.PrivateKeyWoVersion.Equal(stateClientId.PrivateKeyWoVersion)
	}

	if clientIdentityChanged {
		hasKmipChange = true

		privateKeyWo, err := extractPrivateKeyWoFromConfig(ctx, configEncObj)
		if err != nil {
			return nil, err
		}

		kmipUpdate.ClientIdentity = &sfs.CertKeyPair{
			Cert:       planClientId.Cert.ValueString(),
			PrivateKey: privateKeyWo,
		}
	}

	if !hasKmipChange {
		return nil, nil
	}

	return &sfs.UpdateNFSServerResourcePoolEncryptionInput{
		UpdateNFSServerResourcePoolEncryptionInputKMIP: kmipUpdate,
	}, nil
}

func extractPrivateKeyWoFromConfig(ctx context.Context, configEncObj types.Object) (string, error) {
	if utils.IsUndefined(configEncObj) {
		return "", fmt.Errorf("resource_pool_encryption is missing in config")
	}

	var configEnc ResourcePoolEncryptionModel
	if diags := configEncObj.As(ctx, &configEnc, basetypes.ObjectAsOptions{}); diags.HasError() {
		return "", fmt.Errorf("extracting config resource_pool_encryption: %w", core.DiagsToError(diags))
	}

	if utils.IsUndefined(configEnc.Kmip) {
		return "", fmt.Errorf("kmip configuration is missing in config")
	}

	var configKmip KmipModel
	if diags := configEnc.Kmip.As(ctx, &configKmip, basetypes.ObjectAsOptions{}); diags.HasError() {
		return "", fmt.Errorf("extracting config kmip: %w", core.DiagsToError(diags))
	}

	if utils.IsUndefined(configKmip.ClientIdentity) {
		return "", fmt.Errorf("client_identity is missing in config")
	}

	var configClientId ClientIdentityModel
	if diags := configKmip.ClientIdentity.As(ctx, &configClientId, basetypes.ObjectAsOptions{}); diags.HasError() {
		return "", fmt.Errorf("extracting config client_identity: %w", core.DiagsToError(diags))
	}

	if utils.IsUndefined(configClientId.PrivateKeyWo) || configClientId.PrivateKeyWo.ValueString() == "" {
		return "", fmt.Errorf("private_key_wo must be set in config")
	}

	return configClientId.PrivateKeyWo.ValueString(), nil
}
