package accesstoken

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int32planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/stackitcloud/stackit-sdk-go/core/oapierror"
	logs "github.com/stackitcloud/stackit-sdk-go/services/logs/v1api"

	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/conversion"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/core"
	tfutils "github.com/stackitcloud/terraform-provider-stackit/stackit/internal/utils"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/validate"
)

var (
	_ resource.Resource                = &logsAccessTokenResource{}
	_ resource.ResourceWithConfigure   = &logsAccessTokenResource{}
	_ resource.ResourceWithImportState = &logsAccessTokenResource{}
	_ resource.ResourceWithModifyPlan  = &logsAccessTokenResource{}
)

var schemaDescriptions = map[string]string{
	"id":              "Terraform's internal resource identifier. It is structured as \"`project_id`,`region`,`instance_id`,`access_token_id`\".",
	"access_token_id": "The access token ID",
	"instance_id":     "The Logs instance ID associated with the access token",
	"region":          "STACKIT region name the resource is located in. If not defined, the provider region is used.",
	"project_id":      "STACKIT project ID associated with the Logs access token",
	"access_token":    "The generated access token",
	"creator":         "The user who created the access token",
	"description":     "The description of the access token",
	"display_name":    "The displayed name of the access token",
	"expires":         "Indicates if the access token can expire",
	"valid_until":     "The date and time until an access token is valid to (inclusively)",
	"lifetime":        "A lifetime period for an access token in days. If unset the token will not expire.",
	"permissions":     "The access permissions granted to the access token. Possible values: `read`, `write`.",
	"labels":          "Resource labels as described in the [STACKIT documentation](https://docs.stackit.cloud/platform/cost-and-billing/labels/).",
	"status": fmt.Sprintf(
		"The status of the access token. %s",
		tfutils.FormatPossibleValues("active", "expired"),
	),
}

type Model struct {
	ID            types.String `tfsdk:"id"` // Required by Terraform
	AccessTokenID types.String `tfsdk:"access_token_id"`
	InstanceID    types.String `tfsdk:"instance_id"`
	Region        types.String `tfsdk:"region"`
	ProjectID     types.String `tfsdk:"project_id"`
	Creator       types.String `tfsdk:"creator"`
	Description   types.String `tfsdk:"description"`
	DisplayName   types.String `tfsdk:"display_name"`
	AccessToken   types.String `tfsdk:"access_token"`
	Expires       types.Bool   `tfsdk:"expires"`
	ValidUntil    types.String `tfsdk:"valid_until"`
	Lifetime      types.Int32  `tfsdk:"lifetime"`
	Permissions   types.List   `tfsdk:"permissions"`
	Status        types.String `tfsdk:"status"`
	Labels        types.Map    `tfsdk:"labels"`
	// RotateWhenChanged is a map of arbitrary key/value pairs that will force
	// recreation of the resource when they change, enabling resource rotation based on
	// external conditions such as a rotating timestamp. Changing this forces a new
	// resource to be created.
	RotateWhenChanged types.Map `tfsdk:"rotate_when_changed"`
}

type logsAccessTokenResource struct {
	client       logs.DefaultAPI
	providerData core.ProviderData
}

func NewLogsAccessTokenResource() resource.Resource {
	return &logsAccessTokenResource{}
}

func (r *logsAccessTokenResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	providerData, clients, ok := core.ParseProviderData(ctx, req.ProviderData, &resp.Diagnostics)
	if !ok {
		return
	}

	r.providerData = providerData
	r.client = clients.LogsV1Client

	tflog.Info(ctx, "Logs client configured")
}

func (r *logsAccessTokenResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) { // nolint:gocritic // function signature required by Terraform
	var configModel Model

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

	tfutils.AdaptRegion(ctx, configModel.Region, &planModel.Region, r.providerData.GetRegion(), resp)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.Plan.Set(ctx, planModel)...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *logsAccessTokenResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_logs_access_token"
}

