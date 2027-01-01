package cdn

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/stackitcloud/stackit-sdk-go/core/oapierror"
	cdnSdk "github.com/stackitcloud/stackit-sdk-go/services/cdn/v1api"

	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/conversion"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/core"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/features"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/utils"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/validate"
)

const unknownOpenAPIEnumValue = "unknown_default_open_api"

// Ensure the implementation satisfies the expected interfaces.
var (
	_ resource.Resource                   = &wafCustomRuleResource{}
	_ resource.ResourceWithConfigure      = &wafCustomRuleResource{}
	_ resource.ResourceWithImportState    = &wafCustomRuleResource{}
	_ resource.ResourceWithValidateConfig = &wafCustomRuleResource{}

	nameRegex              = regexp.MustCompile(`^[a-zA-Z0-9]+$`)
	descriptionRegex       = regexp.MustCompile(`^[a-zA-Z0-9 ]*$`)
	customHeaderTokenRegex = regexp.MustCompile("^[!#$%&'*+.^_`|~0-9A-Za-z-]+$")

	validSimpleVariables   = validEnumValues(cdnSdk.AllowedWafCustomRuleSimpleVariableEnumValues)
	validPredefinedHeaders = validEnumValues(cdnSdk.AllowedWafCustomRulePredefinedHeaderEnumValues)
	validOperators         = validEnumValues(cdnSdk.AllowedWafCustomRuleOperatorEnumValues)
	validTransformations   = validEnumValues(cdnSdk.AllowedWafCustomRuleTransformationEnumValues)
)

var conditionSchemaDescriptions = map[string]string{
	"main":           "Ordered list of matching conditions (1 to 10 items). All conditions must match for the rule to trigger (logical AND).",
	"variable":       "Target request variable to inspect. Exactly one of `simple` or `request_header` must be set.",
	"simple":         "Simple request variable to inspect.",
	"request_header": "Request header selector. Exactly one of `predefined` or `custom` must be set.",
	"predefined":     "Predefined HTTP request header to inspect.",
	"custom":         "Custom HTTP request header name (RFC 9110 token).",
	"operator":       "Comparison operator applied to the variable value.",
	"value":          "Expected value to match against. When `operator` is `REGEX`, must be a valid regular expression. When `operator` is `MATCH_IP`, must be a single valid IPv4 or IPv6 address (CIDR ranges are not supported).",
}

var requestHeaderTypes = map[string]attr.Type{
	"predefined": types.StringType,
	"custom":     types.StringType,
}

var variableTypes = map[string]attr.Type{
	"simple":         types.StringType,
	"request_header": types.ObjectType{AttrTypes: requestHeaderTypes},
}

var conditionTypes = map[string]attr.Type{
	"variable": types.ObjectType{AttrTypes: variableTypes},
	"operator": types.StringType,
	"value":    types.StringType,
}

var wafCustomRuleSchemaDescriptions = map[string]string{
	"id":              "Terraform's internal resource identifier. It is structured as \"`project_id`,`rule_id`\".",
	"project_id":      "STACKIT project ID associated with the custom WAF rule.",
	"rule_id":         "Unique identifier of the custom WAF rule.",
	"name":            "Name of the custom WAF rule. Must contain only ASCII letters (`a-zA-Z`) and digits (`0-9`), between 1 and 255 characters.",
	"description":     "Optional human-readable description of the custom WAF rule. Must contain only ASCII letters (`a-zA-Z`), digits (`0-9`), and spaces, up to 1024 characters.",
	"transformations": "Ordered list of transformations applied to input values before matching conditions (0 to 5 items). Defaults to an empty list.",
	"created_at":      "Timestamp when the custom WAF rule was created (RFC3339).",
	"updated_at":      "Timestamp when the custom WAF rule was last updated (RFC3339).",
}

type RequestHeaderModel struct {
	Predefined types.String `tfsdk:"predefined"`
	Custom     types.String `tfsdk:"custom"`
}

type VariableModel struct {
	Simple        types.String `tfsdk:"simple"`
	RequestHeader types.Object `tfsdk:"request_header"`
}

type ConditionModel struct {
	Variable types.Object `tfsdk:"variable"`
	Operator types.String `tfsdk:"operator"`
	Value    types.String `tfsdk:"value"`
}

