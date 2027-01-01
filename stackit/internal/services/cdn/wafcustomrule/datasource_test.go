package cdn

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stackitcloud/stackit-sdk-go/core/oapierror"
	cdnSdk "github.com/stackitcloud/stackit-sdk-go/services/cdn/v1api"
)

func fixtureDataSourceModel(mods ...func(*wafCustomRuleDataSourceModel)) *wafCustomRuleDataSourceModel {
	model := &wafCustomRuleDataSourceModel{
		ID:          types.StringValue(testProjectID + "," + testRuleID),
		ProjectId:   types.StringValue(testProjectID),
		RuleId:      types.StringValue(testRuleID),
		Name:        types.StringValue("BlockAdmin1"),
		Description: types.StringValue("Block admin path"),
		Conditions: types.ListValueMust(types.ObjectType{AttrTypes: conditionTypes}, []attr.Value{
			buildSimpleConditionObj("REQUEST_URI", "BEGINS_WITH", "/admin"),
		}),
		Transformations: types.ListValueMust(types.StringType, []attr.Value{
			types.StringValue("LOWERCASE"),
		}),
		CreatedAt: types.StringValue("2026-01-02T15:04:05Z"),
		UpdatedAt: types.StringValue("2026-01-02T16:04:05Z"),
	}
	for _, mod := range mods {
		mod(model)
	}

	return model
}

func TestMapDataSourceFields(t *testing.T) {
	predefined := cdnSdk.WAFCUSTOMRULEPREDEFINEDHEADER_USER_AGENT
	customHeader := "X-Custom-Token"
	simple := cdnSdk.WAFCUSTOMRULESIMPLEVARIABLE_REMOTE_ADDR

	responseFixture := func(mods ...func(*cdnSdk.GetWafCustomRuleResponse)) *cdnSdk.GetWafCustomRuleResponse {
		resp := &cdnSdk.GetWafCustomRuleResponse{
			CustomRule: *fixtureSDKRule(),
		}
		for _, mod := range mods {
			mod(resp)
		}

		return resp
	}

	tests := map[string]struct {
		Input    *cdnSdk.GetWafCustomRuleResponse
		Expected *wafCustomRuleDataSourceModel
		IsValid  bool
	}{
		"happy_path_simple_variable": {
			Expected: fixtureDataSourceModel(),
			Input:    responseFixture(),
			IsValid:  true,
		},
		"happy_path_all_variable_types_nil_desc_empty_transformations": {
			Expected: fixtureDataSourceModel(func(m *wafCustomRuleDataSourceModel) {
				m.Description = types.StringNull()
				m.Transformations = types.ListValueMust(types.StringType, []attr.Value{})
				m.Conditions = types.ListValueMust(types.ObjectType{AttrTypes: conditionTypes}, []attr.Value{
					buildSimpleConditionObj("REMOTE_ADDR", "MATCH_IP", "192.0.2.10"),
					buildPredefinedHeaderConditionObj("USER_AGENT", "CONTAINS", "BadBot"),
					buildCustomHeaderConditionObj("X-Custom-Token", "REGEX", "^secret-[0-9]+$"),
				})
			}),
			Input: responseFixture(func(r *cdnSdk.GetWafCustomRuleResponse) {
				r.CustomRule.Description = nil
				r.CustomRule.Transformations = []cdnSdk.WafCustomRuleTransformation{}
				r.CustomRule.Conditions = []cdnSdk.WafCustomRuleCondition{
					{
						Variable: cdnSdk.WafCustomRuleVariable{Simple: &simple},
						Operator: cdnSdk.WAFCUSTOMRULEOPERATOR_MATCH_IP,
						Value:    "192.0.2.10",
					},
					{
						Variable: cdnSdk.WafCustomRuleVariable{
							RequestHeader: &cdnSdk.WafCustomRuleRequestHeader{Predefined: &predefined},
						},
						Operator: cdnSdk.WAFCUSTOMRULEOPERATOR_CONTAINS,
						Value:    "BadBot",
					},
					{
						Variable: cdnSdk.WafCustomRuleVariable{
							RequestHeader: &cdnSdk.WafCustomRuleRequestHeader{Custom: &customHeader},
						},
						Operator: cdnSdk.WAFCUSTOMRULEOPERATOR_REGEX,
						Value:    "^secret-[0-9]+$",
					},
				}
			}),
			IsValid: true,
		},
		"sad_path_response_nil": {
			Expected: fixtureDataSourceModel(),
			Input:    nil,
			IsValid:  false,
		},
		"sad_path_rule_id_missing": {
			Expected: fixtureDataSourceModel(),
			Input: responseFixture(func(r *cdnSdk.GetWafCustomRuleResponse) {
				r.CustomRule.Id = ""
			}),
			IsValid: false,
		},
		"sad_path_name_missing": {
			Expected: fixtureDataSourceModel(),
			Input: responseFixture(func(r *cdnSdk.GetWafCustomRuleResponse) {
				r.CustomRule.Name = ""
			}),
			IsValid: false,
		},
	}

	for tn, tc := range tests {
		t.Run(tn, func(t *testing.T) {
			model := &wafCustomRuleDataSourceModel{}
			err := mapWafCustomRuleDataSourceFields(tc.Input, model, testProjectID)

			if err != nil && tc.IsValid {
				t.Fatalf("Error mapping fields: %v", err)
			}

			if err == nil && !tc.IsValid {
				t.Fatalf("Should have failed")
			}

			if tc.IsValid {
				if diff := cmp.Diff(tc.Expected, model); diff != "" {
					t.Fatalf("Mapped model not as expected (-want +got):\n%s", diff)
				}
			}
		})
	}
}

