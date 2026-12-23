package nfsserver

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/datasource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/stackitcloud/stackit-sdk-go/core/oapierror"
	sfs "github.com/stackitcloud/stackit-sdk-go/services/sfs/v1api"

	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/core"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/utils"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/validate"
)

var (
	_ datasource.DataSource              = (*nfsServerDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*nfsServerDataSource)(nil)
)

type dataSourceModel struct {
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

var (
	dataSourceKmipTypes = map[string]attr.Type{
		"primary_key_servers":   types.ListType{ElemType: types.StringType},
		"secondary_key_servers": types.ListType{ElemType: types.StringType},
		"server_ca_certs":       types.ListType{ElemType: types.ObjectType{AttrTypes: certPropertiesTypes}},
		"client_identity":       types.ObjectType{AttrTypes: certPropertiesTypes},
	}

	dataSourceResourcePoolEncryptionTypes = map[string]attr.Type{
		"platform_managed": types.ObjectType{AttrTypes: platformManagedTypes},
		"kmip":             types.ObjectType{AttrTypes: dataSourceKmipTypes},
	}
)

type nfsServerDataSource struct {
	client       sfs.DefaultAPI
	providerData core.ProviderData
}

func NewNFSServerDataSource() datasource.DataSource {
	return &nfsServerDataSource{}
}

func (d *nfsServerDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	providerData, clients, ok := core.ParseProviderData(ctx, req.ProviderData, &resp.Diagnostics)
	if !ok {
		return
	}

	d.providerData = providerData
	d.client = clients.SfsV1Client

	tflog.Info(ctx, "SFS client configured")
}

func (d *nfsServerDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_sfs_nfs_server"
}

func (d *nfsServerDataSource) Schema(ctx context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	description := "SFS NFS server datasource schema. Must have a `region` specified in the provider configuration."
	resp.Schema = schema.Schema{
		MarkdownDescription: description,
		Description:         description,
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Terraform's internal resource ID. It is structured as \"`project_id`,`region`,`nfs_server_id`\".",
				Computed:    true,
			},
			"project_id": schema.StringAttribute{
				Description: "STACKIT project ID to which the NFS server is associated.",
				Required:    true,
				Validators: []validator.String{
					validate.UUID(),
					validate.NoSeparator(),
				},
			},
			"region": schema.StringAttribute{
				Description: "The resource region. If not defined, the provider region is used.",
				Optional:    true,
				Computed:    true,
			},
			"nfs_server_id": schema.StringAttribute{
				Description: "NFS server ID.",
				Required:    true,
				Validators: []validator.String{
					validate.UUID(),
					validate.NoSeparator(),
				},
			},
			"name": schema.StringAttribute{
				Description: "Name of the NFS server.",
				Computed:    true,
			},
			"availability_zone": schema.StringAttribute{
				Description: "Availability zone.",
				Computed:    true,
			},
			"description": schema.StringAttribute{
				Description: "Description of the NFS server.",
				Computed:    true,
			},
			"labels": schema.MapAttribute{
				Description: "Labels are key-value string pairs which can be attached to the resource.",
				ElementType: types.StringType,
				Computed:    true,
			},
			"network": schema.SingleNestedAttribute{
				Description: "Network configuration of the NFS server.",
				Computed:    true,
				Attributes: map[string]schema.Attribute{
					"address": schema.StringAttribute{
						Description: "IP address of the NFS server. May be unset until a resource pool is attached to the NFS server.",
						Computed:    true,
					},
					"vpc": schema.SingleNestedAttribute{
						Description: "VPC network configuration.",
						Computed:    true,
						Attributes: map[string]schema.Attribute{
							"id": schema.StringAttribute{
								Description: "ID of the VPC.",
								Computed:    true,
							},
						},
					},
					"sna": schema.SingleNestedAttribute{
						Description: "SNA (STACKIT Network Area) network configuration.",
						Computed:    true,
						Attributes: map[string]schema.Attribute{
							"id": schema.StringAttribute{
								Description: "ID of the SNA.",
								Computed:    true,
							},
						},
					},
				},
			},
			"resource_pool_encryption": schema.SingleNestedAttribute{
				Description: "Resource pool encryption configuration of the NFS server.",
				Computed:    true,
				Attributes: map[string]schema.Attribute{
					"platform_managed": schema.SingleNestedAttribute{
						Description: "Platform-managed encryption configuration.",
						Computed:    true,
						Attributes:  map[string]schema.Attribute{},
					},
					"kmip": schema.SingleNestedAttribute{
						Description: "KMIP (Key Management Interoperability Protocol) encryption configuration.",
						Computed:    true,
						Attributes: map[string]schema.Attribute{
							"primary_key_servers": schema.ListAttribute{
								Description: "List of primary KMIP key server addresses.",
								ElementType: types.StringType,
								Computed:    true,
							},
							"secondary_key_servers": schema.ListAttribute{
								Description: "Optional list of secondary KMIP key server addresses.",
								ElementType: types.StringType,
								Computed:    true,
							},
							"server_ca_certs": schema.ListNestedAttribute{
								Description: "Metadata of the configured KMIP server CA certificates.",
								Computed:    true,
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
								Description: "Metadata of the client certificate used to authenticate against the KMIP servers.",
								Computed:    true,
								Attributes: map[string]schema.Attribute{
									"expires_at": schema.StringAttribute{
										Description: "Timestamp of the client certificate expiry time (RFC3339).",
										Computed:    true,
									},
									"issuer_name": schema.StringAttribute{
										Description: "Distinguished name of the client certificate issuer.",
										Computed:    true,
									},
									"subject_name": schema.StringAttribute{
										Description: "Distinguished name of the client certificate public key owner.",
										Computed:    true,
									},
								},
							},
						},
					},
				},
			},
			"timeouts": timeouts.Attributes(ctx),
		},
	}
}