type WafCustomRuleModel struct {
	ID              types.String `tfsdk:"id"`
	ProjectId       types.String `tfsdk:"project_id"`
	RuleId          types.String `tfsdk:"rule_id"`
	Name            types.String `tfsdk:"name"`
	Description     types.String `tfsdk:"description"`
	Conditions      types.List   `tfsdk:"conditions"`
	Transformations types.List   `tfsdk:"transformations"`
	CreatedAt       types.String `tfsdk:"created_at"`
	UpdatedAt       types.String `tfsdk:"updated_at"`
}

type wafCustomRuleResource struct {
	client cdnSdk.DefaultAPI
}

func NewWafCustomRuleResource() resource.Resource {
	return &wafCustomRuleResource{}
}

func validEnumValues[T ~string](values []T) []string {
	result := make([]string, 0, len(values))
	for _, v := range values {
		if string(v) == unknownOpenAPIEnumValue {
			continue
		}

		result = append(result, string(v))
	}

	return result
}

func (r *wafCustomRuleResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	providerData, clients, ok := core.ParseProviderData(ctx, req.ProviderData, &resp.Diagnostics)
	if !ok {
		return
	}

	features.CheckBetaResourcesEnabled(ctx, &providerData, &resp.Diagnostics, "stackit_cdn_waf_custom_rule", core.Resource)
	if resp.Diagnostics.HasError() {
		return
	}

	r.client = clients.CdnV1Client

	tflog.Info(ctx, "CDN client configured")
}

func (r *wafCustomRuleResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_cdn_waf_custom_rule"
}

func (r *wafCustomRuleResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: features.AddBetaDescription(
			"CDN Custom WAF Rule resource schema. Manages project-level custom WAF rules that can be attached to `PREMIUM` CDN distributions via `enabled_rule_ids` or `log_only_rule_ids`.",
			core.Resource,
		),
		Description: "CDN Custom WAF Rule resource schema.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: wafCustomRuleSchemaDescriptions["id"],
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"project_id": schema.StringAttribute{
				Description: wafCustomRuleSchemaDescriptions["project_id"],
				Required:    true,
				Validators: []validator.String{
					validate.UUID(),
					validate.NoSeparator(),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"rule_id": schema.StringAttribute{
				Description: wafCustomRuleSchemaDescriptions["rule_id"],
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Description: wafCustomRuleSchemaDescriptions["name"],
				Required:    true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 255),
					stringvalidator.RegexMatches(
						nameRegex,
						"must contain only ASCII letters (a-zA-Z) and digits (0-9)",
					),
				},
			},
			"description": schema.StringAttribute{
				Description: wafCustomRuleSchemaDescriptions["description"],
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtMost(1024),
					stringvalidator.RegexMatches(
						descriptionRegex,
						"must contain only ASCII letters (a-zA-Z), digits (0-9), and spaces",
					),
				},
			},
			"conditions": schema.ListNestedAttribute{
				Description: conditionSchemaDescriptions["main"],
				Required:    true,
				Validators: []validator.List{
					listvalidator.SizeBetween(1, 10),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"variable": schema.SingleNestedAttribute{
							Description: conditionSchemaDescriptions["variable"],
							Required:    true,
							Attributes: map[string]schema.Attribute{
								"simple": schema.StringAttribute{
									Description: conditionSchemaDescriptions["simple"] + " " + utils.FormatPossibleValues(validSimpleVariables...),
									Optional:    true,
									Validators: []validator.String{
										stringvalidator.OneOf(validSimpleVariables...),
									},
								},
								"request_header": schema.SingleNestedAttribute{
									Description: conditionSchemaDescriptions["request_header"],
									Optional:    true,
									Attributes: map[string]schema.Attribute{
										"predefined": schema.StringAttribute{
											Description: conditionSchemaDescriptions["predefined"] + " " + utils.FormatPossibleValues(validPredefinedHeaders...),
											Optional:    true,
											Validators: []validator.String{
												stringvalidator.OneOf(validPredefinedHeaders...),
											},
										},
										"custom": schema.StringAttribute{
											Description: conditionSchemaDescriptions["custom"],
											Optional:    true,
											Validators: []validator.String{
												stringvalidator.LengthBetween(1, 255),
												stringvalidator.RegexMatches(
													customHeaderTokenRegex,
													"must be a valid HTTP header name (RFC 9110 token)",
												),
											},
										},
									},
								},
							},
						},
						"operator": schema.StringAttribute{
							Description: conditionSchemaDescriptions["operator"] + " " + utils.FormatPossibleValues(validOperators...),
							Required:    true,
							Validators: []validator.String{
								stringvalidator.OneOf(validOperators...),
							},
						},
						"value": schema.StringAttribute{
							Description: conditionSchemaDescriptions["value"],
							Required:    true,
							Validators: []validator.String{
								stringvalidator.LengthBetween(1, 1024),
							},
						},
					},
				},
			},
			"transformations": schema.ListAttribute{
				Description: wafCustomRuleSchemaDescriptions["transformations"] + " " + utils.FormatPossibleValues(validTransformations...),
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Default:     listdefault.StaticValue(types.ListValueMust(types.StringType, []attr.Value{})),
				Validators: []validator.List{
					listvalidator.SizeAtMost(5),
					listvalidator.NoNullValues(),
					listvalidator.UniqueValues(),
					listvalidator.ValueStringsAre(stringvalidator.OneOf(validTransformations...)),
				},
			},
			"created_at": schema.StringAttribute{
				Description: wafCustomRuleSchemaDescriptions["created_at"],
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"updated_at": schema.StringAttribute{
				Description: wafCustomRuleSchemaDescriptions["updated_at"],
				Computed:    true,
			},
		},
	}
}

