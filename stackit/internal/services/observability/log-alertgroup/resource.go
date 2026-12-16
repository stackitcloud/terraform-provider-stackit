package logalertgroup

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/stackitcloud/stackit-sdk-go/core/oapierror"
	observabilitySdk "github.com/stackitcloud/stackit-sdk-go/services/observability/v1api"

	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/conversion"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/core"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/utils"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/validate"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ resource.Resource                = &logAlertGroupResource{}
	_ resource.ResourceWithConfigure   = &logAlertGroupResource{}
	_ resource.ResourceWithImportState = &logAlertGroupResource{}
)

type Model struct {
	Id         types.String `tfsdk:"id"`
	ProjectId  types.String `tfsdk:"project_id"`
	InstanceId types.String `tfsdk:"instance_id"`
	Name       types.String `tfsdk:"name"`
	Interval   types.String `tfsdk:"interval"`
	Rules      types.List   `tfsdk:"rules"`
}

type rule struct {
	Alert       types.String `tfsdk:"alert"`
	Annotations types.Map    `tfsdk:"annotations"`
	Labels      types.Map    `tfsdk:"labels"`
	Expression  types.String `tfsdk:"expression"`
	For         types.String `tfsdk:"for"`
	Record      types.String `tfsdk:"record"`
}

var ruleTypes = map[string]attr.Type{
	"alert":       basetypes.StringType{},
	"annotations": basetypes.MapType{ElemType: types.StringType},
	"labels":      basetypes.MapType{ElemType: types.StringType},
	"expression":  basetypes.StringType{},
	"for":         basetypes.StringType{},
	"record":      basetypes.StringType{},
}

// Descriptions for the resource and data source schemas are centralized here.
var descriptions = map[string]string{
	"id":          "Terraform's internal resource ID. It is structured as \"`project_id`,`instance_id`,`name`\".",
	"project_id":  "STACKIT project ID to which the log alert group is associated.",
	"instance_id": "Observability instance ID to which the log alert group is associated.",
	"name":        "The name of the log alert group. Is the identifier and must be unique in the group.",
	"interval":    "Specifies the frequency at which rules within the group are evaluated. The interval must be at least 60 seconds and defaults to 60 seconds if not set. Supported formats include hours, minutes, and seconds, either singly or in combination. Examples of valid formats are: '5h30m40s', '5h', '5h30m', '60m', and '60s'.",
	"alert":       "The name of the alert rule. Is the identifier and must be unique in the group.",
	"expression":  "The LogQL expression to evaluate. Every evaluation cycle this is evaluated at the current time, and all resultant time series become pending/firing alerts.",
	"for":         "Alerts are considered firing once they have been returned for this long. Alerts which have not yet fired for long enough are considered pending. Default is 0s",
	"labels":      "A map of key:value. Labels to add or overwrite for each alert",
	"annotations": "A map of key:value. Annotations to add or overwrite for each alert",
	"record":      "The name of the metric. It's the identifier and must be unique in the group.",
}

// NewLogAlertGroupResource is a helper function to simplify the provider implementation.
func NewLogAlertGroupResource() resource.Resource {
	return &logAlertGroupResource{}
}

// alertGroupResource is the resource implementation.
type logAlertGroupResource struct {
	client observabilitySdk.DefaultAPI
}

// Metadata returns the resource type name.
func (r *logAlertGroupResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_observability_logalertgroup"
}

// Configure adds the provider configured client to the resource.
func (r *logAlertGroupResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	providerData, clients, ok := core.ParseProviderData(ctx, req.ProviderData, &resp.Diagnostics)
	if !ok {
		return
	}

	if !core.ValidateServiceRegion(ctx, &providerData, "Observability", &resp.Diagnostics) {
		return
	}

	r.client = clients.ObservabilityV1Client

	tflog.Info(ctx, "Observability log alert group client configured")
}