func (r *logsAccessTokenResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: fmt.Sprintf("Logs access token resource schema. %s", core.ResourceRegionFallbackDocstring),
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: schemaDescriptions["id"],
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"access_token_id": schema.StringAttribute{
				Description: schemaDescriptions["access_token_id"],
				Computed:    true,
				Validators: []validator.String{
					validate.UUID(),
					validate.NoSeparator(),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"instance_id": schema.StringAttribute{
				Description: schemaDescriptions["instance_id"],
				Required:    true,
				Validators: []validator.String{
					validate.UUID(),
					validate.NoSeparator(),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"region": schema.StringAttribute{
				Description: schemaDescriptions["region"],
				Optional:    true,
				// must be computed to allow for storing the override value from the provider
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"project_id": schema.StringAttribute{
				Description: schemaDescriptions["project_id"],
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					validate.UUID(),
					validate.NoSeparator(),
				},
			},
			"creator": schema.StringAttribute{
				Description: schemaDescriptions["creator"],
				Computed:    true,
			},
			"access_token": schema.StringAttribute{
				Description: schemaDescriptions["access_token"],
				Computed:    true,
				Sensitive:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"description": schema.StringAttribute{
				Description: schemaDescriptions["description"],
				Optional:    true,
			},
			"display_name": schema.StringAttribute{
				Description: schemaDescriptions["display_name"],
				Required:    true,
			},
			"expires": schema.BoolAttribute{
				Description: schemaDescriptions["expires"],
				Computed:    true,
			},
			"valid_until": schema.StringAttribute{
				Description: schemaDescriptions["valid_until"],
				Computed:    true,
			},
			"lifetime": schema.Int32Attribute{
				Description: schemaDescriptions["lifetime"],
				Optional:    true,
				PlanModifiers: []planmodifier.Int32{
					int32planmodifier.RequiresReplace(),
				},
			},
			"permissions": schema.ListAttribute{
				Description: schemaDescriptions["permissions"],
				ElementType: types.StringType,
				Required:    true,
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
				Validators: []validator.List{
					listvalidator.SizeAtLeast(1),
				},
			},
			"status": schema.StringAttribute{
				Description: schemaDescriptions["status"],
				Computed:    true,
			},
			"labels": schema.MapAttribute{
				Description: schemaDescriptions["labels"],
				ElementType: types.StringType,
				Optional:    true,
			},
			"rotate_when_changed": schema.MapAttribute{
				Description: "A map of arbitrary key/value pairs that will force " +
					"recreation of the resource when they change, enabling resource rotation " +
					"based on external conditions such as a rotating timestamp. Changing " +
					"this forces a new resource to be created.",
				Optional:    true,
				Required:    false,
				ElementType: types.StringType,
				PlanModifiers: []planmodifier.Map{
					mapplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

func (r *logsAccessTokenResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) { // nolint:gocritic // function signature required by Terraform
	var model Model

	diags := req.Plan.Get(ctx, &model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx = core.InitProviderContext(ctx)

	instanceId := model.InstanceID.ValueString()
	projectId := model.ProjectID.ValueString()
	region := r.providerData.GetRegionWithOverride(model.Region)
	ctx = tflog.SetField(ctx, "instance_id", instanceId)
	ctx = tflog.SetField(ctx, "project_id", projectId)
	ctx = tflog.SetField(ctx, "region", region)

	payload, err := toCreatePayload(ctx, resp.Diagnostics, &model)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error creating Logs access token", fmt.Sprintf("Creating API payload: %v", err))
		return
	}

	createResp, err := r.client.CreateAccessToken(ctx, projectId, region, instanceId).CreateAccessTokenPayload(*payload).Execute()
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error creating Logs access token", fmt.Sprintf("Calling API: %v", err))
		return
	}

	ctx = core.LogResponse(ctx)

	ctx = tflog.SetField(ctx, "access_token_id", createResp.Id)

	err = mapFields(ctx, createResp, &model)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error creating Logs access token", fmt.Sprintf("Processing response: %v", err))
		return
	}

	diags = resp.State.Set(ctx, model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "Logs instance created")
}

func (r *logsAccessTokenResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) { // nolint:gocritic // function signature required by Terraform
	var model Model

	diags := req.State.Get(ctx, &model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx = core.InitProviderContext(ctx)

	projectID := model.ProjectID.ValueString()
	region := r.providerData.GetRegionWithOverride(model.Region)
	instanceID := model.InstanceID.ValueString()

	accessTokenID := model.AccessTokenID.ValueString()
	if accessTokenID == "" {
		// Resource not yet created; ID is unknown.
		resp.State.RemoveResource(ctx)
		return
	}

	ctx = tflog.SetField(ctx, "project_id", projectID)
	ctx = tflog.SetField(ctx, "region", region)
	ctx = tflog.SetField(ctx, "instance_id", instanceID)
	ctx = tflog.SetField(ctx, "access_token_id", accessTokenID)

	accessTokenResponse, err := r.client.GetAccessToken(ctx, projectID, region, instanceID, accessTokenID).Execute()
	if err != nil {
		var oapiErr *oapierror.GenericOpenAPIError

		ok := errors.As(err, &oapiErr)
		if ok && oapiErr.StatusCode == http.StatusNotFound {
			resp.State.RemoveResource(ctx)
			return
		}

		core.LogAndAddError(ctx, &resp.Diagnostics, "Error reading Logs access token", fmt.Sprintf("Calling API: %v", err))

		return
	}

	ctx = core.LogResponse(ctx)

	err = mapFields(ctx, accessTokenResponse, &model)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error reading Logs access token", fmt.Sprintf("Processing response: %v", err))
		return
	}

	diags = resp.State.Set(ctx, model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "Logs access token read", map[string]any{
		"access_token_id": accessTokenID,
	})
}

func (r *logsAccessTokenResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) { // nolint:gocritic // function signature required by Terraform
	var model Model

	diags := req.Plan.Get(ctx, &model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx = core.InitProviderContext(ctx)

	projectID := model.ProjectID.ValueString()
	region := model.Region.ValueString()
	instanceID := model.InstanceID.ValueString()
	accessTokenID := model.AccessTokenID.ValueString()

	ctx = tflog.SetField(ctx, "project_id", projectID)
	ctx = tflog.SetField(ctx, "region", region)
	ctx = tflog.SetField(ctx, "instance_id", instanceID)
	ctx = tflog.SetField(ctx, "access_token_id", accessTokenID)

	payload, err := toUpdatePayload(ctx, &model)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error updating Logs access token", fmt.Sprintf("Creating API payload: %v", err))
		return
	}

	err = r.client.UpdateAccessToken(ctx, projectID, region, instanceID, accessTokenID).UpdateAccessTokenPayload(*payload).Execute()
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error updating Logs access token", fmt.Sprintf("Calling API: %v", err))
		return
	}

	ctx = core.LogResponse(ctx)

	accessTokenResponse, err := r.client.GetAccessToken(ctx, projectID, region, instanceID, accessTokenID).Execute()
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error updating Logs access token", fmt.Sprintf("Calling API: %v", err))
		return
	}

	err = mapFields(ctx, accessTokenResponse, &model)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error updating Logs access token", fmt.Sprintf("Processing response: %v", err))
		return
	}

	diags = resp.State.Set(ctx, model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "Logs access token updated", map[string]any{
		"access_token_id": accessTokenID,
	})
}

func (r *logsAccessTokenResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) { // nolint:gocritic // function signature required by Terraform
	var model Model

	diags := req.State.Get(ctx, &model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx = core.InitProviderContext(ctx)

	projectID := model.ProjectID.ValueString()
	region := model.Region.ValueString()
	instanceID := model.InstanceID.ValueString()
	accessTokenID := model.AccessTokenID.ValueString()

	ctx = tflog.SetField(ctx, "project_id", projectID)
	ctx = tflog.SetField(ctx, "region", region)
	ctx = tflog.SetField(ctx, "instance_id", instanceID)
	ctx = tflog.SetField(ctx, "access_token_id", accessTokenID)

	err := r.client.DeleteAccessToken(ctx, projectID, region, instanceID, accessTokenID).Execute()
	if err != nil {
		var oapiErr *oapierror.GenericOpenAPIError
		if errors.As(err, &oapiErr) && oapiErr.StatusCode == http.StatusNotFound {
			return
		}

		core.LogAndAddError(ctx, &resp.Diagnostics, "Error deleting Logs access token", fmt.Sprintf("Calling API: %v", err))

		return
	}

	ctx = core.LogResponse(ctx)

	tflog.Info(ctx, "Logs access token deleted")
}

func (r *logsAccessTokenResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	idParts := strings.Split(req.ID, core.Separator)
	if len(idParts) != 4 || idParts[0] == "" || idParts[1] == "" || idParts[2] == "" || idParts[3] == "" {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error importing Logs access token", fmt.Sprintf("Invalid import ID %q: expected format is `project_id`,`region`,`instance_id`,`access_token_id`", req.ID))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("project_id"), idParts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("region"), idParts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("instance_id"), idParts[2])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("access_token_id"), idParts[3])...)

	core.LogAndAddWarning(ctx, &resp.Diagnostics,
		"Logs access token imported with empty token",
		"The token is not imported as they are only available upon creation of a new access token. The token field will be empty.",
	)

	tflog.Info(ctx, "Logs access token state imported")
}

func toCreatePayload(ctx context.Context, diagnostics diag.Diagnostics, model *Model) (*logs.CreateAccessTokenPayload, error) {
	if model == nil {
		return nil, fmt.Errorf("missing model")
	}

	labels, err := tfutils.LabelsToPayload(ctx, model.Labels)
	if err != nil {
		return nil, fmt.Errorf("converting labels: %w", err)
	}

	payload := &logs.CreateAccessTokenPayload{
		Description: conversion.StringValueToPointer(model.Description),
		DisplayName: model.DisplayName.ValueString(),
		Lifetime:    conversion.Int32ValueToPointer(model.Lifetime),
		Labels:      &labels,
	}

	if !(tfutils.IsUndefined(model.Permissions)) {
		var permissions []string

		permissionDiags := model.Permissions.ElementsAs(ctx, &permissions, false)
		diagnostics.Append(permissionDiags...)

		if !permissionDiags.HasError() {
			payload.Permissions = tfutils.Map(permissions, func(t string) logs.PermissionsInner {
				return logs.PermissionsInner(t)
			})
		}
	}

	return payload, nil
}

func mapFields(ctx context.Context, accessToken *logs.AccessToken, model *Model) error {
	if accessToken == nil {
		return fmt.Errorf("access token is nil")
	}

	if model == nil {
		return fmt.Errorf("model is nil")
	}

	var accessTokenID string
	if model.AccessTokenID.ValueString() != "" {
		accessTokenID = model.AccessTokenID.ValueString()
	} else if accessToken.Id != "" {
		accessTokenID = accessToken.Id
	} else {
		return fmt.Errorf("access token id not present")
	}

	model.ID = tfutils.BuildInternalTerraformId(model.ProjectID.ValueString(), model.Region.ValueString(), model.InstanceID.ValueString(), accessTokenID)
	model.AccessTokenID = types.StringValue(accessTokenID)
	model.Region = types.StringValue(model.Region.ValueString())
	model.Creator = types.StringValue(accessToken.Creator)
	model.Description = types.StringPointerValue(accessToken.Description)
	model.DisplayName = types.StringValue(accessToken.DisplayName)
	model.Expires = types.BoolValue(accessToken.Expires)
	model.Status = types.StringValue(string(accessToken.Status))

	model.ValidUntil = types.StringNull()
	if accessToken.ValidUntil != nil {
		model.ValidUntil = types.StringValue(accessToken.ValidUntil.Format(time.RFC3339))
	}

	if accessToken.AccessToken != nil {
		model.AccessToken = types.StringValue(*accessToken.AccessToken)
	}

	permissionList := types.ListNull(types.StringType)

	var diags diag.Diagnostics
	if len(accessToken.Permissions) > 0 {
		permissionList, diags = types.ListValueFrom(ctx, types.StringType, accessToken.Permissions)
		if diags.HasError() {
			return fmt.Errorf("mapping permissions: %w", core.DiagsToError(diags))
		}
	}

	model.Permissions = permissionList

	labels, err := tfutils.MapLabels(ctx, accessToken.Labels, model.Labels)
	if err != nil {
		return fmt.Errorf("mapping labels: %w", err)
	}

	model.Labels = labels

	return nil
}

func toUpdatePayload(ctx context.Context, model *Model) (*logs.UpdateAccessTokenPayload, error) {
	if model == nil {
		return nil, fmt.Errorf("missing model")
	}

	labels, err := tfutils.LabelsToPayload(ctx, model.Labels)
	if err != nil {
		return nil, fmt.Errorf("converting labels: %w", err)
	}

	payload := &logs.UpdateAccessTokenPayload{
		Description: conversion.StringValueToPointer(model.Description),
		DisplayName: conversion.StringValueToPointer(model.DisplayName),
		Labels:      &labels,
	}

	return payload, nil
}