func (r *wafCustomRuleResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var model WafCustomRuleModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if utils.IsUndefined(model.Conditions) {
		return
	}

	for i, elem := range model.Conditions.Elements() {
		if elem.IsNull() || elem.IsUnknown() {
			continue
		}

		objElem, ok := elem.(basetypes.ObjectValue)
		if !ok {
			continue
		}

		var cond ConditionModel

		diags := objElem.As(ctx, &cond, basetypes.ObjectAsOptions{})
		resp.Diagnostics.Append(diags...)

		if diags.HasError() {
			continue
		}

		condPath := path.Root("conditions").AtListIndex(i)

		validateConditionVariable(ctx, cond.Variable, condPath.AtName("variable"), resp)
		validateConditionValue(cond.Operator, cond.Value, condPath.AtName("value"), resp)
	}
}

func validateConditionVariable(ctx context.Context, varObj types.Object, varPath path.Path, resp *resource.ValidateConfigResponse) {
	if utils.IsUndefined(varObj) {
		return
	}

	var variable VariableModel

	diags := varObj.As(ctx, &variable, basetypes.ObjectAsOptions{})
	resp.Diagnostics.Append(diags...)

	if diags.HasError() {
		return
	}

	// Skip exclusivity check while either selector is unknown during plan.
	if !variable.Simple.IsUnknown() && !variable.RequestHeader.IsUnknown() {
		hasSimple := !variable.Simple.IsNull()

		hasHeader := !variable.RequestHeader.IsNull()
		if hasSimple == hasHeader {
			resp.Diagnostics.AddAttributeError(
				varPath,
				"Invalid condition variable",
				"Exactly one of `simple` or `request_header` must be set.",
			)
		}
	}

	if utils.IsUndefined(variable.RequestHeader) {
		return
	}

	var header RequestHeaderModel

	diags = variable.RequestHeader.As(ctx, &header, basetypes.ObjectAsOptions{})
	resp.Diagnostics.Append(diags...)

	if diags.HasError() {
		return
	}

	if !header.Predefined.IsUnknown() && !header.Custom.IsUnknown() {
		hasPredefined := !header.Predefined.IsNull()

		hasCustom := !header.Custom.IsNull()
		if hasPredefined == hasCustom {
			resp.Diagnostics.AddAttributeError(
				varPath.AtName("request_header"),
				"Invalid request header selector",
				"Exactly one of `predefined` or `custom` must be set.",
			)
		}
	}
}

func validateConditionValue(operator, value types.String, valuePath path.Path, resp *resource.ValidateConfigResponse) {
	if utils.IsUndefined(operator) || utils.IsUndefined(value) {
		return
	}

	val := value.ValueString()

	switch cdnSdk.WafCustomRuleOperator(operator.ValueString()) {
	case cdnSdk.WAFCUSTOMRULEOPERATOR_REGEX:
		if _, err := regexp.Compile(val); err != nil {
			resp.Diagnostics.AddAttributeError(
				valuePath,
				"Invalid regular expression",
				fmt.Sprintf("Condition value must be a valid regular expression when operator is REGEX: %v", err),
			)
		}
	case cdnSdk.WAFCUSTOMRULEOPERATOR_MATCH_IP:
		addr, err := netip.ParseAddr(val)
		if err != nil || addr.Zone() != "" {
			resp.Diagnostics.AddAttributeError(
				valuePath,
				"Invalid IP address",
				fmt.Sprintf("Condition value must be a single valid IPv4 or IPv6 address (CIDR ranges are not supported) when operator is MATCH_IP, got %q.", val),
			)
		}
	}
}

