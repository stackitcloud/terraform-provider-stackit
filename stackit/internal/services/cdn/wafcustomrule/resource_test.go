package cdn

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stackitcloud/stackit-sdk-go/core/oapierror"
	cdnSdk "github.com/stackitcloud/stackit-sdk-go/services/cdn/v1api"
)

const (
	testProjectID = "11111111-2222-3333-4444-555555555555"
	testRuleID    = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
)

func buildSimpleConditionObj(simple, op, val string) types.Object {
	return types.ObjectValueMust(conditionTypes, map[string]attr.Value{
		"variable": types.ObjectValueMust(variableTypes, map[string]attr.Value{
			"simple":         types.StringValue(simple),
			"request_header": types.ObjectNull(requestHeaderTypes),
		}),
		"operator": types.StringValue(op),
		"value":    types.StringValue(val),
	})
}

func buildPredefinedHeaderConditionObj(predefined, op, val string) types.Object {
	return types.ObjectValueMust(conditionTypes, map[string]attr.Value{
		"variable": types.ObjectValueMust(variableTypes, map[string]attr.Value{
			"simple": types.StringNull(),
			"request_header": types.ObjectValueMust(requestHeaderTypes, map[string]attr.Value{
				"predefined": types.StringValue(predefined),
				"custom":     types.StringNull(),
			}),
		}),
		"operator": types.StringValue(op),
		"value":    types.StringValue(val),
	})
}

func buildCustomHeaderConditionObj(custom, op, val string) types.Object {
	return types.ObjectValueMust(conditionTypes, map[string]attr.Value{
		"variable": types.ObjectValueMust(variableTypes, map[string]attr.Value{
			"simple": types.StringNull(),
			"request_header": types.ObjectValueMust(requestHeaderTypes, map[string]attr.Value{
				"predefined": types.StringNull(),
				"custom":     types.StringValue(custom),
			}),
		}),
		"operator": types.StringValue(op),
		"value":    types.StringValue(val),
	})
}

func fixtureResourceModel(mods ...func(*WafCustomRuleModel)) *WafCustomRuleModel {
	m := &WafCustomRuleModel{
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
		mod(m)
	}

	return m
}

func fixtureSDKRule(mods ...func(*cdnSdk.WafCustomRule)) *cdnSdk.WafCustomRule {
	createdAt := time.Date(2026, 1, 2, 15, 4, 5, 0, time.UTC)
	updatedAt := time.Date(2026, 1, 2, 16, 4, 5, 0, time.UTC)
	simpleVar := cdnSdk.WAFCUSTOMRULESIMPLEVARIABLE_REQUEST_URI
	desc := "Block admin path"

	r := &cdnSdk.WafCustomRule{
		Id:          testRuleID,
		ProjectId:   testProjectID,
		Name:        "BlockAdmin1",
		Description: &desc,
		Conditions: []cdnSdk.WafCustomRuleCondition{
			{
				Variable: cdnSdk.WafCustomRuleVariable{
					Simple: &simpleVar,
				},
				Operator: cdnSdk.WAFCUSTOMRULEOPERATOR_BEGINS_WITH,
				Value:    "/admin",
			},
		},
		Transformations: []cdnSdk.WafCustomRuleTransformation{
			cdnSdk.WAFCUSTOMRULETRANSFORMATION_LOWERCASE,
		},
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}
	for _, mod := range mods {
		mod(r)
	}

	return r
}

func TestValidEnumValues(t *testing.T) {
	for name, vals := range map[string][]string{
		"simple_variables":   validSimpleVariables,
		"predefined_headers": validPredefinedHeaders,
		"operators":          validOperators,
		"transformations":    validTransformations,
	} {
		if len(vals) == 0 {
			t.Errorf("%s should not be empty", name)
		}

		if slices.Contains(vals, unknownOpenAPIEnumValue) {
			t.Errorf("%s should not contain %q", name, unknownOpenAPIEnumValue)
		}
	}
}