func (d *nfsServerDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) { //nolint:gocritic // function signature required by Terraform
	var model dataSourceModel

	diags := req.Config.Get(ctx, &model)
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
	region := d.providerData.GetRegionWithOverride(model.Region)
	ctx = tflog.SetField(ctx, "project_id", projectId)
	ctx = tflog.SetField(ctx, "nfs_server_id", nfsServerId)
	ctx = tflog.SetField(ctx, "region", region)

	ctx = core.InitProviderContext(ctx)

	response, err := d.client.GetNFSServer(ctx, projectId, region, nfsServerId).Execute()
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

	err = mapDataSourceFields(ctx, region, &response.NfsServer, &model)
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

func mapDataSourceFields(ctx context.Context, region string, nfsServer *sfs.NFSServer, model *dataSourceModel) error {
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
		model.Description = types.StringNull()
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

	encObj, err := mapDataSourceResourcePoolEncryptionOutput(ctx, nfsServer.ResourcePoolEncryption)
	if err != nil {
		return fmt.Errorf("mapping resource pool encryption: %w", err)
	}

	model.ResourcePoolEncryption = encObj

	return nil
}

func mapDataSourceResourcePoolEncryptionOutput(
	ctx context.Context,
	output *sfs.NFSServerResourcePoolEncryptionOutput,
) (basetypes.ObjectValue, error) {
	if output == nil {
		return types.ObjectNull(dataSourceResourcePoolEncryptionTypes), nil
	}

	platformManagedVal := types.ObjectNull(platformManagedTypes)
	kmipVal := types.ObjectNull(dataSourceKmipTypes)

	switch {
	case output.NFSServerResourcePoolEncryptionOutputPlatformManaged != nil:
		var diags diag.Diagnostics

		platformManagedVal, diags = types.ObjectValue(platformManagedTypes, map[string]attr.Value{})
		if diags.HasError() {
			return types.ObjectNull(dataSourceResourcePoolEncryptionTypes), fmt.Errorf("creating platform_managed object: %w", core.DiagsToError(diags))
		}
	case output.NFSServerResourcePoolEncryptionOutputKMIP != nil:
		kmipOut := output.NFSServerResourcePoolEncryptionOutputKMIP

		primaryList, diags := types.ListValueFrom(ctx, types.StringType, kmipOut.PrimaryKeyServers)
		if diags.HasError() {
			return types.ObjectNull(dataSourceResourcePoolEncryptionTypes), fmt.Errorf("mapping primary_key_servers: %w", core.DiagsToError(diags))
		}

		secondaryList := types.ListNull(types.StringType)
		if len(kmipOut.SecondaryKeyServers) > 0 {
			secondaryList, diags = types.ListValueFrom(ctx, types.StringType, kmipOut.SecondaryKeyServers)
			if diags.HasError() {
				return types.ObjectNull(dataSourceResourcePoolEncryptionTypes), fmt.Errorf("mapping secondary_key_servers: %w", core.DiagsToError(diags))
			}
		}

		certPropsList, err := mapCertPropertiesList(kmipOut.ServerCACerts)
		if err != nil {
			return types.ObjectNull(dataSourceResourcePoolEncryptionTypes), fmt.Errorf("mapping server_ca_certs: %w", err)
		}

		clientIdObj, diags := types.ObjectValue(certPropertiesTypes, map[string]attr.Value{
			"expires_at":   formatCertTime(kmipOut.ClientIdentity.ExpiresAt),
			"issuer_name":  types.StringValue(kmipOut.ClientIdentity.IssuerName),
			"subject_name": types.StringValue(kmipOut.ClientIdentity.SubjectName),
		})
		if diags.HasError() {
			return types.ObjectNull(dataSourceResourcePoolEncryptionTypes), fmt.Errorf("creating client_identity object: %w", core.DiagsToError(diags))
		}

		kmipVal, diags = types.ObjectValue(dataSourceKmipTypes, map[string]attr.Value{
			"primary_key_servers":   primaryList,
			"secondary_key_servers": secondaryList,
			"server_ca_certs":       certPropsList,
			"client_identity":       clientIdObj,
		})
		if diags.HasError() {
			return types.ObjectNull(dataSourceResourcePoolEncryptionTypes), fmt.Errorf("creating kmip object: %w", core.DiagsToError(diags))
		}
	default:
		return types.ObjectNull(dataSourceResourcePoolEncryptionTypes), fmt.Errorf("resourcePoolEncryption output contains neither platform-managed nor kmip")
	}

	encObj, diags := types.ObjectValue(dataSourceResourcePoolEncryptionTypes, map[string]attr.Value{
		"platform_managed": platformManagedVal,
		"kmip":             kmipVal,
	})
	if diags.HasError() {
		return types.ObjectNull(dataSourceResourcePoolEncryptionTypes), fmt.Errorf("creating resource_pool_encryption object: %w", core.DiagsToError(diags))
	}

	return encObj, nil
}
