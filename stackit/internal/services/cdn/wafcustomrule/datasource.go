package cdn

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	cdnSdk "github.com/stackitcloud/stackit-sdk-go/services/cdn/v1api"

	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/core"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/features"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/utils"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/validate"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ datasource.DataSource              = &wafCustomRuleDataSource{}
	_ datasource.DataSourceWithConfigure = &wafCustomRuleDataSource{}
)

type wafCustomRuleDataSource struct {
	client cdnSdk.DefaultAPI
}

func NewWafCustomRuleDataSource() datasource.DataSource {
	return &wafCustomRuleDataSource{}
}

type wafCustomRuleDataSourceModel struct {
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

func (d *wafCustomRuleDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	providerData, clients, ok := core.ParseProviderData(ctx, req.ProviderData, &resp.Diagnostics)
	if !ok {
		return
	}

	features.CheckBetaResourcesEnabled(ctx, &providerData, &resp.Diagnostics, "stackit_cdn_waf_custom_rule", core.Datasource)
	if resp.Diagnostics.HasError() {
		return
	}

	d.client = clients.CdnV1Client

	tflog.Info(ctx, "CDN client configured")
}

func (d *wafCustomRuleDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_cdn_waf_custom_rule"
}

func (d *wafCustomRuleDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: features.AddBetaDescription("CDN Custom WAF Rule data source schema.", core.Datasource),
		Description:         "CDN Custom WAF Rule data source schema.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: wafCustomRuleSchemaDescriptions["id"],
				Computed:    true,
			},
			"project_id": schema.StringAttribute{
				Description: wafCustomRuleSchemaDescriptions["project_id"],
				Required:    true,
				Validators: []validator.String{
					validate.UUID(),
					validate.NoSeparator(),
				},
			},
			"rule_id": schema.StringAttribute{
				Description: wafCustomRuleSchemaDescriptions["rule_id"],
				Required:    true,
				Validators: []validator.String{
					validate.UUID(),
					validate.NoSeparator(),
				},
			},
			"name": schema.StringAttribute{
				Description: wafCustomRuleSchemaDescriptions["name"],
				Computed:    true,
			},
			"description": schema.StringAttribute{
				Description: wafCustomRuleSchemaDescriptions["description"],
				Computed:    true,
			},
			"conditions": schema.ListNestedAttribute{
				Description: conditionSchemaDescriptions["main"],
				Computed:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"variable": schema.SingleNestedAttribute{
							Description: conditionSchemaDescriptions["variable"],
							Computed:    true,
							Attributes: map[string]schema.Attribute{
								"simple": schema.StringAttribute{
									Description: conditionSchemaDescriptions["simple"] + " " + utils.FormatPossibleValues(validSimpleVariables...),
									Computed:    true,
								},
								"request_header": schema.SingleNestedAttribute{
									Description: conditionSchemaDescriptions["request_header"],
									Computed:    true,
									Attributes: map[string]schema.Attribute{
										"predefined": schema.StringAttribute{
											Description: conditionSchemaDescriptions["predefined"] + " " + utils.FormatPossibleValues(validPredefinedHeaders...),
											Computed:    true,
										},
										"custom": schema.StringAttribute{
											Description: conditionSchemaDescriptions["custom"],
											Computed:    true,
										},
									},
								},
							},
						},
						"operator": schema.StringAttribute{
							Description: conditionSchemaDescriptions["operator"] + " " + utils.FormatPossibleValues(validOperators...),
							Computed:    true,
						},
						"value": schema.StringAttribute{
							Description: conditionSchemaDescriptions["value"],
							Computed:    true,
						},
					},
				},
			},
			"transformations": schema.ListAttribute{
				Description: wafCustomRuleSchemaDescriptions["transformations"] + " " + utils.FormatPossibleValues(validTransformations...),
				Computed:    true,
				ElementType: types.StringType,
			},
			"created_at": schema.StringAttribute{
				Description: wafCustomRuleSchemaDescriptions["created_at"],
				Computed:    true,
			},
			"updated_at": schema.StringAttribute{
				Description: wafCustomRuleSchemaDescriptions["updated_at"],
				Computed:    true,
			},
		},
	}
}

func (d *wafCustomRuleDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) { // nolint:gocritic // function signature required by Terraform
	var model wafCustomRuleDataSourceModel

	diags := req.Config.Get(ctx, &model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx = core.InitProviderContext(ctx)

	projectId := model.ProjectId.ValueString()
	ctx = tflog.SetField(ctx, "project_id", projectId)
	ruleId := model.RuleId.ValueString()
	ctx = tflog.SetField(ctx, "rule_id", ruleId)

	wafCustomRuleResp, err := d.client.GetWafCustomRule(ctx, projectId, ruleId).Execute()
	if err != nil {
		utils.LogError(
			ctx,
			&resp.Diagnostics,
			err,
			"Reading CDN WAF custom rule",
			fmt.Sprintf("Unable to access CDN WAF custom rule %q.", ruleId),
			map[int]string{
				http.StatusNotFound: fmt.Sprintf("CDN WAF custom rule %q was not found in project %q.", ruleId, projectId),
			},
		)
		resp.State.RemoveResource(ctx)

		return
	}

	ctx = core.LogResponse(ctx)

	err = mapWafCustomRuleDataSourceFields(wafCustomRuleResp, &model, projectId)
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

func mapWafCustomRuleDataSourceFields(wafCustomRuleResponse *cdnSdk.GetWafCustomRuleResponse, model *wafCustomRuleDataSourceModel, projectId string) error {
	if wafCustomRuleResponse == nil {
		return fmt.Errorf("response input is nil")
	}

	if model == nil {
		return fmt.Errorf("model input is nil")
	}

	rule := &wafCustomRuleResponse.CustomRule
	if rule.Id == "" {
		return fmt.Errorf("rule id is empty in response")
	}

	if rule.Name == "" {
		return fmt.Errorf("name is empty in response")
	}

	condList, transList, err := mapConditionsAndTransformations(rule)
	if err != nil {
		return err
	}

	model.ID = utils.BuildInternalTerraformId(projectId, rule.Id)
	model.ProjectId = types.StringValue(projectId)
	model.RuleId = types.StringValue(rule.Id)
	model.Name = types.StringValue(rule.Name)
	model.Description = types.StringPointerValue(rule.Description)
	model.Conditions = condList
	model.Transformations = transList
	model.CreatedAt = types.StringValue(rule.CreatedAt.Format(time.RFC3339))
	model.UpdatedAt = types.StringValue(rule.UpdatedAt.Format(time.RFC3339))

	return nil
}
