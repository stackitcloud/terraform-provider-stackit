package cdn

import (
	"context"
	"fmt"

	cdnSdk "github.com/stackitcloud/stackit-sdk-go/services/cdn/v1api"

	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/conversion"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/core"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/features"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/utils"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/validate"
)

// Define Backend Types specifically for Data Source (NO SECRETS)
var dataSourceBackendTypes = map[string]attr.Type{
	"type":                   types.StringType,
	"origin_url":             types.StringType,
	"origin_request_headers": types.MapType{ElemType: types.StringType},
	"geofencing":             geofencingTypes, // Shared from resource.go
	"bucket_url":             types.StringType,
	"region":                 types.StringType,
}

// dataSourcelogSinkTypes specifically leaves out the credentials
var dataSourcelogSinkTypes = map[string]attr.Type{
	"type":     types.StringType,
	"push_url": types.StringType,
}

var dataSourceConfigTypes = map[string]attr.Type{
	"backend":                types.ObjectType{AttrTypes: dataSourceBackendTypes},
	"regions":                types.ListType{ElemType: types.StringType},
	"blocked_countries":      types.ListType{ElemType: types.StringType},
	"blocked_ips":            types.ListType{ElemType: types.StringType},
	"default_cache_duration": types.StringType,
	"monthly_limit_bytes":    types.Int64Type,
	"optimizer": types.ObjectType{
		AttrTypes: optimizerTypes, // Shared from resource.go
	},
	"redirects": types.ObjectType{
		AttrTypes: redirectsTypes, // Shared from resource.go
	},
	"waf": types.ObjectType{
		AttrTypes: wafTypes, // Shared from resource.go
	},
	"tls": types.ObjectType{
		AttrTypes: tlsTypes, // Shared from resource.go
	},
	"cache_config": types.ObjectType{
		AttrTypes: cacheConfigTypes, // Shared from resource.go
	},
	"strip_response_cookies": types.BoolType,
	"forward_host_header":    types.BoolType,
	"log_sink": types.ObjectType{
		AttrTypes: dataSourcelogSinkTypes,
	},
	"default_root_object":       types.StringType,
	"custom_404_error_response": types.StringType,
}

type distributionDataSource struct {
	client cdnSdk.DefaultAPI
}

// Ensure the implementation satisfies the expected interfaces.
var (
	_ datasource.DataSource = &distributionDataSource{}
)

func NewDistributionDataSource() datasource.DataSource {
	return &distributionDataSource{}
}

func (d *distributionDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	providerData, clients, ok := core.ParseProviderData(ctx, req.ProviderData, &resp.Diagnostics)
	if !ok {
		return
	}

	features.CheckBetaResourcesEnabled(ctx, &providerData, &resp.Diagnostics, "stackit_cdn_distribution", "datasource")
	if resp.Diagnostics.HasError() {
		return
	}

	d.client = clients.CdnV1Client

	tflog.Info(ctx, "Service Account client configured")
}

func (r *distributionDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_cdn_distribution"
}