func (r *logAlertGroupResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var resourceModel Model
	resp.Diagnostics.Append(req.Config.Get(ctx, &resourceModel)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if resourceModel.Rules.IsUnknown() || resourceModel.Rules.IsNull() {
		return
	}

	rules := &[]rule{}
	diags := resourceModel.Rules.ElementsAs(ctx, rules, false)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// check every rule if the requirements are met, if one fails the whole config fails
	rs := *rules
	for i := range rs {
		// either `alert` or `record` is needed
		if rs[i].Alert.IsNull() && rs[i].Record.IsNull() {
			core.LogAndAddError(ctx, &resp.Diagnostics, "Error configuring log alert group", "You need to provide either `alert` or `record` for a `rule`.")
		}

		// both are set, only one is allowed
		if !rs[i].Alert.IsNull() && !rs[i].Record.IsNull() {
			core.LogAndAddError(ctx, &resp.Diagnostics, "Error configuring log alert group", "Both `alert` and `record` were set for a `rule`. Only one is allowed.")
		}

		// if record is set, `annotations` and `for` are not allowed
		if (!rs[i].Record.IsNull() && !rs[i].Record.IsUnknown()) && ((!rs[i].Annotations.IsNull() && !rs[i].Annotations.IsUnknown()) || (!rs[i].For.IsNull() && !rs[i].For.IsUnknown())) {
			core.LogAndAddError(ctx, &resp.Diagnostics, "Error configuring log alert group", "Setting either `annotations` or `for` when using `record` is not allowed.")
		}
	}
}

// Schema defines the schema for the resource.
func (r *logAlertGroupResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Observability log alert group resource schema. Used to create alerts based on logs (Loki). Must have a `region` specified in the provider configuration. This service is only available when the provider is configured with `default_region = \"eu01\"`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: descriptions["id"],
				Computed:    true,
			},
			"project_id": schema.StringAttribute{
				Description: descriptions["project_id"],
				Required:    true,
				Validators: []validator.String{
					validate.UUID(),
					validate.NoSeparator(),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"instance_id": schema.StringAttribute{
				Description: descriptions["instance_id"],
				Required:    true,
				Validators: []validator.String{
					validate.UUID(),
					validate.NoSeparator(),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Description: descriptions["name"],
				Required:    true,
				Validators: []validator.String{
					validate.NoSeparator(),
					stringvalidator.LengthBetween(1, 200),
					stringvalidator.RegexMatches(
						regexp.MustCompile(`^[a-zA-Z0-9-]+$`),
						"must match expression",
					),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"interval": schema.StringAttribute{
				Description: descriptions["interval"],
				Optional:    true,
				Computed:    true,
				Validators: []validator.String{
					validate.ValidDurationString(),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"rules": schema.ListNestedAttribute{
				Description: "Rules for the log alert group",
				Required:    true,
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"alert": schema.StringAttribute{
							Description: descriptions["alert"],
							Optional:    true,
							Validators: []validator.String{
								stringvalidator.RegexMatches(
									regexp.MustCompile(`^[a-zA-Z0-9-]+$`),
									"must match expression",
								),
								stringvalidator.LengthBetween(1, 200),
							},
						},
						"expression": schema.StringAttribute{
							Description: descriptions["expression"],
							Required:    true,
							Validators: []validator.String{
								stringvalidator.LengthBetween(1, 600),
								// The API currently accepts expressions with trailing newlines but does not return them,
								// leading to inconsistent Terraform results. This issue has been reported to the Obs team.
								// Until it is resolved, we proactively notify users if their input contains a trailing newline.
								validate.ValidNoTrailingNewline(),
							},
						},
						"for": schema.StringAttribute{
							Description: descriptions["for"],
							Optional:    true,
							Validators: []validator.String{
								stringvalidator.LengthBetween(2, 8),
								validate.ValidDurationString(),
							},
						},
						"labels": schema.MapAttribute{
							Description: descriptions["labels"],
							Optional:    true,
							ElementType: types.StringType,
							Validators: []validator.Map{
								mapvalidator.KeysAre(stringvalidator.LengthAtMost(200)),
								mapvalidator.ValueStringsAre(stringvalidator.LengthAtMost(200)),
								mapvalidator.SizeAtMost(10),
							},
						},
						"annotations": schema.MapAttribute{
							Description: descriptions["annotations"],
							Optional:    true,
							ElementType: types.StringType,
							Validators: []validator.Map{
								mapvalidator.KeysAre(stringvalidator.LengthAtMost(200)),
								mapvalidator.ValueStringsAre(stringvalidator.LengthAtMost(200)),
								mapvalidator.SizeAtMost(5),
							},
						},
						"record": schema.StringAttribute{
							Description: descriptions["record"],
							Optional:    true,
							Validators: []validator.String{
								stringvalidator.RegexMatches(
									regexp.MustCompile(`^[a-zA-Z0-9:_]+$`),
									"must match expression",
								),
								stringvalidator.LengthBetween(1, 300),
							},
						},
					},
				},
			},
		},
	}
}

// Create creates the resource and sets the initial Terraform state.
func (r *logAlertGroupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) { // nolint:gocritic // function signature required by Terraform
	// Retrieve values from plan
	var model Model

	diags := req.Plan.Get(ctx, &model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx = core.InitProviderContext(ctx)

	projectId := model.ProjectId.ValueString()
	instanceId := model.InstanceId.ValueString()
	alertGroupName := model.Name.ValueString()
	ctx = tflog.SetField(ctx, "project_id", projectId)
	ctx = tflog.SetField(ctx, "log_alert_group_name", alertGroupName)
	ctx = tflog.SetField(ctx, "instance_id", instanceId)

	payload, err := toCreatePayload(ctx, &model)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error creating alertgroup", fmt.Sprintf("Creating API payload: %v", err))
		return
	}

	createAlertGroupResp, err := r.client.CreateLogsAlertgroups(ctx, instanceId, projectId).CreateLogsAlertgroupsPayload(*payload).Execute()
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error creating alertgroup", fmt.Sprintf("Creating API payload: %v", err))
		return
	}

	ctx = core.LogResponse(ctx)

	// Write id attributes to state before polling via the wait handler - just in case anything goes wrong during the wait handler
	ctx = utils.SetAndLogStateFields(ctx, &resp.Diagnostics, &resp.State, map[string]any{
		"project_id":  projectId,
		"instance_id": instanceId,
		"name":        alertGroupName,
	})
	if resp.Diagnostics.HasError() {
		return
	}

	// all log alert groups are returned. We have to search the map for the one corresponding to our name
	for _, alertGroup := range createAlertGroupResp.Data {
		if model.Name.ValueString() != alertGroup.Name {
			continue
		}

		err = mapFields(ctx, &alertGroup, &model)
		if err != nil {
			core.LogAndAddError(ctx, &resp.Diagnostics, "Error creating log alert group", fmt.Sprintf("Processing API payload: %v", err))
			return
		}
	}

	// Set the state with fully populated data.
	diags = resp.State.Set(ctx, model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "log alert group created")
}

// Read refreshes the Terraform state with the latest data.
func (r *logAlertGroupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) { // nolint:gocritic // function signature required by Terraform
	var model Model

	diags := req.State.Get(ctx, &model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx = core.InitProviderContext(ctx)

	projectId := model.ProjectId.ValueString()
	instanceId := model.InstanceId.ValueString()
	alertGroupName := model.Name.ValueString()
	ctx = tflog.SetField(ctx, "project_id", projectId)
	ctx = tflog.SetField(ctx, "log_alert_group_name", alertGroupName)
	ctx = tflog.SetField(ctx, "instance_id", instanceId)

	readAlertGroupResp, err := r.client.GetLogsAlertgroup(ctx, alertGroupName, instanceId, projectId).Execute()
	if err != nil {
		var oapiErr *oapierror.GenericOpenAPIError
		if errors.As(err, &oapiErr) && oapiErr.StatusCode == http.StatusNotFound {
			resp.State.RemoveResource(ctx)
			return
		}

		core.LogAndAddError(ctx, &resp.Diagnostics, "Error reading log alert group", fmt.Sprintf("Calling API: %v", err))

		return
	}

	ctx = core.LogResponse(ctx)

	err = mapFields(ctx, &readAlertGroupResp.Data, &model)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error reading log alert group", fmt.Sprintf("Error processing API response: %v", err))
		return
	}

	// Set the updated state.
	diags = resp.State.Set(ctx, &model)
	resp.Diagnostics.Append(diags...)
}

// Update attempts to update the resource. In this case, alertgroups cannot be updated.
// The Update function is redundant since any modifications will
// automatically trigger a resource recreation through Terraform's built-in
// lifecycle management.
func (r *logAlertGroupResource) Update(ctx context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) { // nolint:gocritic // function signature required by Terraform
	core.LogAndAddError(ctx, &resp.Diagnostics, "Error updating log alert group", "Observability log alert groups can't be updated")
}

// Delete deletes the resource and removes the Terraform state on success.
func (r *logAlertGroupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) { // nolint:gocritic // function signature required by Terraform
	// Retrieve values from state
	var model Model

	diags := req.State.Get(ctx, &model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx = core.InitProviderContext(ctx)

	projectId := model.ProjectId.ValueString()
	instanceId := model.InstanceId.ValueString()
	alertGroupName := model.Name.ValueString()
	ctx = tflog.SetField(ctx, "project_id", projectId)
	ctx = tflog.SetField(ctx, "log_alert_group_name", alertGroupName)
	ctx = tflog.SetField(ctx, "instance_id", instanceId)

	_, err := r.client.DeleteLogsAlertgroup(ctx, alertGroupName, instanceId, projectId).Execute()
	if err != nil {
		var oapiErr *oapierror.GenericOpenAPIError
		if errors.As(err, &oapiErr) && oapiErr.StatusCode == http.StatusNotFound {
			resp.State.RemoveResource(ctx)
			return
		}

		core.LogAndAddError(ctx, &resp.Diagnostics, "Error deleting log alert group", fmt.Sprintf("Calling API: %v", err))

		return
	}

	ctx = core.LogResponse(ctx)

	tflog.Info(ctx, "log alert group deleted")
}

// ImportState imports a resource into the Terraform state on success.
// The expected format of the resource import identifier is: project_id,instance_id,name
func (r *logAlertGroupResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	idParts := strings.Split(req.ID, core.Separator)

	if len(idParts) != 3 || idParts[0] == "" || idParts[1] == "" || idParts[2] == "" {
		core.LogAndAddError(ctx, &resp.Diagnostics,
			"Error importing scrape config",
			fmt.Sprintf("Expected import identifier with format: [project_id],[instance_id],[name]  Got: %q", req.ID),
		)

		return
	}

	ctx = utils.SetAndLogStateFields(ctx, &resp.Diagnostics, &resp.State, map[string]any{
		"project_id":  idParts[0],
		"instance_id": idParts[1],
		"name":        idParts[2],
	})
	tflog.Info(ctx, "Observability log alert group state imported")
}

// toCreatePayload generates the payload to create a new log alert group.
func toCreatePayload(ctx context.Context, model *Model) (*observabilitySdk.CreateLogsAlertgroupsPayload, error) {
	if model == nil {
		return nil, fmt.Errorf("nil model")
	}

	payload := observabilitySdk.CreateLogsAlertgroupsPayload{}

	if !utils.IsUndefined(model.Name) {
		payload.Name = model.Name.ValueString()
	}

	if !utils.IsUndefined(model.Interval) {
		payload.Interval = model.Interval.ValueStringPointer()
	}

	if !utils.IsUndefined(model.Rules) {
		rules, err := toRulesPayload(ctx, model)
		if err != nil {
			return nil, err
		}

		payload.Rules = rules
	}

	return &payload, nil
}

// toRulesPayload generates rules for create payload.
func toRulesPayload(ctx context.Context, model *Model) ([]observabilitySdk.CreateLogsAlertgroupsPayloadRulesInner, error) {
	if model.Rules.Elements() == nil || len(model.Rules.Elements()) == 0 {
		return []observabilitySdk.CreateLogsAlertgroupsPayloadRulesInner{}, nil
	}

	var rules []rule

	diags := model.Rules.ElementsAs(ctx, &rules, false)
	if diags.HasError() {
		return nil, core.DiagsToError(diags)
	}

	var oarrs []observabilitySdk.CreateLogsAlertgroupsPayloadRulesInner
	for i := range rules {
		rule := &rules[i]
		oarr := observabilitySdk.CreateLogsAlertgroupsPayloadRulesInner{}

		if !utils.IsUndefined(rule.Alert) {
			alert := conversion.StringValueToPointer(rule.Alert)
			if alert == nil {
				return nil, fmt.Errorf("found nil alert for rule[%d]", i)
			}

			oarr.Alert = alert
		}

		if !utils.IsUndefined(rule.Expression) {
			expression := conversion.StringValueToPointer(rule.Expression)
			if expression == nil {
				return nil, fmt.Errorf("found nil expression for rule[%d]", i)
			}

			oarr.Expr = *expression
		}

		if !utils.IsUndefined(rule.For) {
			for_ := conversion.StringValueToPointer(rule.For)
			if for_ == nil {
				return nil, fmt.Errorf("found nil expression for for_[%d]", i)
			}

			oarr.For = for_
		}

		if !utils.IsUndefined(rule.Labels) {
			labels, err := conversion.ToStringInterfaceMap(ctx, rule.Labels)
			if err != nil {
				return nil, fmt.Errorf("converting to Go map: %w", err)
			}

			oarr.Labels = labels
		}

		if !utils.IsUndefined(rule.Annotations) {
			annotations, err := conversion.ToStringInterfaceMap(ctx, rule.Annotations)
			if err != nil {
				return nil, fmt.Errorf("converting to Go map: %w", err)
			}

			oarr.Annotations = annotations
		}

		if !utils.IsUndefined(rule.Record) {
			record := conversion.StringValueToPointer(rule.Record)
			if record == nil {
				return nil, fmt.Errorf("found nil record for rule[%d]", i)
			}

			oarr.Record = record
		}

		oarrs = append(oarrs, oarr)
	}

	return oarrs, nil
}

// mapFields maps log alert group response to the model.
func mapFields(ctx context.Context, alertGroup *observabilitySdk.AlertGroup, model *Model) error {
	if alertGroup == nil {
		return fmt.Errorf("nil alertGroup")
	}

	if model == nil {
		return fmt.Errorf("nil model")
	}

	if utils.IsUndefined(model.Name) {
		return fmt.Errorf("empty name")
	}

	if utils.IsUndefined(model.ProjectId) {
		return fmt.Errorf("empty projectId")
	}

	if utils.IsUndefined(model.InstanceId) {
		return fmt.Errorf("empty instanceId")
	}

	var name string
	if !utils.IsUndefined(model.Name) {
		name = model.Name.ValueString()
	} else if alertGroup.Name != "" {
		name = alertGroup.Name
	} else {
		return fmt.Errorf("found empty name")
	}

	model.Name = types.StringValue(name)
	model.Id = utils.BuildInternalTerraformId(model.ProjectId.ValueString(), model.InstanceId.ValueString(), name)

	var interval string
	if !utils.IsUndefined(model.Interval) {
		interval = model.Interval.ValueString()
	} else if alertGroup.Interval != nil {
		interval = *alertGroup.Interval
	} else {
		return fmt.Errorf("found empty interval")
	}

	model.Interval = types.StringValue(interval)

	if alertGroup.Rules != nil {
		err := mapRules(ctx, alertGroup, model)
		if err != nil {
			return fmt.Errorf("map rules: %w", err)
		}
	}

	return nil
}

// mapRules maps alertGroup response rules to the model rules.
func mapRules(_ context.Context, alertGroup *observabilitySdk.AlertGroup, model *Model) error {
	var newRules []attr.Value

	for i, r := range alertGroup.Rules {
		ruleMap := map[string]attr.Value{
			"alert":       types.StringPointerValue(r.Alert),
			"expression":  types.StringValue(r.Expr),
			"for":         types.StringPointerValue(r.For),
			"labels":      types.MapNull(types.StringType),
			"annotations": types.MapNull(types.StringType),
			"record":      types.StringPointerValue(r.Record),
		}

		if r.Labels != nil {
			labelElems := map[string]attr.Value{}
			for k, v := range *r.Labels {
				labelElems[k] = types.StringValue(v)
			}

			ruleMap["labels"] = types.MapValueMust(types.StringType, labelElems)
		}

		if r.Annotations != nil {
			annoElems := map[string]attr.Value{}
			for k, v := range *r.Annotations {
				annoElems[k] = types.StringValue(v)
			}

			ruleMap["annotations"] = types.MapValueMust(types.StringType, annoElems)
		}

		ruleTf, diags := types.ObjectValue(ruleTypes, ruleMap)
		if diags.HasError() {
			return fmt.Errorf("mapping index %d: %w", i, core.DiagsToError(diags))
		}

		newRules = append(newRules, ruleTf)
	}

	rulesTf, diags := types.ListValue(types.ObjectType{AttrTypes: ruleTypes}, newRules)
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	model.Rules = rulesTf

	return nil
}