func (r *wafCustomRuleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) { // nolint:gocritic // function signature required by Terraform
	var model WafCustomRuleModel

	diags := req.Plan.Get(ctx, &model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx = core.InitProviderContext(ctx)

	projectId := model.ProjectId.ValueString()
	ctx = tflog.SetField(ctx, "project_id", projectId)

	payload, err := toCreatePayload(ctx, &model)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error creating CDN WAF custom rule", fmt.Sprintf("Creating API payload: %v", err))
		return
	}

	createResp, err := r.client.CreateWafCustomRule(ctx, projectId).CreateWafCustomRulePayload(*payload).Execute()
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error creating CDN WAF custom rule", fmt.Sprintf("Calling API: %v", err))
		return
	}

	ctx = core.LogResponse(ctx)

	if createResp.CustomRule.Id == "" {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error creating CDN WAF custom rule", "Got empty custom WAF rule id")
		return
	}

	ctx = tflog.SetField(ctx, "rule_id", createResp.CustomRule.Id)

	err = mapWafCustomRuleResourceFields(&createResp.CustomRule, &model)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error creating CDN WAF custom rule", fmt.Sprintf("Processing API payload: %v", err))
		return
	}

	diags = resp.State.Set(ctx, model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "CDN WAF custom rule created")
}

func (r *wafCustomRuleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) { // nolint:gocritic // function signature required by Terraform
	var model WafCustomRuleModel

	diags := req.State.Get(ctx, &model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	projectId := model.ProjectId.ValueString()

	ruleId := model.RuleId.ValueString()
	if ruleId == "" {
		resp.State.RemoveResource(ctx)
		return
	}

	ctx = core.InitProviderContext(ctx)
	ctx = tflog.SetField(ctx, "project_id", projectId)
	ctx = tflog.SetField(ctx, "rule_id", ruleId)

	wafCustomRuleResp, err := r.client.GetWafCustomRule(ctx, projectId, ruleId).Execute()
	if err != nil {
		var oapiErr *oapierror.GenericOpenAPIError
		if errors.As(err, &oapiErr) && oapiErr.StatusCode == http.StatusNotFound {
			resp.State.RemoveResource(ctx)
			return
		}

		core.LogAndAddError(ctx, &resp.Diagnostics, "Error reading CDN WAF custom rule", fmt.Sprintf("Calling API: %v", err))

		return
	}

	ctx = core.LogResponse(ctx)

	err = mapWafCustomRuleResourceFields(&wafCustomRuleResp.CustomRule, &model)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error reading CDN WAF custom rule", fmt.Sprintf("Processing API payload: %v", err))
		return
	}

	diags = resp.State.Set(ctx, model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "CDN WAF custom rule read")
}

func (r *wafCustomRuleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) { // nolint:gocritic // function signature required by Terraform
	var planModel WafCustomRuleModel

	diags := req.Plan.Get(ctx, &planModel)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var stateModel WafCustomRuleModel

	diags = req.State.Get(ctx, &stateModel)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	payload, hasChanges, err := toPatchPayload(ctx, &planModel, &stateModel)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error updating CDN WAF custom rule", fmt.Sprintf("Creating API payload: %v", err))
		return
	}

	// Never send an empty RFC 7396 merge patch object to the API.
	if !hasChanges {
		diags = resp.State.Set(ctx, stateModel)
		resp.Diagnostics.Append(diags...)

		return
	}

	ctx = core.InitProviderContext(ctx)

	projectId := planModel.ProjectId.ValueString()
	ruleId := planModel.RuleId.ValueString()
	ctx = tflog.SetField(ctx, "project_id", projectId)
	ctx = tflog.SetField(ctx, "rule_id", ruleId)

	patchResp, err := r.client.PatchWafCustomRule(ctx, projectId, ruleId).PatchWafCustomRulePayload(*payload).Execute()
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error updating CDN WAF custom rule", fmt.Sprintf("Calling API: %v", err))
		return
	}

	ctx = core.LogResponse(ctx)

	err = mapWafCustomRuleResourceFields(&patchResp.CustomRule, &planModel)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error updating CDN WAF custom rule", fmt.Sprintf("Processing API payload: %v", err))
		return
	}

	diags = resp.State.Set(ctx, planModel)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "CDN WAF custom rule updated")
}