func (r *distributionDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	backendOptions := []string{"http", "bucket"}
	resp.Schema = schema.Schema{
		MarkdownDescription: features.AddBetaDescription("CDN distribution data source schema.", core.Datasource),
		Description:         "CDN distribution data source schema.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: schemaDescriptions["id"],
				Computed:    true,
			},
			"distribution_id": schema.StringAttribute{
				Description: schemaDescriptions["distribution_id"],
				Required:    true,
				Validators: []validator.String{
					validate.UUID(),
				},
			},
			"project_id": schema.StringAttribute{
				Description: schemaDescriptions["project_id"],
				Required:    true,
				Validators: []validator.String{
					validate.UUID(),
				},
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: schemaDescriptions["status"],
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: schemaDescriptions["created_at"],
			},
			"updated_at": schema.StringAttribute{
				Computed:    true,
				Description: schemaDescriptions["updated_at"],
			},
			"errors": schema.ListAttribute{
				ElementType: types.StringType,
				Computed:    true,
				Description: schemaDescriptions["errors"],
			},
			"domains": schema.ListNestedAttribute{
				Computed:    true,
				Description: schemaDescriptions["domains"],
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Computed:    true,
							Description: schemaDescriptions["domain_name"],
						},
						"status": schema.StringAttribute{
							Computed:    true,
							Description: schemaDescriptions["domain_status"],
						},
						"type": schema.StringAttribute{
							Computed:    true,
							Description: schemaDescriptions["domain_type"],
						},
						"errors": schema.ListAttribute{
							Computed:    true,
							Description: schemaDescriptions["domain_errors"],
							ElementType: types.StringType,
						},
					},
				},
			},
			"config": schema.SingleNestedAttribute{
				Computed:    true,
				Description: schemaDescriptions["config"],
				Attributes: map[string]schema.Attribute{
					"backend": schema.SingleNestedAttribute{
						Computed:    true,
						Description: schemaDescriptions["config_backend"],
						Attributes: map[string]schema.Attribute{
							"type": schema.StringAttribute{
								Computed:    true,
								Description: schemaDescriptions["config_backend_type"] + utils.FormatPossibleValues(backendOptions...),
							},
							"origin_url": schema.StringAttribute{
								Computed:    true,
								Description: schemaDescriptions["config_backend_origin_url"],
							},
							"origin_request_headers": schema.MapAttribute{
								Computed:    true,
								Description: schemaDescriptions["config_backend_origin_request_headers"],
								ElementType: types.StringType,
							},
							"geofencing": schema.MapAttribute{
								Description: schemaDescriptions["config_backend_geofencing"],
								Computed:    true,
								ElementType: types.ListType{
									ElemType: types.StringType,
								},
							},
							"bucket_url": schema.StringAttribute{
								Computed:    true,
								Description: schemaDescriptions["config_backend_bucket_url"],
							},
							"region": schema.StringAttribute{
								Computed:    true,
								Description: schemaDescriptions["config_backend_region"],
							},
						},
					},
					"regions": schema.ListAttribute{
						Computed:    true,
						Description: schemaDescriptions["config_regions"],
						ElementType: types.StringType,
					},
					"blocked_countries": schema.ListAttribute{
						Optional:    true,
						Description: schemaDescriptions["config_blocked_countries"],
						ElementType: types.StringType,
					},
					"blocked_ips": schema.ListAttribute{
						Computed:    true,
						Description: schemaDescriptions["config_blocked_ips"],
						ElementType: types.StringType,
					},
					"default_cache_duration": schema.StringAttribute{
						Computed:    true,
						Description: schemaDescriptions["config_default_cache_duration"],
					},
					"monthly_limit_bytes": schema.Int64Attribute{
						Computed:    true,
						Description: schemaDescriptions["config_monthly_limit_bytes"],
					},
					"default_root_object": schema.StringAttribute{
						Computed:    true,
						Description: schemaDescriptions["config_default_root_object"],
					},
					"custom_404_error_response": schema.StringAttribute{
						Computed:    true,
						Description: schemaDescriptions["config_custom_404_error_response"],
					},
					"optimizer": schema.SingleNestedAttribute{
						Description: schemaDescriptions["config_optimizer"],
						Computed:    true,
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Computed: true,
							},
						},
					},
					"cache_config": schema.SingleNestedAttribute{
						Description: schemaDescriptions["config_cache_config"],
						Computed:    true,
						Attributes: map[string]schema.Attribute{
							"cache_key_headers": schema.ListAttribute{
								Description: schemaDescriptions["config_cache_config_cache_key_headers"],
								Computed:    true,
								ElementType: types.StringType,
							},
							"query_string_vary_enabled": schema.BoolAttribute{
								Description: schemaDescriptions["config_cache_config_query_string_vary_enabled"],
								Computed:    true,
							},
							"query_string_vary_parameters": schema.ListAttribute{
								Description: schemaDescriptions["config_cache_config_query_string_vary_parameters"],
								Computed:    true,
								ElementType: types.StringType,
							},
						},
					},
					"strip_response_cookies": schema.BoolAttribute{
						Computed:    true,
						Description: schemaDescriptions["config_strip_response_cookies"],
					},
					"forward_host_header": schema.BoolAttribute{
						Computed:    true,
						Description: schemaDescriptions["config_forward_host_header"],
					},
					"tls": schema.SingleNestedAttribute{
						Description: schemaDescriptions["config_tls_config"],
						Computed:    true,
						Attributes: map[string]schema.Attribute{
							"enable_tls_11": schema.BoolAttribute{
								Computed:    true,
								Description: schemaDescriptions["config_tls_enable_tls_10"],
							},
							"enable_tls_10": schema.BoolAttribute{
								Computed:    true,
								Description: schemaDescriptions["config_tls_enable_tls_11"],
							},
						},
					},
					"log_sink": schema.SingleNestedAttribute{
						Description: schemaDescriptions["data_source_config_log_sink"],
						Computed:    true,
						Attributes: map[string]schema.Attribute{
							"type": schema.StringAttribute{
								Computed:    true,
								Description: schemaDescriptions["config_log_sink_type"],
							},
							"push_url": schema.StringAttribute{
								Computed:    true,
								Description: schemaDescriptions["config_log_sink_push_url"],
							},
						},
					},
					"redirects": schema.SingleNestedAttribute{
						Computed:    true,
						Description: schemaDescriptions["config_redirects"],
						Attributes: map[string]schema.Attribute{
							"rules": schema.ListNestedAttribute{
								Description: schemaDescriptions["config_redirects_rules"],
								Computed:    true,
								NestedObject: schema.NestedAttributeObject{
									Attributes: map[string]schema.Attribute{
										"description": schema.StringAttribute{
											Description: schemaDescriptions["config_redirects_rule_description"],
											Computed:    true,
										},
										"enabled": schema.BoolAttribute{
											Computed:    true,
											Description: schemaDescriptions["config_redirects_rule_enabled"],
										},
										"target_url": schema.StringAttribute{
											Computed:    true,
											Description: schemaDescriptions["config_redirects_rule_target_url"],
										},
										"status_code": schema.Int32Attribute{
											Computed:    true,
											Description: schemaDescriptions["config_redirects_rule_status_code"],
										},
										"rule_match_condition": schema.StringAttribute{
											Computed:    true,
											Description: schemaDescriptions["config_redirects_rule_match_condition"],
										},
										"matchers": schema.ListNestedAttribute{
											Description: schemaDescriptions["config_redirects_rule_matchers"],
											Computed:    true,
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"values": schema.ListAttribute{
														Description: schemaDescriptions["config_redirects_rule_matcher_values"],
														Computed:    true,
														ElementType: types.StringType,
													},
													"value_match_condition": schema.StringAttribute{
														Description: schemaDescriptions["config_redirects_rule_match_condition"],
														Computed:    true,
													},
												},
											},
										},
									},
								},
							},
						},
					},
					"waf": schema.SingleNestedAttribute{
						Description: schemaDescriptions["config_waf"],
						Computed:    true,
						Attributes: map[string]schema.Attribute{
							"mode": schema.StringAttribute{
								Computed:    true,
								Description: schemaDescriptions["waf_mode"],
							},
							"type": schema.StringAttribute{
								Computed:    true,
								Description: schemaDescriptions["waf_type"],
							},
							"paranoia_level": schema.StringAttribute{
								Computed:    true,
								Description: schemaDescriptions["waf_paranoia_level"],
							},
							"allowed_http_versions": schema.SetAttribute{
								Computed:    true,
								ElementType: types.StringType,
								Description: schemaDescriptions["waf_allowed_http_versions"],
							},
							"allowed_request_content_types": schema.SetAttribute{
								Computed:    true,
								ElementType: types.StringType,
								Description: schemaDescriptions["waf_allowed_request_content_types"],
							},
							"allowed_http_methods": schema.SetAttribute{
								Computed:    true,
								ElementType: types.StringType,
								Description: schemaDescriptions["waf_allowed_http_methods"],
							},
							"enabled_rule_ids": schema.SetAttribute{
								Computed:    true,
								ElementType: types.StringType,
								Description: schemaDescriptions["waf_enabled_rule_ids"],
							},
							"disabled_rule_ids": schema.SetAttribute{
								Computed:    true,
								ElementType: types.StringType,
								Description: schemaDescriptions["waf_disabled_rule_ids"],
							},
							"log_only_rule_ids": schema.SetAttribute{
								Computed:    true,
								ElementType: types.StringType,
								Description: schemaDescriptions["waf_log_only_rule_ids"],
							},
							"enabled_rule_group_ids": schema.SetAttribute{
								Computed:    true,
								ElementType: types.StringType,
								Description: schemaDescriptions["waf_enabled_rule_group_ids"],
							},
							"disabled_rule_group_ids": schema.SetAttribute{
								Computed:    true,
								ElementType: types.StringType,
								Description: schemaDescriptions["waf_disabled_rule_group_ids"],
							},
							"log_only_rule_group_ids": schema.SetAttribute{
								Computed:    true,
								ElementType: types.StringType,
								Description: schemaDescriptions["waf_log_only_rule_group_ids"],
							},
							"enabled_rule_collection_ids": schema.SetAttribute{
								Computed:    true,
								ElementType: types.StringType,
								Description: schemaDescriptions["waf_enabled_rule_collection_ids"],
							},
							"disabled_rule_collection_ids": schema.SetAttribute{
								Computed:    true,
								ElementType: types.StringType,
								Description: schemaDescriptions["waf_disabled_rule_collection_ids"],
							},
							"log_only_rule_collection_ids": schema.SetAttribute{
								Computed:    true,
								ElementType: types.StringType,
								Description: schemaDescriptions["waf_log_only_rule_collection_ids"],
							},
						},
					},
				},
			},
		},
	}
}