func TestMapFields(t *testing.T) {
	predefined := cdnSdk.WAFCUSTOMRULEPREDEFINEDHEADER_USER_AGENT
	customHeader := "X-Custom-Token"
	simple := cdnSdk.WAFCUSTOMRULESIMPLEVARIABLE_REMOTE_ADDR

	tests := map[string]struct {
		Input    *cdnSdk.WafCustomRule
		Expected *WafCustomRuleModel
		IsValid  bool
	}{
		"happy_path_simple_variable": {
			Input:    fixtureSDKRule(),
			Expected: fixtureResourceModel(),
			IsValid:  true,
		},
		"happy_path_all_variable_types_nil_desc_empty_transformations": {
			Input: fixtureSDKRule(func(r *cdnSdk.WafCustomRule) {
				r.Description = nil
				r.Transformations = []cdnSdk.WafCustomRuleTransformation{}
				r.Conditions = []cdnSdk.WafCustomRuleCondition{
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
			Expected: fixtureResourceModel(func(m *WafCustomRuleModel) {
				m.Description = types.StringNull()
				m.Transformations = types.ListValueMust(types.StringType, []attr.Value{})
				m.Conditions = types.ListValueMust(types.ObjectType{AttrTypes: conditionTypes}, []attr.Value{
					buildSimpleConditionObj("REMOTE_ADDR", "MATCH_IP", "192.0.2.10"),
					buildPredefinedHeaderConditionObj("USER_AGENT", "CONTAINS", "BadBot"),
					buildCustomHeaderConditionObj("X-Custom-Token", "REGEX", "^secret-[0-9]+$"),
				})
			}),
			IsValid: true,
		},
		"sad_path_nil_response": {
			Input:   nil,
			IsValid: false,
		},
		"sad_path_missing_project_id": {
			Input: fixtureSDKRule(func(r *cdnSdk.WafCustomRule) {
				r.ProjectId = ""
			}),
			IsValid: false,
		},
		"sad_path_missing_rule_id": {
			Input: fixtureSDKRule(func(r *cdnSdk.WafCustomRule) {
				r.Id = ""
			}),
			IsValid: false,
		},
		"sad_path_missing_name": {
			Input: fixtureSDKRule(func(r *cdnSdk.WafCustomRule) {
				r.Name = ""
			}),
			IsValid: false,
		},
	}

	for tn, tc := range tests {
		t.Run(tn, func(t *testing.T) {
			model := &WafCustomRuleModel{}

			err := mapWafCustomRuleResourceFields(tc.Input, model)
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

func TestToCreatePayload(t *testing.T) {
	ctx := context.Background()

	t.Run("full_payload_all_condition_types", func(t *testing.T) {
		model := fixtureResourceModel(func(m *WafCustomRuleModel) {
			m.Conditions = types.ListValueMust(types.ObjectType{AttrTypes: conditionTypes}, []attr.Value{
				buildSimpleConditionObj("REQUEST_URI", "BEGINS_WITH", "/admin"),
				buildPredefinedHeaderConditionObj("USER_AGENT", "CONTAINS", "curl"),
				buildCustomHeaderConditionObj("X-Api-Key", "EQUALS", "blocked"),
			})
			m.Transformations = types.ListValueMust(types.StringType, []attr.Value{
				types.StringValue("URL_DECODE"),
				types.StringValue("LOWERCASE"),
			})
		})

		payload, err := toCreatePayload(ctx, model)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if payload.Name != "BlockAdmin1" {
			t.Fatalf("expected name BlockAdmin1, got %q", payload.Name)
		}

		if payload.Description == nil || *payload.Description != "Block admin path" {
			t.Fatalf("expected description 'Block admin path', got %v", payload.Description)
		}

		if len(payload.Conditions) != 3 {
			t.Fatalf("expected 3 conditions, got %d", len(payload.Conditions))
		}

		if payload.Conditions[0].Variable.Simple == nil || *payload.Conditions[0].Variable.Simple != cdnSdk.WAFCUSTOMRULESIMPLEVARIABLE_REQUEST_URI {
			t.Fatalf("unexpected condition[0] variable: %+v", payload.Conditions[0].Variable)
		}

		if payload.Conditions[1].Variable.RequestHeader == nil || payload.Conditions[1].Variable.RequestHeader.Predefined == nil || *payload.Conditions[1].Variable.RequestHeader.Predefined != cdnSdk.WAFCUSTOMRULEPREDEFINEDHEADER_USER_AGENT {
			t.Fatalf("unexpected condition[1] variable: %+v", payload.Conditions[1].Variable)
		}

		if payload.Conditions[2].Variable.RequestHeader == nil || payload.Conditions[2].Variable.RequestHeader.Custom == nil || *payload.Conditions[2].Variable.RequestHeader.Custom != "X-Api-Key" {
			t.Fatalf("unexpected condition[2] variable: %+v", payload.Conditions[2].Variable)
		}

		wantTrans := []cdnSdk.WafCustomRuleTransformation{
			cdnSdk.WAFCUSTOMRULETRANSFORMATION_URL_DECODE,
			cdnSdk.WAFCUSTOMRULETRANSFORMATION_LOWERCASE,
		}
		if diff := cmp.Diff(wantTrans, payload.Transformations); diff != "" {
			t.Fatalf("transformations mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("null_description_omitted_in_json", func(t *testing.T) {
		model := fixtureResourceModel(func(m *WafCustomRuleModel) {
			m.Description = types.StringNull()
			m.Transformations = types.ListValueMust(types.StringType, []attr.Value{})
		})

		payload, err := toCreatePayload(ctx, model)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		raw, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("marshal failed: %v", err)
		}

		var decoded map[string]any
		if err := json.Unmarshal(raw, &decoded); err != nil {
			t.Fatalf("unmarshal failed: %v", err)
		}

		if _, exists := decoded["description"]; exists {
			t.Fatalf("expected description to be omitted from create JSON, got: %s", string(raw))
		}
	})
}

func TestToPatchPayload(t *testing.T) {
	ctx := context.Background()

	tests := map[string]struct {
		planMod        func(*WafCustomRuleModel)
		stateMod       func(*WafCustomRuleModel)
		wantHasChanges bool
		wantJSON       string
	}{
		"no_changes_never_sends_empty_object": {
			wantHasChanges: false,
		},
		"only_name_changed": {
			planMod: func(m *WafCustomRuleModel) {
				m.Name = types.StringValue("UpdatedName2")
			},
			wantHasChanges: true,
			wantJSON:       `{"name":"UpdatedName2"}`,
		},
		"only_description_updated": {
			planMod: func(m *WafCustomRuleModel) {
				m.Description = types.StringValue("New description")
			},
			wantHasChanges: true,
			wantJSON:       `{"description":"New description"}`,
		},
		"description_cleared_sends_explicit_null": {
			planMod: func(m *WafCustomRuleModel) {
				m.Description = types.StringNull()
			},
			wantHasChanges: true,
			wantJSON:       `{"description":null}`,
		},
		"transformations_cleared_sends_empty_array": {
			planMod: func(m *WafCustomRuleModel) {
				m.Transformations = types.ListValueMust(types.StringType, []attr.Value{})
			},
			wantHasChanges: true,
			wantJSON:       `{"transformations":[]}`,
		},
		"transformations_updated_order": {
			planMod: func(m *WafCustomRuleModel) {
				m.Transformations = types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("HTML_ENTITY_DECODE"),
					types.StringValue("LOWERCASE"),
				})
			},
			wantHasChanges: true,
			wantJSON:       `{"transformations":["HTML_ENTITY_DECODE","LOWERCASE"]}`,
		},
		"conditions_updated": {
			planMod: func(m *WafCustomRuleModel) {
				m.Conditions = types.ListValueMust(types.ObjectType{AttrTypes: conditionTypes}, []attr.Value{
					buildCustomHeaderConditionObj("X-Test", "EQUALS", "abc"),
				})
			},
			wantHasChanges: true,
			wantJSON:       `{"conditions":[{"operator":"EQUALS","value":"abc","variable":{"requestHeader":{"custom":"X-Test"}}}]}`,
		},
		"clear_description_and_transformations_together": {
			planMod: func(m *WafCustomRuleModel) {
				m.Description = types.StringNull()
				m.Transformations = types.ListValueMust(types.StringType, []attr.Value{})
			},
			wantHasChanges: true,
			wantJSON:       `{"description":null,"transformations":[]}`,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			plan := fixtureResourceModel()
			state := fixtureResourceModel()

			if tc.planMod != nil {
				tc.planMod(plan)
			}

			if tc.stateMod != nil {
				tc.stateMod(state)
			}

			payload, hasChanges, err := toPatchPayload(ctx, plan, state)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if hasChanges != tc.wantHasChanges {
				t.Fatalf("hasChanges = %v, want %v", hasChanges, tc.wantHasChanges)
			}

			if !tc.wantHasChanges {
				return
			}

			raw, err := json.Marshal(payload)
			if err != nil {
				t.Fatalf("marshal failed: %v", err)
			}

			if string(raw) != tc.wantJSON {
				t.Fatalf("patch JSON mismatch:\nwant: %s\ngot:  %s", tc.wantJSON, string(raw))
			}
		})
	}
}

func buildConfigFromModel(t *testing.T, r *wafCustomRuleResource, model *WafCustomRuleModel) tfsdk.Config {
	t.Helper()

	ctx := context.Background()

	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)

	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("unexpected schema diagnostics: %v", schemaResp.Diagnostics)
	}

	cfg := tfsdk.Config{
		Schema: schemaResp.Schema,
		Raw:    tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil),
	}

	state := tfsdk.State{Schema: schemaResp.Schema}
	if diags := state.Set(ctx, model); diags.HasError() {
		t.Fatalf("failed to encode model: %v", diags)
	}

	cfg.Raw = state.Raw

	return cfg
}

func TestValidateConfig(t *testing.T) {
	ctx := context.Background()
	r := &wafCustomRuleResource{}

	tests := map[string]struct {
		condition   types.Object
		expectError bool
		errContains string
	}{
		"valid_simple_variable": {
			condition:   buildSimpleConditionObj("REQUEST_URI", "BEGINS_WITH", "/admin"),
			expectError: false,
		},
		"valid_predefined_header": {
			condition:   buildPredefinedHeaderConditionObj("USER_AGENT", "CONTAINS", "bot"),
			expectError: false,
		},
		"valid_custom_header": {
			condition:   buildCustomHeaderConditionObj("X-Custom-Header", "EQUALS", "123"),
			expectError: false,
		},
		"valid_regex": {
			condition:   buildSimpleConditionObj("REQUEST_URI", "REGEX", "^/api/v[0-9]+/users$"),
			expectError: false,
		},
		"invalid_regex": {
			condition:   buildSimpleConditionObj("REQUEST_URI", "REGEX", "[unclosed"),
			expectError: true,
			errContains: "regular expression",
		},
		"valid_match_ip_ipv4": {
			condition:   buildSimpleConditionObj("REMOTE_ADDR", "MATCH_IP", "192.0.2.1"),
			expectError: false,
		},
		"valid_match_ip_ipv6": {
			condition:   buildSimpleConditionObj("REMOTE_ADDR", "MATCH_IP", "2001:db8::1"),
			expectError: false,
		},
		"invalid_match_ip_ipv4_cidr": {
			condition:   buildSimpleConditionObj("REMOTE_ADDR", "MATCH_IP", "192.0.2.0/24"),
			expectError: true,
			errContains: "CIDR",
		},
		"invalid_match_ip_ipv6_cidr": {
			condition:   buildSimpleConditionObj("REMOTE_ADDR", "MATCH_IP", "2001:db8::/32"),
			expectError: true,
			errContains: "CIDR",
		},
		"invalid_match_ip_zone": {
			condition:   buildSimpleConditionObj("REMOTE_ADDR", "MATCH_IP", "fe80::1%eth0"),
			expectError: true,
			errContains: "single valid IPv4 or IPv6",
		},
		"invalid_match_ip_garbage": {
			condition:   buildSimpleConditionObj("REMOTE_ADDR", "MATCH_IP", "not-an-ip"),
			expectError: true,
			errContains: "single valid IPv4 or IPv6",
		},
		"invalid_variable_neither_set": {
			condition: types.ObjectValueMust(conditionTypes, map[string]attr.Value{
				"variable": types.ObjectValueMust(variableTypes, map[string]attr.Value{
					"simple":         types.StringNull(),
					"request_header": types.ObjectNull(requestHeaderTypes),
				}),
				"operator": types.StringValue("EQUALS"),
				"value":    types.StringValue("foo"),
			}),
			expectError: true,
			errContains: "Exactly one of `simple` or `request_header`",
		},
		"invalid_variable_both_set": {
			condition: types.ObjectValueMust(conditionTypes, map[string]attr.Value{
				"variable": types.ObjectValueMust(variableTypes, map[string]attr.Value{
					"simple": types.StringValue("REQUEST_URI"),
					"request_header": types.ObjectValueMust(requestHeaderTypes, map[string]attr.Value{
						"predefined": types.StringValue("USER_AGENT"),
						"custom":     types.StringNull(),
					}),
				}),
				"operator": types.StringValue("EQUALS"),
				"value":    types.StringValue("foo"),
			}),
			expectError: true,
			errContains: "Exactly one of `simple` or `request_header`",
		},
		"invalid_request_header_neither_set": {
			condition: types.ObjectValueMust(conditionTypes, map[string]attr.Value{
				"variable": types.ObjectValueMust(variableTypes, map[string]attr.Value{
					"simple": types.StringNull(),
					"request_header": types.ObjectValueMust(requestHeaderTypes, map[string]attr.Value{
						"predefined": types.StringNull(),
						"custom":     types.StringNull(),
					}),
				}),
				"operator": types.StringValue("EQUALS"),
				"value":    types.StringValue("foo"),
			}),
			expectError: true,
			errContains: "Exactly one of `predefined` or `custom`",
		},
		"invalid_request_header_both_set": {
			condition: types.ObjectValueMust(conditionTypes, map[string]attr.Value{
				"variable": types.ObjectValueMust(variableTypes, map[string]attr.Value{
					"simple": types.StringNull(),
					"request_header": types.ObjectValueMust(requestHeaderTypes, map[string]attr.Value{
						"predefined": types.StringValue("USER_AGENT"),
						"custom":     types.StringValue("X-Custom"),
					}),
				}),
				"operator": types.StringValue("EQUALS"),
				"value":    types.StringValue("foo"),
			}),
			expectError: true,
			errContains: "Exactly one of `predefined` or `custom`",
		},
		"unknown_value_skips_validation": {
			condition: types.ObjectValueMust(conditionTypes, map[string]attr.Value{
				"variable": types.ObjectValueMust(variableTypes, map[string]attr.Value{
					"simple":         types.StringUnknown(),
					"request_header": types.ObjectNull(requestHeaderTypes),
				}),
				"operator": types.StringValue("MATCH_IP"),
				"value":    types.StringUnknown(),
			}),
			expectError: false,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			model := fixtureResourceModel(func(m *WafCustomRuleModel) {
				m.Conditions = types.ListValueMust(types.ObjectType{AttrTypes: conditionTypes}, []attr.Value{tc.condition})
			})

			var resp resource.ValidateConfigResponse
			r.ValidateConfig(ctx, resource.ValidateConfigRequest{
				Config: buildConfigFromModel(t, r, model),
			}, &resp)

			if tc.expectError && !resp.Diagnostics.HasError() {
				t.Fatalf("expected validation error, got none")
			}

			if !tc.expectError && resp.Diagnostics.HasError() {
				t.Fatalf("unexpected validation error: %v", resp.Diagnostics)
			}

			if tc.expectError && tc.errContains != "" {
				found := false
				for _, d := range resp.Diagnostics.Errors() {
					if strings.Contains(d.Detail(), tc.errContains) || strings.Contains(d.Summary(), tc.errContains) {
						found = true
						break
					}
				}

				if !found {
					t.Fatalf("expected diagnostic containing %q, got: %v", tc.errContains, resp.Diagnostics)
				}
			}
		})
	}
}

func TestSchemaStringValidators(t *testing.T) {
	ctx := context.Background()
	r := &wafCustomRuleResource{}

	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)

	checkStringAttr := func(t *testing.T, attrName string, validators []validator.String, val string, wantValid bool) {
		t.Helper()

		var resp validator.StringResponse
		for _, v := range validators {
			v.ValidateString(ctx, validator.StringRequest{
				Path:        path.Root(attrName),
				ConfigValue: types.StringValue(val),
			}, &resp)
		}

		if wantValid && resp.Diagnostics.HasError() {
			t.Errorf("%s=%q: unexpected error: %v", attrName, val, resp.Diagnostics)
		}

		if !wantValid && !resp.Diagnostics.HasError() {
			t.Errorf("%s=%q: expected validation error, got none", attrName, val)
		}
	}

	nameAttr, ok := schemaResp.Schema.Attributes["name"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("expected name to be schema.StringAttribute")
	}

	checkStringAttr(t, "name", nameAttr.Validators, "ValidRule123", true)
	checkStringAttr(t, "name", nameAttr.Validators, strings.Repeat("a", 255), true)
	checkStringAttr(t, "name", nameAttr.Validators, "", false)
	checkStringAttr(t, "name", nameAttr.Validators, "invalid-hyphen", false)
	checkStringAttr(t, "name", nameAttr.Validators, "invalid space", false)
	checkStringAttr(t, "name", nameAttr.Validators, strings.Repeat("a", 256), false)

	descAttr, ok := schemaResp.Schema.Attributes["description"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("expected description to be schema.StringAttribute")
	}

	checkStringAttr(t, "description", descAttr.Validators, "Valid description 123", true)
	checkStringAttr(t, "description", descAttr.Validators, "", true)
	checkStringAttr(t, "description", descAttr.Validators, strings.Repeat("a", 1024), true)
	checkStringAttr(t, "description", descAttr.Validators, "invalid-hyphen", false)
	checkStringAttr(t, "description", descAttr.Validators, "invalid!punct", false)
	checkStringAttr(t, "description", descAttr.Validators, strings.Repeat("a", 1025), false)

	condAttr, ok := schemaResp.Schema.Attributes["conditions"].(schema.ListNestedAttribute)
	if !ok {
		t.Fatalf("expected conditions to be schema.ListNestedAttribute")
	}

	varAttr, ok := condAttr.NestedObject.Attributes["variable"].(schema.SingleNestedAttribute)
	if !ok {
		t.Fatalf("expected variable to be schema.SingleNestedAttribute")
	}

	reqHeaderAttr, ok := varAttr.Attributes["request_header"].(schema.SingleNestedAttribute)
	if !ok {
		t.Fatalf("expected request_header to be schema.SingleNestedAttribute")
	}

	customHeaderAttr, ok := reqHeaderAttr.Attributes["custom"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("expected custom to be schema.StringAttribute")
	}

	checkStringAttr(t, "custom", customHeaderAttr.Validators, "X-Custom-Header", true)
	checkStringAttr(t, "custom", customHeaderAttr.Validators, "X_Token.1!#$%", true)
	checkStringAttr(t, "custom", customHeaderAttr.Validators, strings.Repeat("a", 255), true)
	checkStringAttr(t, "custom", customHeaderAttr.Validators, "", false)
	checkStringAttr(t, "custom", customHeaderAttr.Validators, strings.Repeat("a", 256), false)
	checkStringAttr(t, "custom", customHeaderAttr.Validators, "Invalid Space", false)
	checkStringAttr(t, "custom", customHeaderAttr.Validators, "Invalid:Colon", false)

	valueAttr, ok := condAttr.NestedObject.Attributes["value"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("expected value to be schema.StringAttribute")
	}

	checkStringAttr(t, "value", valueAttr.Validators, "/admin", true)
	checkStringAttr(t, "value", valueAttr.Validators, strings.Repeat("a", 1024), true)
	checkStringAttr(t, "value", valueAttr.Validators, "", false)
	checkStringAttr(t, "value", valueAttr.Validators, strings.Repeat("a", 1025), false)

	transAttr, ok := schemaResp.Schema.Attributes["transformations"].(schema.ListAttribute)
	if !ok {
		t.Fatalf("expected transformations to be schema.ListAttribute")
	}

	var dupResp validator.ListResponse
	for _, v := range transAttr.Validators {
		v.ValidateList(ctx, validator.ListRequest{
			Path: path.Root("transformations"),
			ConfigValue: types.ListValueMust(types.StringType, []attr.Value{
				types.StringValue("LOWERCASE"),
				types.StringValue("LOWERCASE"),
			}),
		}, &dupResp)
	}

	if !dupResp.Diagnostics.HasError() {
		t.Errorf("transformations with duplicate values: expected validation error, got none")
	}
}