func TestDataSourceRead(t *testing.T) {
	ctx := context.Background()

	var schemaResp datasource.SchemaResponse
	(&wafCustomRuleDataSource{}).Schema(ctx, datasource.SchemaRequest{}, &schemaResp)

	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("unexpected schema diagnostics: %v", schemaResp.Diagnostics)
	}

	buildConfig := func(projectID, ruleID string) tfsdk.Config {
		s := tfsdk.State{Schema: schemaResp.Schema}
		input := &wafCustomRuleDataSourceModel{
			ID:              types.StringNull(),
			ProjectId:       types.StringValue(projectID),
			RuleId:          types.StringValue(ruleID),
			Name:            types.StringNull(),
			Description:     types.StringNull(),
			Conditions:      types.ListNull(types.ObjectType{AttrTypes: conditionTypes}),
			Transformations: types.ListNull(types.StringType),
			CreatedAt:       types.StringNull(),
			UpdatedAt:       types.StringNull(),
		}

		if diags := s.Set(ctx, input); diags.HasError() {
			t.Fatalf("failed encoding config: %v", diags)
		}

		return tfsdk.Config{
			Schema: schemaResp.Schema,
			Raw:    s.Raw,
		}
	}

	t.Run("happy_path", func(t *testing.T) {
		getFn := func(_ cdnSdk.ApiGetWafCustomRuleRequest) (*cdnSdk.GetWafCustomRuleResponse, error) {
			return &cdnSdk.GetWafCustomRuleResponse{CustomRule: *fixtureSDKRule()}, nil
		}
		d := &wafCustomRuleDataSource{client: &cdnSdk.DefaultAPIServiceMock{GetWafCustomRuleExecuteMock: &getFn}}

		resp := datasource.ReadResponse{
			State: tfsdk.State{
				Schema: schemaResp.Schema,
				Raw:    tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil),
			},
		}
		d.Read(ctx, datasource.ReadRequest{Config: buildConfig(testProjectID, testRuleID)}, &resp)

		if resp.Diagnostics.HasError() {
			t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
		}

		var got wafCustomRuleDataSourceModel
		if diags := resp.State.Get(ctx, &got); diags.HasError() {
			t.Fatalf("failed reading state: %v", diags)
		}

		if diff := cmp.Diff(*fixtureDataSourceModel(), got); diff != "" {
			t.Fatalf("state mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("not_found_returns_error", func(t *testing.T) {
		getFn := func(_ cdnSdk.ApiGetWafCustomRuleRequest) (*cdnSdk.GetWafCustomRuleResponse, error) {
			return nil, &oapierror.GenericOpenAPIError{StatusCode: http.StatusNotFound, ErrorMessage: "not found"}
		}
		d := &wafCustomRuleDataSource{client: &cdnSdk.DefaultAPIServiceMock{GetWafCustomRuleExecuteMock: &getFn}}

		resp := datasource.ReadResponse{
			State: tfsdk.State{Schema: schemaResp.Schema},
		}
		d.Read(ctx, datasource.ReadRequest{Config: buildConfig(testProjectID, testRuleID)}, &resp)

		if !resp.Diagnostics.HasError() {
			t.Fatalf("expected error on 404, got none")
		}

		if !strings.Contains(resp.Diagnostics.Errors()[0].Detail(), "not found") {
			t.Fatalf("expected not found detail, got: %s", resp.Diagnostics.Errors()[0].Detail())
		}
	})
}