func (r *distributionDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) { // nolint:gocritic // function signature required by Terraform
	var model Model

	diags := req.Config.Get(ctx, &model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx = core.InitProviderContext(ctx)

	projectId := model.ProjectId.ValueString()
	distributionId := model.DistributionId.ValueString()

	distributionResp, err := r.client.GetDistribution(ctx, projectId, distributionId).Execute()
	if err != nil {
		utils.LogError(
			ctx,
			&resp.Diagnostics,
			err,
			"Reading CDN distribution",
			fmt.Sprintf("Unable to access CDN distribution %q.", distributionId),
			map[int]string{},
		)
		resp.State.RemoveResource(ctx)

		return
	}

	ctx = core.LogResponse(ctx)

	// Use specific Data Source mapping function
	err = mapDataSourceFields(ctx, &distributionResp.Distribution, &model)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error reading CDN distribution", fmt.Sprintf("Error processing API response: %v", err))
		return
	}

	diags = resp.State.Set(ctx, &model)
	resp.Diagnostics.Append(diags...)
}

// mapDataSourceFields is a specialized version of mapFields for the Data Source.
// It uses dataSourceConfigTypes (excludes bucket access and secrets) and skips state restoration logic.
func mapDataSourceFields(ctx context.Context, distribution *cdnSdk.Distribution, model *Model) error {
	if distribution == nil {
		return fmt.Errorf("response input is nil")
	}

	if model == nil {
		return fmt.Errorf("model input is nil")
	}

	// Basic fields mapping (same as resource)
	if distribution.ProjectId == "" || distribution.Id == "" || distribution.Status == "" {
		return fmt.Errorf("missing required fields in response")
	}

	model.ID = utils.BuildInternalTerraformId(distribution.ProjectId, distribution.Id)
	model.DistributionId = types.StringValue(distribution.Id)
	model.ProjectId = types.StringValue(distribution.ProjectId)
	model.Status = types.StringValue(string(distribution.GetStatus()))
	model.CreatedAt = types.StringValue(distribution.CreatedAt.String())
	model.UpdatedAt = types.StringValue(distribution.UpdatedAt.String())

	// Distribution Errors
	distributionErrors := []attr.Value{}
	if distribution.Errors != nil {
		for _, e := range distribution.Errors {
			distributionErrors = append(distributionErrors, types.StringValue(e.En))
		}
	}

	modelErrors, diags := types.ListValue(types.StringType, distributionErrors)
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	model.Errors = modelErrors

	// Regions
	regions := []attr.Value{}
	for _, r := range distribution.Config.Regions {
		regions = append(regions, types.StringValue(string(r)))
	}

	modelRegions, diags := types.ListValue(types.StringType, regions)
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	// Blocked Countries
	var blockedCountries []attr.Value
	if distribution.Config.BlockedCountries != nil {
		for _, c := range distribution.Config.BlockedCountries {
			blockedCountries = append(blockedCountries, types.StringValue(string(c)))
		}
	}

	modelBlockedCountries, diags := types.ListValue(types.StringType, blockedCountries)
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	// redirects
	redirectsVal := types.ObjectNull(redirectsTypes)
	if distribution.Config.Redirects != nil && distribution.Config.Redirects.Rules != nil {
		var tfRules []attr.Value
		for _, r := range distribution.Config.Redirects.Rules {
			var tfMatchers []attr.Value
			if r.Matchers != nil {
				for _, m := range r.Matchers {
					var tfValues []attr.Value
					if m.Values != nil {
						for _, v := range m.Values {
							tfValues = append(tfValues, types.StringValue(v))
						}
					}

					tfValuesList, diags := types.ListValue(types.StringType, tfValues)
					if diags.HasError() {
						return core.DiagsToError(diags)
					}

					tfValMatchCond := types.StringNull()
					if m.ValueMatchCondition != nil {
						tfValMatchCond = types.StringValue(string(*m.ValueMatchCondition))
					}

					tfMatcherObj, diags := types.ObjectValue(matcherTypes, map[string]attr.Value{
						"values":                tfValuesList,
						"value_match_condition": tfValMatchCond,
					})
					if diags.HasError() {
						return core.DiagsToError(diags)
					}

					tfMatchers = append(tfMatchers, tfMatcherObj)
				}
			}

			tfMatchersList, diags := types.ListValue(types.ObjectType{AttrTypes: matcherTypes}, tfMatchers)
			if diags.HasError() {
				return core.DiagsToError(diags)
			}

			tfDesc := types.StringNull()
			if r.Description != nil {
				tfDesc = types.StringValue(*r.Description)
			}

			tfEnabled := types.BoolNull()
			if r.Enabled != nil {
				tfEnabled = types.BoolValue(*r.Enabled)
			}

			tfTargetUrl := types.StringNull()
			if r.TargetUrl != "" {
				tfTargetUrl = types.StringValue(r.TargetUrl)
			}

			tfStatusCode := types.Int32Null()
			if r.StatusCode != 0 {
				tfStatusCode = types.Int32Value(int32(r.StatusCode)) // nolint:gosec // HTTP status codes are safely within int32 bounds
			}

			tfRuleMatchCond := types.StringNull()
			if r.RuleMatchCondition != nil {
				tfRuleMatchCond = types.StringValue(string(*r.RuleMatchCondition))
			}

			tfRuleObj, diags := types.ObjectValue(redirectRuleTypes, map[string]attr.Value{
				"description":          tfDesc,
				"enabled":              tfEnabled,
				"target_url":           tfTargetUrl,
				"status_code":          tfStatusCode,
				"rule_match_condition": tfRuleMatchCond,
				"matchers":             tfMatchersList,
			})
			if diags.HasError() {
				return core.DiagsToError(diags)
			}

			tfRules = append(tfRules, tfRuleObj)
		}

		tfRulesList, diags := types.ListValue(types.ObjectType{AttrTypes: redirectRuleTypes}, tfRules)
		if diags.HasError() {
			return core.DiagsToError(diags)
		}

		var objDiags diag.Diagnostics

		redirectsVal, objDiags = types.ObjectValue(redirectsTypes, map[string]attr.Value{
			"rules": tfRulesList,
		})
		if objDiags.HasError() {
			return core.DiagsToError(objDiags)
		}
	}

	// Prepare Backend Values
	var backendValues map[string]attr.Value

	originRequestHeaders := types.MapNull(types.StringType)
	geofencingVal := types.MapNull(geofencingTypes.ElemType)

	// If HTTP Backend is present
	if distribution.Config.Backend.HttpBackend != nil {
		// Headers
		if origHeaders := distribution.Config.Backend.HttpBackend.OriginRequestHeaders; len(origHeaders) > 0 {
			headers := map[string]attr.Value{}
			for k, v := range origHeaders {
				headers[k] = types.StringValue(v)
			}

			mappedHeaders, diags := types.MapValue(types.StringType, headers)
			if diags.HasError() {
				return core.DiagsToError(diags)
			}

			originRequestHeaders = mappedHeaders
		}

		// Geofencing
		if geofencingAPI := distribution.Config.Backend.HttpBackend.Geofencing; len(geofencingAPI) > 0 {
			geofencingMapElems := make(map[string]attr.Value)
			for url, countries := range geofencingAPI {
				listVal, diags := types.ListValueFrom(ctx, types.StringType, countries)
				if diags.HasError() {
					return core.DiagsToError(diags)
				}

				geofencingMapElems[url] = listVal
			}

			mappedGeofencing, diags := types.MapValue(geofencingTypes.ElemType, geofencingMapElems)
			if diags.HasError() {
				return core.DiagsToError(diags)
			}

			geofencingVal = mappedGeofencing
		}

		backendValues = map[string]attr.Value{
			"type":                   types.StringValue("http"),
			"origin_url":             types.StringValue(distribution.Config.Backend.HttpBackend.OriginUrl),
			"origin_request_headers": originRequestHeaders,
			"geofencing":             geofencingVal,
			"bucket_url":             types.StringNull(),
			"region":                 types.StringNull(),
		}
	} else if distribution.Config.Backend.BucketBackend != nil {
		// For Data Source, we strictly return what API gives us. No secret restoration.
		backendValues = map[string]attr.Value{
			"type":                   types.StringValue("bucket"),
			"bucket_url":             types.StringValue(distribution.Config.Backend.BucketBackend.BucketUrl),
			"region":                 types.StringValue(distribution.Config.Backend.BucketBackend.Region),
			"origin_url":             types.StringNull(),
			"origin_request_headers": types.MapNull(types.StringType),
			"geofencing":             types.MapNull(geofencingTypes.ElemType),
		}
	}

	// Use dataSourceBackendTypes (NO SECRETS)
	backend, diags := types.ObjectValue(dataSourceBackendTypes, backendValues)
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	// Map Waf
	var pl *string
	if distribution.Config.Waf.ParanoiaLevel != nil {
		pl = new(string(*distribution.Config.Waf.ParanoiaLevel))
	}

	wafObjAttrs := map[string]attr.Value{
		"mode":                          types.StringValue(string(distribution.Config.Waf.Mode)),
		"type":                          types.StringValue(string(distribution.Config.Waf.Type)),
		"paranoia_level":                types.StringPointerValue(pl),
		"allowed_http_versions":         conversion.StringListToSet(ctx, distribution.Config.Waf.AllowedHttpVersions, &diags),
		"allowed_request_content_types": conversion.StringListToSet(ctx, distribution.Config.Waf.AllowedRequestContentTypes, &diags),
		"allowed_http_methods":          conversion.StringListToSet(ctx, distribution.Config.Waf.AllowedHttpMethods, &diags),
		"enabled_rule_ids":              conversion.StringListToSet(ctx, distribution.Config.Waf.EnabledRuleIds, &diags),
		"disabled_rule_ids":             conversion.StringListToSet(ctx, distribution.Config.Waf.DisabledRuleIds, &diags),
		"log_only_rule_ids":             conversion.StringListToSet(ctx, distribution.Config.Waf.LogOnlyRuleIds, &diags),
		"enabled_rule_group_ids":        conversion.StringListToSet(ctx, distribution.Config.Waf.EnabledRuleGroupIds, &diags),
		"disabled_rule_group_ids":       conversion.StringListToSet(ctx, distribution.Config.Waf.DisabledRuleGroupIds, &diags),
		"log_only_rule_group_ids":       conversion.StringListToSet(ctx, distribution.Config.Waf.LogOnlyRuleGroupIds, &diags),
		"enabled_rule_collection_ids":   conversion.StringListToSet(ctx, distribution.Config.Waf.EnabledRuleCollectionIds, &diags),
		"disabled_rule_collection_ids":  conversion.StringListToSet(ctx, distribution.Config.Waf.DisabledRuleCollectionIds, &diags),
		"log_only_rule_collection_ids":  conversion.StringListToSet(ctx, distribution.Config.Waf.LogOnlyRuleCollectionIds, &diags),
	}

	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	var wafVal attr.Value

	var diagWaf diag.Diagnostics

	wafVal, diagWaf = types.ObjectValue(wafTypes, wafObjAttrs)
	if diagWaf.HasError() {
		return core.DiagsToError(diagWaf)
	}

	// Optimizer
	optimizerVal := types.ObjectNull(optimizerTypes)
	if o := distribution.Config.Optimizer; o != nil {
		if enabled, ok := o.GetEnabledOk(); ok {
			var diags diag.Diagnostics

			optimizerVal, diags = types.ObjectValue(optimizerTypes, map[string]attr.Value{
				"enabled": types.BoolPointerValue(enabled),
			})
			if diags.HasError() {
				return core.DiagsToError(diags)
			}
		}
	}

	tlsObjAttrs := map[string]attr.Value{
		"enable_tls_10": types.BoolValue(distribution.Config.Tls.EnableTls10),
		"enable_tls_11": types.BoolValue(distribution.Config.Tls.EnableTls11),
	}

	tlsVal, diagTls := types.ObjectValue(tlsTypes, tlsObjAttrs)
	if diagTls.HasError() {
		return core.DiagsToError(diagTls)
	}

	var cacheKeyHeaders []attr.Value
	for _, h := range distribution.Config.CacheConfig.CacheKeyHeaders {
		cacheKeyHeaders = append(cacheKeyHeaders, types.StringValue(h))
	}

	cacheKeyHeadersList, diags := types.ListValue(types.StringType, cacheKeyHeaders)
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	var queryStringVaryParams []attr.Value
	for _, p := range distribution.Config.CacheConfig.QueryStringVaryParameters {
		queryStringVaryParams = append(queryStringVaryParams, types.StringValue(p))
	}

	queryStringVaryParamsList, diags := types.ListValue(types.StringType, queryStringVaryParams)
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	cacheConfigVal, diagCache := types.ObjectValue(cacheConfigTypes, map[string]attr.Value{
		"cache_key_headers":            cacheKeyHeadersList,
		"query_string_vary_enabled":    types.BoolValue(distribution.Config.CacheConfig.QueryStringVaryEnabled),
		"query_string_vary_parameters": queryStringVaryParamsList,
	})
	if diagCache.HasError() {
		return core.DiagsToError(diagCache)
	}

	// blockedIps
	var blockedIps []attr.Value
	if distribution.Config.BlockedIps != nil {
		for _, ip := range distribution.Config.BlockedIps {
			blockedIps = append(blockedIps, types.StringValue(ip))
		}
	}

	modelBlockedIps, diags := types.ListValue(types.StringType, blockedIps)
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	var defaultCacheDuration types.String
	if distribution.Config.DefaultCacheDuration.IsSet() {
		defaultCacheDuration = types.StringPointerValue(distribution.Config.DefaultCacheDuration.Get())
	} else {
		defaultCacheDuration = types.StringNull()
	}

	var monthlyLimitBytes types.Int64
	if distribution.Config.MonthlyLimitBytes.IsSet() {
		monthlyLimitBytes = types.Int64PointerValue(distribution.Config.MonthlyLimitBytes.Get())
	} else {
		monthlyLimitBytes = types.Int64Null()
	}

	var defaultRootObject types.String
	if distribution.Config.DefaultRootObject.IsSet() {
		defaultRootObject = types.StringPointerValue(distribution.Config.DefaultRootObject.Get())
	} else {
		defaultRootObject = types.StringNull()
	}

	var custom404ErrorResponse types.String
	if distribution.Config.Custom404ErrorResponse.IsSet() {
		custom404ErrorResponse = types.StringPointerValue(distribution.Config.Custom404ErrorResponse.Get())
	} else {
		custom404ErrorResponse = types.StringNull()
	}

	// LogSink: the data source only exposes the non-sensitive attributes
	// (type, push_url). Credentials are intentionally excluded.
	logSinkVal, err := mapLogSinkDataSource(distribution.Config.LogSink)
	if err != nil {
		return err
	}

	// Use dataSourceConfigTypes
	cfg, diags := types.ObjectValue(dataSourceConfigTypes, map[string]attr.Value{
		"backend":                   backend,
		"regions":                   modelRegions,
		"blocked_countries":         modelBlockedCountries,
		"blocked_ips":               modelBlockedIps,
		"default_cache_duration":    defaultCacheDuration,
		"monthly_limit_bytes":       monthlyLimitBytes,
		"optimizer":                 optimizerVal,
		"redirects":                 redirectsVal,
		"waf":                       wafVal,
		"tls":                       tlsVal,
		"cache_config":              cacheConfigVal,
		"log_sink":                  logSinkVal,
		"strip_response_cookies":    types.BoolValue(distribution.Config.StripResponseCookies),
		"forward_host_header":       types.BoolValue(distribution.Config.ForwardHostHeader),
		"default_root_object":       defaultRootObject,
		"custom_404_error_response": custom404ErrorResponse,
	})
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	model.Config = cfg

	// Domains
	domains := []attr.Value{}
	if distribution.Domains != nil {
		for _, d := range distribution.Domains {
			domainErrors := []attr.Value{}
			if d.Errors != nil {
				for _, e := range d.Errors {
					domainErrors = append(domainErrors, types.StringValue(e.En))
				}
			}

			modelDomainErrors, diags := types.ListValue(types.StringType, domainErrors)
			if diags.HasError() {
				return core.DiagsToError(diags)
			}

			modelDomain, diags := types.ObjectValue(domainTypes, map[string]attr.Value{
				"name":   types.StringValue(d.Name),
				"status": types.StringValue(string(d.Status)),
				"type":   types.StringValue(string(d.Type)),
				"errors": modelDomainErrors,
			})
			if diags.HasError() {
				return core.DiagsToError(diags)
			}

			domains = append(domains, modelDomain)
		}
	}

	modelDomains, diags := types.ListValue(types.ObjectType{AttrTypes: domainTypes}, domains)
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	model.Domains = modelDomains

	return nil
}