func TestResourceCRUD(t *testing.T) {
	ctx := context.Background()

	var schemaResp resource.SchemaResponse
	(&wafCustomRuleResource{}).Schema(ctx, resource.SchemaRequest{}, &schemaResp)

	newState := func(m *WafCustomRuleModel) tfsdk.State {
		s := tfsdk.State{Schema: schemaResp.Schema}
		if diags := s.Set(ctx, m); diags.HasError() {
			t.Fatalf("failed to build state: %v", diags)
		}

		return s
	}

	newPlan := func(m *WafCustomRuleModel) tfsdk.Plan {
		p := tfsdk.Plan{Schema: schemaResp.Schema}
		if diags := p.Set(ctx, m); diags.HasError() {
			t.Fatalf("failed to build plan: %v", diags)
		}

		return p
	}

	t.Run("create_success", func(t *testing.T) {
		createFn := func(_ cdnSdk.ApiCreateWafCustomRuleRequest) (*cdnSdk.CreateWafCustomRuleResponse, error) {
			return &cdnSdk.CreateWafCustomRuleResponse{CustomRule: *fixtureSDKRule()}, nil
		}
		r := &wafCustomRuleResource{client: &cdnSdk.DefaultAPIServiceMock{CreateWafCustomRuleExecuteMock: &createFn}}

		planModel := fixtureResourceModel(func(m *WafCustomRuleModel) {
			m.ID = types.StringUnknown()
			m.RuleId = types.StringUnknown()
			m.CreatedAt = types.StringUnknown()
			m.UpdatedAt = types.StringUnknown()
		})

		resp := resource.CreateResponse{
			State: tfsdk.State{Schema: schemaResp.Schema},
		}
		r.Create(ctx, resource.CreateRequest{Plan: newPlan(planModel)}, &resp)

		if resp.Diagnostics.HasError() {
			t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
		}

		var got WafCustomRuleModel
		if diags := resp.State.Get(ctx, &got); diags.HasError() {
			t.Fatalf("failed reading state: %v", diags)
		}

		if diff := cmp.Diff(*fixtureResourceModel(), got); diff != "" {
			t.Fatalf("state mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("read_404_removes_state", func(t *testing.T) {
		getFn := func(_ cdnSdk.ApiGetWafCustomRuleRequest) (*cdnSdk.GetWafCustomRuleResponse, error) {
			return nil, &oapierror.GenericOpenAPIError{StatusCode: http.StatusNotFound, ErrorMessage: "not found"}
		}
		r := &wafCustomRuleResource{client: &cdnSdk.DefaultAPIServiceMock{GetWafCustomRuleExecuteMock: &getFn}}

		resp := resource.ReadResponse{State: newState(fixtureResourceModel())}
		r.Read(ctx, resource.ReadRequest{State: newState(fixtureResourceModel())}, &resp)

		if resp.Diagnostics.HasError() {
			t.Fatalf("expected no error on 404, got: %v", resp.Diagnostics)
		}

		if !resp.State.Raw.IsNull() {
			t.Fatalf("expected resource to be removed from state on 404")
		}
	})

	t.Run("update_no_changes_skips_api_call", func(t *testing.T) {
		called := false
		patchFn := func(_ cdnSdk.ApiPatchWafCustomRuleRequest) (*cdnSdk.PatchWafCustomRuleResponse, error) {
			called = true
			return &cdnSdk.PatchWafCustomRuleResponse{}, nil
		}
		r := &wafCustomRuleResource{client: &cdnSdk.DefaultAPIServiceMock{PatchWafCustomRuleExecuteMock: &patchFn}}

		resp := resource.UpdateResponse{State: newState(fixtureResourceModel())}
		r.Update(ctx, resource.UpdateRequest{
			Plan:  newPlan(fixtureResourceModel()),
			State: newState(fixtureResourceModel()),
		}, &resp)

		if resp.Diagnostics.HasError() {
			t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
		}

		if called {
			t.Fatalf("expected PatchWafCustomRule not to be called when no fields changed")
		}
	})

	t.Run("update_clears_description_and_transformations", func(t *testing.T) {
		patchFn := func(_ cdnSdk.ApiPatchWafCustomRuleRequest) (*cdnSdk.PatchWafCustomRuleResponse, error) {
			return &cdnSdk.PatchWafCustomRuleResponse{
				CustomRule: *fixtureSDKRule(func(rule *cdnSdk.WafCustomRule) {
					rule.Description = nil
					rule.Transformations = []cdnSdk.WafCustomRuleTransformation{}
				}),
			}, nil
		}
		r := &wafCustomRuleResource{client: &cdnSdk.DefaultAPIServiceMock{PatchWafCustomRuleExecuteMock: &patchFn}}

		planModel := fixtureResourceModel(func(m *WafCustomRuleModel) {
			m.Description = types.StringNull()
			m.Transformations = types.ListValueMust(types.StringType, []attr.Value{})
		})

		resp := resource.UpdateResponse{State: newState(fixtureResourceModel())}
		r.Update(ctx, resource.UpdateRequest{
			Plan:  newPlan(planModel),
			State: newState(fixtureResourceModel()),
		}, &resp)

		if resp.Diagnostics.HasError() {
			t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
		}

		var got WafCustomRuleModel
		if diags := resp.State.Get(ctx, &got); diags.HasError() {
			t.Fatalf("failed reading state: %v", diags)
		}

		if !got.Description.IsNull() {
			t.Fatalf("expected description to be null, got %v", got.Description)
		}

		if len(got.Transformations.Elements()) != 0 {
			t.Fatalf("expected empty transformations, got %v", got.Transformations)
		}
	})

	t.Run("delete_404_ignored", func(t *testing.T) {
		delFn := func(_ cdnSdk.ApiDeleteWafCustomRuleRequest) (map[string]any, error) {
			return nil, &oapierror.GenericOpenAPIError{StatusCode: http.StatusNotFound, ErrorMessage: "not found"}
		}
		r := &wafCustomRuleResource{client: &cdnSdk.DefaultAPIServiceMock{DeleteWafCustomRuleExecuteMock: &delFn}}

		resp := resource.DeleteResponse{State: newState(fixtureResourceModel())}
		r.Delete(ctx, resource.DeleteRequest{State: newState(fixtureResourceModel())}, &resp)

		if resp.Diagnostics.HasError() {
			t.Fatalf("expected 404 to be ignored on Delete, got: %v", resp.Diagnostics)
		}
	})

	t.Run("delete_409_conflict_returns_clear_error", func(t *testing.T) {
		delFn := func(_ cdnSdk.ApiDeleteWafCustomRuleRequest) (map[string]any, error) {
			return nil, &oapierror.GenericOpenAPIError{StatusCode: http.StatusConflict, ErrorMessage: "rule in use"}
		}
		r := &wafCustomRuleResource{client: &cdnSdk.DefaultAPIServiceMock{DeleteWafCustomRuleExecuteMock: &delFn}}

		resp := resource.DeleteResponse{State: newState(fixtureResourceModel())}
		r.Delete(ctx, resource.DeleteRequest{State: newState(fixtureResourceModel())}, &resp)

		if !resp.Diagnostics.HasError() {
			t.Fatalf("expected error on 409 Conflict, got none")
		}

		detail := resp.Diagnostics.Errors()[0].Detail()
		if !strings.Contains(detail, "still attached") || !strings.Contains(detail, "enabled_rule_ids") {
			t.Fatalf("expected clear conflict guidance, got: %s", detail)
		}
	})

	t.Run("import_state_valid_and_invalid", func(t *testing.T) {
		r := &wafCustomRuleResource{}

		resp := resource.ImportStateResponse{
			State: tfsdk.State{
				Schema: schemaResp.Schema,
				Raw:    tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil),
			},
		}
		r.ImportState(ctx, resource.ImportStateRequest{ID: testProjectID + "," + testRuleID}, &resp)

		if resp.Diagnostics.HasError() {
			t.Fatalf("unexpected import error: %v", resp.Diagnostics)
		}

		var projID, ruleID types.String
		resp.State.GetAttribute(ctx, path.Root("project_id"), &projID)
		resp.State.GetAttribute(ctx, path.Root("rule_id"), &ruleID)

		if projID.ValueString() != testProjectID || ruleID.ValueString() != testRuleID {
			t.Fatalf("unexpected imported IDs: project=%q rule=%q", projID.ValueString(), ruleID.ValueString())
		}

		for _, badID := range []string{
			"",
			"only-one",
			"a,b,c",
			",rule",
			"proj,",
			"not-a-uuid," + testRuleID,
			testProjectID + ",not-a-uuid",
		} {
			badResp := resource.ImportStateResponse{
				State: tfsdk.State{Schema: schemaResp.Schema},
			}
			r.ImportState(ctx, resource.ImportStateRequest{ID: badID}, &badResp)

			if !badResp.Diagnostics.HasError() {
				t.Errorf("expected import error for %q, got none", badID)
			}
		}
	})
}