func (r *wafCustomRuleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) { // nolint:gocritic // function signature required by Terraform
	var model WafCustomRuleModel

	diags := req.State.Get(ctx, &model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx = core.InitProviderContext(ctx)

	projectId := model.ProjectId.ValueString()
	ruleId := model.RuleId.ValueString()
	ctx = tflog.SetField(ctx, "project_id", projectId)
	ctx = tflog.SetField(ctx, "rule_id", ruleId)

	_, err := r.client.DeleteWafCustomRule(ctx, projectId, ruleId).Execute()
	if err != nil {
		var oapiErr *oapierror.GenericOpenAPIError
		if errors.As(err, &oapiErr) {
			if oapiErr.StatusCode == http.StatusNotFound {
				resp.State.RemoveResource(ctx)
				return
			}

			if oapiErr.StatusCode == http.StatusConflict {
				core.LogAndAddError(
					ctx,
					&resp.Diagnostics,
					"Error deleting CDN WAF custom rule",
					fmt.Sprintf("Custom WAF rule %q is still attached to one or more CDN distributions. Remove its rule_id from enabled_rule_ids and log_only_rule_ids on all distributions before deleting it. API error: %v", ruleId, err),
				)

				return
			}
		}

		core.LogAndAddError(ctx, &resp.Diagnostics, "Error deleting CDN WAF custom rule", fmt.Sprintf("Calling API: %v", err))

		return
	}

	ctx = core.LogResponse(ctx)

	tflog.Info(ctx, "CDN WAF custom rule deleted")
}

func (r *wafCustomRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	idParts := strings.Split(req.ID, core.Separator)
	if len(idParts) != 2 || idParts[0] == "" || idParts[1] == "" {
		core.LogAndAddError(
			ctx,
			&resp.Diagnostics,
			"Error importing CDN WAF custom rule",
			fmt.Sprintf("Expected import identifier on the format: [project_id]%q[rule_id], got %q", core.Separator, req.ID),
		)

		return
	}

	if _, err := uuid.Parse(idParts[0]); err != nil {
		core.LogAndAddError(
			ctx,
			&resp.Diagnostics,
			"Error importing CDN WAF custom rule",
			fmt.Sprintf("Invalid project_id %q in import identifier: must be a valid UUID", idParts[0]),
		)

		return
	}

	if _, err := uuid.Parse(idParts[1]); err != nil {
		core.LogAndAddError(
			ctx,
			&resp.Diagnostics,
			"Error importing CDN WAF custom rule",
			fmt.Sprintf("Invalid rule_id %q in import identifier: must be a valid UUID", idParts[1]),
		)

		return
	}

	ctx = utils.SetAndLogStateFields(ctx, &resp.Diagnostics, &resp.State, map[string]any{
		"project_id": idParts[0],
		"rule_id":    idParts[1],
	})

	tflog.Info(ctx, "CDN WAF custom rule state imported")
}

func toCreatePayload(ctx context.Context, model *WafCustomRuleModel) (*cdnSdk.CreateWafCustomRulePayload, error) {
	if model == nil {
		return nil, fmt.Errorf("missing model")
	}

	conditions, err := toSDKConditions(ctx, model.Conditions)
	if err != nil {
		return nil, fmt.Errorf("converting conditions: %w", err)
	}

	transformations, err := toSDKTransformations(model.Transformations)
	if err != nil {
		return nil, fmt.Errorf("converting transformations: %w", err)
	}

	payload := cdnSdk.NewCreateWafCustomRulePayload(conditions, model.Name.ValueString())
	if desc := conversion.StringValueToPointer(model.Description); desc != nil {
		payload.SetDescription(*desc)
	}

	payload.SetTransformations(transformations)

	return payload, nil
}

func toPatchPayload(ctx context.Context, plan, state *WafCustomRuleModel) (*cdnSdk.PatchWafCustomRulePayload, bool, error) {
	if plan == nil || state == nil {
		return nil, false, fmt.Errorf("missing plan or state model")
	}

	payload := cdnSdk.NewPatchWafCustomRulePayload()
	hasChanges := false

	if !plan.Name.Equal(state.Name) {
		payload.SetName(plan.Name.ValueString())

		hasChanges = true
	}

	if !plan.Description.Equal(state.Description) {
		if plan.Description.IsNull() {
			// RFC 7396 requires explicit null to clear description.
			payload.SetDescriptionNil()
		} else {
			payload.SetDescription(plan.Description.ValueString())
		}

		hasChanges = true
	}

	if !plan.Conditions.Equal(state.Conditions) {
		conditions, err := toSDKConditions(ctx, plan.Conditions)
		if err != nil {
			return nil, false, fmt.Errorf("converting conditions: %w", err)
		}

		payload.SetConditions(conditions)

		hasChanges = true
	}

	if !plan.Transformations.Equal(state.Transformations) {
		transformations, err := toSDKTransformations(plan.Transformations)
		if err != nil {
			return nil, false, fmt.Errorf("converting transformations: %w", err)
		}

		payload.SetTransformations(transformations)

		hasChanges = true
	}

	return payload, hasChanges, nil
}

func toSDKConditions(ctx context.Context, tfConditions types.List) ([]cdnSdk.WafCustomRuleCondition, error) {
	if utils.IsUndefined(tfConditions) {
		return nil, fmt.Errorf("conditions cannot be null or unknown")
	}

	var condModels []ConditionModel

	diags := tfConditions.ElementsAs(ctx, &condModels, false)
	if diags.HasError() {
		return nil, core.DiagsToError(diags)
	}

	conditions := make([]cdnSdk.WafCustomRuleCondition, 0, len(condModels))
	for i, cm := range condModels {
		if utils.IsUndefined(cm.Variable) {
			return nil, fmt.Errorf("condition[%d].variable is null or unknown", i)
		}

		var varModel VariableModel

		diags = cm.Variable.As(ctx, &varModel, basetypes.ObjectAsOptions{})
		if diags.HasError() {
			return nil, fmt.Errorf("condition[%d].variable: %w", i, core.DiagsToError(diags))
		}

		sdkVar := cdnSdk.NewWafCustomRuleVariable()

		switch {
		case !utils.IsUndefined(varModel.Simple):
			sdkVar.SetSimple(cdnSdk.WafCustomRuleSimpleVariable(varModel.Simple.ValueString()))
		case !utils.IsUndefined(varModel.RequestHeader):
			var headerModel RequestHeaderModel

			diags = varModel.RequestHeader.As(ctx, &headerModel, basetypes.ObjectAsOptions{})
			if diags.HasError() {
				return nil, fmt.Errorf("condition[%d].variable.request_header: %w", i, core.DiagsToError(diags))
			}

			sdkHeader := cdnSdk.NewWafCustomRuleRequestHeader()

			switch {
			case !utils.IsUndefined(headerModel.Predefined):
				sdkHeader.SetPredefined(cdnSdk.WafCustomRulePredefinedHeader(headerModel.Predefined.ValueString()))
			case !utils.IsUndefined(headerModel.Custom):
				sdkHeader.SetCustom(headerModel.Custom.ValueString())
			default:
				return nil, fmt.Errorf("condition[%d].variable.request_header must set either predefined or custom", i)
			}

			sdkVar.SetRequestHeader(*sdkHeader)
		default:
			return nil, fmt.Errorf("condition[%d].variable must set either simple or request_header", i)
		}

		cond := cdnSdk.NewWafCustomRuleCondition(
			cdnSdk.WafCustomRuleOperator(cm.Operator.ValueString()),
			cm.Value.ValueString(),
			*sdkVar,
		)
		conditions = append(conditions, *cond)
	}

	return conditions, nil
}

func toSDKTransformations(tfTransformations types.List) ([]cdnSdk.WafCustomRuleTransformation, error) {
	// Keep slice non nil so empty lists marshal as [] in PATCH payloads.
	result := []cdnSdk.WafCustomRuleTransformation{}
	if utils.IsUndefined(tfTransformations) {
		return result, nil
	}

	converted, err := conversion.StringListToEnumSlice[cdnSdk.WafCustomRuleTransformation](tfTransformations)
	if err != nil {
		return nil, err
	}

	if converted != nil {
		result = converted
	}

	return result, nil
}

func mapWafCustomRuleResourceFields(rule *cdnSdk.WafCustomRule, model *WafCustomRuleModel) error {
	if rule == nil {
		return fmt.Errorf("response input is nil")
	}

	if model == nil {
		return fmt.Errorf("model input is nil")
	}

	if rule.ProjectId == "" {
		return fmt.Errorf("project id not present in response")
	}

	if rule.Id == "" {
		return fmt.Errorf("rule id not present in response")
	}

	if rule.Name == "" {
		return fmt.Errorf("name not present in response")
	}

	condList, transList, err := mapConditionsAndTransformations(rule)
	if err != nil {
		return err
	}

	model.ID = utils.BuildInternalTerraformId(rule.ProjectId, rule.Id)
	model.ProjectId = types.StringValue(rule.ProjectId)
	model.RuleId = types.StringValue(rule.Id)
	model.Name = types.StringValue(rule.Name)
	model.Description = types.StringPointerValue(rule.Description)
	model.Conditions = condList
	model.Transformations = transList
	model.CreatedAt = types.StringValue(rule.CreatedAt.Format(time.RFC3339))
	model.UpdatedAt = types.StringValue(rule.UpdatedAt.Format(time.RFC3339))

	return nil
}

func mapConditionsAndTransformations(rule *cdnSdk.WafCustomRule) (conditions, transformations types.List, err error) {
	condValues := make([]attr.Value, 0, len(rule.Conditions))
	for i, c := range rule.Conditions {
		simpleVal := types.StringNull()
		if c.Variable.Simple != nil {
			simpleVal = types.StringValue(string(*c.Variable.Simple))
		}

		headerObj := types.ObjectNull(requestHeaderTypes)
		if c.Variable.RequestHeader != nil {
			predefinedVal := types.StringNull()
			if c.Variable.RequestHeader.Predefined != nil {
				predefinedVal = types.StringValue(string(*c.Variable.RequestHeader.Predefined))
			}

			customVal := types.StringPointerValue(c.Variable.RequestHeader.Custom)

			headerObj, err = buildObjectValue(requestHeaderTypes, map[string]attr.Value{
				"predefined": predefinedVal,
				"custom":     customVal,
			})
			if err != nil {
				return types.ListNull(types.ObjectType{AttrTypes: conditionTypes}), types.ListNull(types.StringType), fmt.Errorf("mapping condition[%d].variable.request_header: %w", i, err)
			}
		}

		varObj, err := buildObjectValue(variableTypes, map[string]attr.Value{
			"simple":         simpleVal,
			"request_header": headerObj,
		})
		if err != nil {
			return types.ListNull(types.ObjectType{AttrTypes: conditionTypes}), types.ListNull(types.StringType), fmt.Errorf("mapping condition[%d].variable: %w", i, err)
		}

		condObj, err := buildObjectValue(conditionTypes, map[string]attr.Value{
			"variable": varObj,
			"operator": types.StringValue(string(c.Operator)),
			"value":    types.StringValue(c.Value),
		})
		if err != nil {
			return types.ListNull(types.ObjectType{AttrTypes: conditionTypes}), types.ListNull(types.StringType), fmt.Errorf("mapping condition[%d]: %w", i, err)
		}

		condValues = append(condValues, condObj)
	}

	condList, diags := types.ListValue(types.ObjectType{AttrTypes: conditionTypes}, condValues)
	if diags.HasError() {
		return types.ListNull(types.ObjectType{AttrTypes: conditionTypes}), types.ListNull(types.StringType), fmt.Errorf("mapping conditions: %w", core.DiagsToError(diags))
	}

	transValues := make([]attr.Value, 0, len(rule.Transformations))
	for _, t := range rule.Transformations {
		transValues = append(transValues, types.StringValue(string(t)))
	}

	transList, diags := types.ListValue(types.StringType, transValues)
	if diags.HasError() {
		return types.ListNull(types.ObjectType{AttrTypes: conditionTypes}), types.ListNull(types.StringType), fmt.Errorf("mapping transformations: %w", core.DiagsToError(diags))
	}

	return condList, transList, nil
}

func buildObjectValue(attrTypes map[string]attr.Type, attrs map[string]attr.Value) (basetypes.ObjectValue, error) {
	obj, diags := types.ObjectValue(attrTypes, attrs)
	if diags.HasError() {
		return types.ObjectNull(attrTypes), core.DiagsToError(diags)
	}

	return obj, nil
}