// mapLogSinkDataSource maps the API log_sink response into a data-source
// object exposing only the non-sensitive attributes (type, push_url).
//
// Returns a null object when the API response has no log_sink configured.
func mapLogSinkDataSource(apiLogSink *cdnSdk.ConfigLogSink) (types.Object, error) {
	if apiLogSink == nil {
		return types.ObjectNull(dataSourcelogSinkTypes), nil
	}

	var typeVal, pushUrlVal types.String
	switch {
	case apiLogSink.LokiLogSink != nil:
		typeVal = types.StringValue(string(apiLogSink.LokiLogSink.Type))
		pushUrlVal = types.StringValue(apiLogSink.LokiLogSink.PushUrl)
	case apiLogSink.OtlpLogSink != nil:
		typeVal = types.StringValue(string(apiLogSink.OtlpLogSink.Type))
		pushUrlVal = types.StringValue(apiLogSink.OtlpLogSink.PushUrl)
	default:
		return types.ObjectNull(dataSourcelogSinkTypes), nil
	}

	logSinkObj, diags := types.ObjectValue(dataSourcelogSinkTypes, map[string]attr.Value{
		"type":     typeVal,
		"push_url": pushUrlVal,
	})
	if diags.HasError() {
		return types.ObjectNull(dataSourcelogSinkTypes), core.DiagsToError(diags)
	}

	return logSinkObj, nil
}
