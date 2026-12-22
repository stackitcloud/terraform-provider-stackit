package cdn

import (
	"context"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	cdnSdk "github.com/stackitcloud/stackit-sdk-go/services/cdn/v1api"
)

func createTestConfig(vals map[string]attr.Value) types.Object {
	if _, ok := vals["blocked_ips"]; !ok {
		vals["blocked_ips"] = types.ListValueMust(types.StringType, []attr.Value{})
	}

	if _, ok := vals["default_cache_duration"]; !ok {
		vals["default_cache_duration"] = types.StringNull()
	}

	if _, ok := vals["monthly_limit_bytes"]; !ok {
		vals["monthly_limit_bytes"] = types.Int64Null()
	}

	if _, ok := vals["cache_config"]; !ok {
		vals["cache_config"] = types.ObjectNull(cacheConfigTypes)
	}

	if _, ok := vals["log_sink"]; !ok {
		vals["log_sink"] = types.ObjectNull(logSinkTypes)
	}

	if _, ok := vals["default_root_object"]; !ok {
		vals["default_root_object"] = types.StringNull()
	}

	if _, ok := vals["custom_404_error_response"]; !ok {
		vals["custom_404_error_response"] = types.StringNull()
	}

	return types.ObjectValueMust(configTypes, vals)
}

// configFixture builds a config Object with fully-null defaults for every
// attribute. Callers opt in to specific values via mod funcs. Follows the
// fixture pattern used elsewhere in the repo (see fixtureModel in
// stackit/internal/services/telemetryrouter/accesstoken/resource_test.go).
func configFixture(mods ...func(vals map[string]attr.Value)) types.Object {
	vals := map[string]attr.Value{
		"backend":                   types.ObjectNull(backendTypes),
		"regions":                   types.ListNull(types.StringType),
		"blocked_countries":         types.ListValueMust(types.StringType, []attr.Value{}),
		"blocked_ips":               types.ListValueMust(types.StringType, []attr.Value{}),
		"default_cache_duration":    types.StringNull(),
		"monthly_limit_bytes":       types.Int64Null(),
		"optimizer":                 types.ObjectNull(optimizerTypes),
		"redirects":                 types.ObjectNull(redirectsTypes),
		"waf":                       types.ObjectNull(wafTypes),
		"tls":                       types.ObjectNull(tlsTypes),
		"cache_config":              types.ObjectNull(cacheConfigTypes),
		"log_sink":                  types.ObjectNull(logSinkTypes),
		"strip_response_cookies":    types.BoolUnknown(),
		"forward_host_header":       types.BoolUnknown(),
		"default_root_object":       types.StringNull(),
		"custom_404_error_response": types.StringNull(),
	}
	for _, mod := range mods {
		mod(vals)
	}

	return types.ObjectValueMust(configTypes, vals)
}

func TestToCreatePayload(t *testing.T) {
	headers := map[string]attr.Value{
		"testHeader0": types.StringValue("testHeaderValue0"),
		"testHeader1": types.StringValue("testHeaderValue1"),
	}
	originRequestHeaders := types.MapValueMust(types.StringType, headers)
	geofencingCountries := types.ListValueMust(types.StringType, []attr.Value{
		types.StringValue("DE"),
		types.StringValue("FR"),
	})
	geofencing := types.MapValueMust(geofencingTypes.ElemType, map[string]attr.Value{
		"https://de.mycoolapp.com": geofencingCountries,
	})

	backend := types.ObjectValueMust(backendTypes, map[string]attr.Value{
		"type":                   types.StringValue("http"),
		"origin_url":             types.StringValue("https://www.mycoolapp.com"),
		"origin_request_headers": originRequestHeaders,
		"geofencing":             geofencing,
		"bucket_url":             types.StringNull(),
		"region":                 types.StringNull(),
		"credentials":            types.ObjectNull(backendCredentialsTypes),
	})
	regions := []attr.Value{types.StringValue("EU"), types.StringValue("US")}
	regionsFixture := types.ListValueMust(types.StringType, regions)
	blockedCountries := []attr.Value{types.StringValue("XX"), types.StringValue("YY"), types.StringValue("ZZ")}
	blockedCountriesFixture := types.ListValueMust(types.StringType, blockedCountries)
	optimizer := types.ObjectValueMust(optimizerTypes, map[string]attr.Value{
		"enabled": types.BoolValue(true),
	})
	emptyWafSet := types.SetValueMust(types.StringType, []attr.Value{})
	expectedDefaultWafConfig := cdnSdk.WafConfig{
		Mode:                       cdnSdk.WafMode("DISABLED"),
		Type:                       cdnSdk.WafType("FREE"),
		AllowedHttpVersions:        []string{},
		AllowedRequestContentTypes: []string{},
		AllowedHttpMethods:         []string{},
		EnabledRuleIds:             []string{},
		DisabledRuleIds:            []string{},
		LogOnlyRuleIds:             []string{},
		EnabledRuleGroupIds:        []string{},
		DisabledRuleGroupIds:       []string{},
		LogOnlyRuleGroupIds:        []string{},
		EnabledRuleCollectionIds:   []string{},
		DisabledRuleCollectionIds:  []string{},
		LogOnlyRuleCollectionIds:   []string{},
	}
	defaultWaf := types.ObjectValueMust(wafTypes, map[string]attr.Value{
		"mode":                          types.StringValue("DISABLED"),
		"type":                          types.StringValue("FREE"),
		"paranoia_level":                types.StringNull(),
		"allowed_http_versions":         emptyWafSet,
		"allowed_request_content_types": emptyWafSet,
		"allowed_http_methods":          emptyWafSet,
		"enabled_rule_ids":              emptyWafSet,
		"disabled_rule_ids":             emptyWafSet,
		"log_only_rule_ids":             emptyWafSet,
		"enabled_rule_group_ids":        emptyWafSet,
		"disabled_rule_group_ids":       emptyWafSet,
		"log_only_rule_group_ids":       emptyWafSet,
		"enabled_rule_collection_ids":   emptyWafSet,
		"disabled_rule_collection_ids":  emptyWafSet,
		"log_only_rule_collection_ids":  emptyWafSet,
	})

	redirectsObjType, ok := configTypes["redirects"].(basetypes.ObjectType)
	if !ok {
		t.Fatalf("configTypes[\"redirects\"] is not of type basetypes.ObjectType")
	}

	redirectsAttrTypes := redirectsObjType.AttrTypes

	// LogSink config and fixture
	testLogSinkPushUrl := "http://foo.bar"
	testLogSinkCredentialsUsername := "testuser"
	testLogSinkCredentialsPassword := "testpw"
	testLogSinkOtlpCredentialsToken := "ey12345"

	testLogSinkLokiType := cdnSdk.LOKILOGSINKCREATETYPE_LOKI
	testLogSinkOtlpType := cdnSdk.OTLPLOGSINKCREATETYPE_OTLP

	testLogSinkOtlpCredentialsBearerType := cdnSdk.OTLPLOGSINKBEARERCREDENTIALSTYPE_BEARER
	testLogSinkOtlpCredentialsBasicType := cdnSdk.OTLPLOGSINKBASICCREDENTIALSTYPE_BASIC

	// Otlp config with bearer credentials
	testLogSinkOtlpBearerConfig := types.ObjectValueMust(logSinkTypes, map[string]attr.Value{
		"push_url": types.StringValue(testLogSinkPushUrl),
		"type":     types.StringValue(string(testLogSinkOtlpType)), // otlp
		"credentials": types.ObjectValueMust(logSinkCredentialsTypes, map[string]attr.Value{
			"type":                types.StringValue(string(testLogSinkOtlpCredentialsBearerType)), // bearer
			"token":               types.StringValue(testLogSinkOtlpCredentialsToken),
			"token_wo":            types.StringNull(),
			"token_wo_version":    types.Int64Null(),
			"username":            types.StringNull(),
			"password":            types.StringNull(),
			"password_wo":         types.StringNull(),
			"password_wo_version": types.Int64Null(),
		}),
	})
	expectedLogSinkOtlpBearerConfig := cdnSdk.CreateDistributionPayloadLogSink{
		OtlpLogSinkCreate: &cdnSdk.OtlpLogSinkCreate{
			Credentials: cdnSdk.OtlpLogSinkCreateCredentials{
				OtlpLogSinkBearerCredentials: &cdnSdk.OtlpLogSinkBearerCredentials{
					Type:  testLogSinkOtlpCredentialsBearerType,
					Token: testLogSinkOtlpCredentialsToken,
				},
			},
			PushUrl: testLogSinkPushUrl,
			Type:    testLogSinkOtlpType,
		},
	}

	// Otlp with basic credentials
	testLogSinkOtlpBasicConfig := types.ObjectValueMust(logSinkTypes, map[string]attr.Value{
		"push_url": types.StringValue(testLogSinkPushUrl),
		"type":     types.StringValue(string(testLogSinkOtlpType)), // otlp
		"credentials": types.ObjectValueMust(logSinkCredentialsTypes, map[string]attr.Value{
			"type":                types.StringValue(string(testLogSinkOtlpCredentialsBasicType)), // basic
			"username":            types.StringValue(testLogSinkCredentialsUsername),
			"password":            types.StringValue(testLogSinkCredentialsPassword),
			"password_wo":         types.StringNull(),
			"password_wo_version": types.Int64Null(),
			"token":               types.StringNull(),
			"token_wo":            types.StringNull(),
			"token_wo_version":    types.Int64Null(),
		}),
	})
	expectedLogSinkOtlpBasicConfig := cdnSdk.CreateDistributionPayloadLogSink{
		OtlpLogSinkCreate: &cdnSdk.OtlpLogSinkCreate{
			Credentials: cdnSdk.OtlpLogSinkCreateCredentials{
				OtlpLogSinkBasicCredentials: &cdnSdk.OtlpLogSinkBasicCredentials{
					Password: testLogSinkCredentialsPassword,
					Type:     testLogSinkOtlpCredentialsBasicType,
					Username: testLogSinkCredentialsUsername,
				},
			},
			PushUrl: testLogSinkPushUrl,
			Type:    testLogSinkOtlpType,
		},
	}

	// Loki config with basic credentials (Loki only supports basic auth; no type discriminator)
	testLogSinkLokiConfig := types.ObjectValueMust(logSinkTypes, map[string]attr.Value{
		"push_url": types.StringValue(testLogSinkPushUrl),
		"type":     types.StringValue(string(testLogSinkLokiType)), // loki
		"credentials": types.ObjectValueMust(logSinkCredentialsTypes, map[string]attr.Value{
			"username":            types.StringValue(testLogSinkCredentialsUsername),
			"password":            types.StringValue(testLogSinkCredentialsPassword),
			"password_wo":         types.StringNull(),
			"password_wo_version": types.Int64Null(),
			"type":                types.StringNull(),
			"token":               types.StringNull(),
			"token_wo":            types.StringNull(),
			"token_wo_version":    types.Int64Null(),
		}),
	})
	expectedLogSinkLokiConfig := cdnSdk.CreateDistributionPayloadLogSink{
		LokiLogSinkCreate: &cdnSdk.LokiLogSinkCreate{
			Credentials: cdnSdk.LokiLogSinkCredentials{
				Password: testLogSinkCredentialsPassword,
				Username: testLogSinkCredentialsUsername,
			},
			PushUrl: testLogSinkPushUrl,
			Type:    testLogSinkLokiType,
		},
	}

	config := createTestConfig(map[string]attr.Value{
		"backend":                backend,
		"regions":                regionsFixture,
		"blocked_countries":      blockedCountriesFixture,
		"optimizer":              types.ObjectNull(optimizerTypes),
		"redirects":              types.ObjectNull(redirectsTypes),
		"waf":                    defaultWaf,
		"tls":                    types.ObjectNull(tlsTypes),
		"strip_response_cookies": types.BoolUnknown(),
		"forward_host_header":    types.BoolUnknown(),
	})

	matcherValues := types.ListValueMust(types.StringType, []attr.Value{
		types.StringValue("/shop/*"),
	})
	matcherVal := types.ObjectValueMust(matcherTypes, map[string]attr.Value{
		"values":                matcherValues,
		"value_match_condition": types.StringValue("ALL"),
	})
	matchersList := types.ListValueMust(types.ObjectType{AttrTypes: matcherTypes}, []attr.Value{matcherVal})

	ruleVal := types.ObjectValueMust(redirectRuleTypes, map[string]attr.Value{
		"description":          types.StringValue("Test redirect"),
		"enabled":              types.BoolValue(true),
		"target_url":           types.StringValue("https://example.com/redirect"),
		"status_code":          types.Int32Value(301),
		"rule_match_condition": types.StringValue("ALL"),
		"matchers":             matchersList,
	})
	rulesList := types.ListValueMust(types.ObjectType{AttrTypes: redirectRuleTypes}, []attr.Value{ruleVal})

	redirectsConfigVal := types.ObjectValueMust(redirectsTypes, map[string]attr.Value{
		"rules": rulesList,
	})
	populatedWafSet := types.SetValueMust(types.StringType, []attr.Value{
		types.StringValue("rule1"),
		types.StringValue("rule2"),
	})
	populatedWaf := types.ObjectValueMust(wafTypes, map[string]attr.Value{
		"mode":                          types.StringValue("ENABLED"),
		"type":                          types.StringValue("PREMIUM"),
		"paranoia_level":                types.StringValue("L2"),
		"allowed_http_versions":         populatedWafSet,
		"allowed_request_content_types": populatedWafSet,
		"allowed_http_methods":          populatedWafSet,
		"enabled_rule_ids":              populatedWafSet,
		"disabled_rule_ids":             populatedWafSet,
		"log_only_rule_ids":             populatedWafSet,
		"enabled_rule_group_ids":        populatedWafSet,
		"disabled_rule_group_ids":       populatedWafSet,
		"log_only_rule_group_ids":       populatedWafSet,
		"enabled_rule_collection_ids":   populatedWafSet,
		"disabled_rule_collection_ids":  populatedWafSet,
		"log_only_rule_collection_ids":  populatedWafSet,
	})

	expectedParanoiaLevel := cdnSdk.WafParanoiaLevel("L2")
	expectedWafConfig := cdnSdk.WafConfig{
		Mode:                       cdnSdk.WafMode("ENABLED"),
		Type:                       cdnSdk.WafType("PREMIUM"),
		ParanoiaLevel:              &expectedParanoiaLevel,
		AllowedHttpVersions:        []string{"rule1", "rule2"},
		AllowedRequestContentTypes: []string{"rule1", "rule2"},
		AllowedHttpMethods:         []string{"rule1", "rule2"},
		EnabledRuleIds:             []string{"rule1", "rule2"},
		DisabledRuleIds:            []string{"rule1", "rule2"},
		LogOnlyRuleIds:             []string{"rule1", "rule2"},
		EnabledRuleGroupIds:        []string{"rule1", "rule2"},
		DisabledRuleGroupIds:       []string{"rule1", "rule2"},
		LogOnlyRuleGroupIds:        []string{"rule1", "rule2"},
		EnabledRuleCollectionIds:   []string{"rule1", "rule2"},
		DisabledRuleCollectionIds:  []string{"rule1", "rule2"},
		LogOnlyRuleCollectionIds:   []string{"rule1", "rule2"},
	}

	modelFixture := func(mods ...func(*Model)) *Model {
		model := &Model{
			DistributionId: types.StringValue("test-distribution-id"),
			ProjectId:      types.StringValue("test-project-id"),
			Config:         config,
		}
		for _, mod := range mods {
			mod(model)
		}

		return model
	}

	tests := map[string]struct {
		Input    *Model
		Expected *cdnSdk.CreateDistributionPayload
		IsValid  bool
	}{
		"happy_path": {
			Input: modelFixture(),
			Expected: &cdnSdk.CreateDistributionPayload{
				Regions:          []cdnSdk.Region{"EU", "US"},
				BlockedCountries: []string{"XX", "YY", "ZZ"},
				Backend: cdnSdk.CreateDistributionPayloadBackend{
					HttpBackendCreate: &cdnSdk.HttpBackendCreate{
						Geofencing:           &map[string][]string{"https://de.mycoolapp.com": {"DE", "FR"}},
						OriginRequestHeaders: &map[string]string{"testHeader0": "testHeaderValue0", "testHeader1": "testHeaderValue1"},
						OriginUrl:            "https://www.mycoolapp.com",
						Type:                 "http",
					},
				},
				Waf: &expectedDefaultWafConfig,
			},
			IsValid: true,
		},
		"happy_path_with_optimizer": {
			Input: modelFixture(func(m *Model) {
				m.Config = createTestConfig(map[string]attr.Value{
					"backend":                backend,
					"regions":                regionsFixture,
					"optimizer":              optimizer,
					"blocked_countries":      blockedCountriesFixture,
					"redirects":              types.ObjectNull(redirectsTypes),
					"waf":                    defaultWaf,
					"tls":                    types.ObjectNull(tlsTypes),
					"strip_response_cookies": types.BoolUnknown(),
					"forward_host_header":    types.BoolUnknown(),
				})
			}),
			Expected: &cdnSdk.CreateDistributionPayload{
				Regions:          []cdnSdk.Region{"EU", "US"},
				Optimizer:        cdnSdk.NewOptimizer(true),
				BlockedCountries: []string{"XX", "YY", "ZZ"},
				Waf:              &expectedDefaultWafConfig,
				Backend: cdnSdk.CreateDistributionPayloadBackend{
					HttpBackendCreate: &cdnSdk.HttpBackendCreate{
						Geofencing:           &map[string][]string{"https://de.mycoolapp.com": {"DE", "FR"}},
						OriginRequestHeaders: &map[string]string{"testHeader0": "testHeaderValue0", "testHeader1": "testHeaderValue1"},
						OriginUrl:            "https://www.mycoolapp.com",
						Type:                 "http",
					},
				},
			},
			IsValid: true,
		},
		"happy_path_with_redirects": {
			Input: modelFixture(func(m *Model) {
				m.Config = createTestConfig(map[string]attr.Value{
					"backend":                backend,
					"regions":                regionsFixture,
					"optimizer":              types.ObjectNull(optimizerTypes),
					"blocked_countries":      blockedCountriesFixture,
					"redirects":              redirectsConfigVal,
					"waf":                    defaultWaf,
					"tls":                    types.ObjectNull(tlsTypes),
					"strip_response_cookies": types.BoolUnknown(),
					"forward_host_header":    types.BoolUnknown(),
				})
			}),
			Expected: &cdnSdk.CreateDistributionPayload{
				Regions:          []cdnSdk.Region{"EU", "US"},
				BlockedCountries: []string{"XX", "YY", "ZZ"},
				Waf:              &expectedDefaultWafConfig,
				Backend: cdnSdk.CreateDistributionPayloadBackend{
					HttpBackendCreate: &cdnSdk.HttpBackendCreate{
						Geofencing:           &map[string][]string{"https://de.mycoolapp.com": {"DE", "FR"}},
						OriginRequestHeaders: &map[string]string{"testHeader0": "testHeaderValue0", "testHeader1": "testHeaderValue1"},
						OriginUrl:            "https://www.mycoolapp.com",
						Type:                 "http",
					},
				},
				Redirects: &cdnSdk.RedirectConfig{
					Rules: []cdnSdk.RedirectRule{
						{
							Description:        cdnSdk.PtrString("Test redirect"),
							Enabled:            cdnSdk.PtrBool(true),
							TargetUrl:          "https://example.com/redirect",
							StatusCode:         301,
							RuleMatchCondition: cdnSdk.MATCHCONDITION_ALL.Ptr(),
							Matchers: []cdnSdk.Matcher{
								{
									Values:              []string{"/shop/*"},
									ValueMatchCondition: cdnSdk.MATCHCONDITION_ALL.Ptr(),
								},
							},
						},
					},
				},
			},
			IsValid: true,
		},
		"happy_path_bucket": {
			Input: modelFixture(func(m *Model) {
				creds := types.ObjectValueMust(backendCredentialsTypes, map[string]attr.Value{
					"access_key_id":     types.StringValue("my-access"),
					"secret_access_key": types.StringValue("my-secret"),
				})
				bucketBackend := types.ObjectValueMust(backendTypes, map[string]attr.Value{
					"type":                   types.StringValue("bucket"),
					"bucket_url":             types.StringValue("https://s3.example.com"),
					"region":                 types.StringValue("eu01"),
					"credentials":            creds,
					"origin_url":             types.StringNull(),
					"origin_request_headers": types.MapNull(types.StringType),
					"geofencing":             types.MapNull(geofencingTypes.ElemType),
				})
				m.Config = createTestConfig(map[string]attr.Value{
					"backend":                bucketBackend,
					"regions":                regionsFixture, // reusing the existing one
					"blocked_countries":      blockedCountriesFixture,
					"optimizer":              types.ObjectNull(optimizerTypes),
					"redirects":              types.ObjectNull(redirectsTypes),
					"waf":                    defaultWaf,
					"tls":                    types.ObjectNull(tlsTypes),
					"strip_response_cookies": types.BoolUnknown(),
					"forward_host_header":    types.BoolUnknown(),
				})
			}),
			Expected: &cdnSdk.CreateDistributionPayload{
				Waf: &expectedDefaultWafConfig,
				Backend: cdnSdk.CreateDistributionPayloadBackend{
					BucketBackendCreate: &cdnSdk.BucketBackendCreate{
						Type:      "bucket",
						BucketUrl: "https://s3.example.com",
						Region:    "eu01",
						Credentials: cdnSdk.BucketCredentials{
							AccessKeyId:     "my-access",
							SecretAccessKey: "my-secret",
						},
					},
				},
				Regions:          []cdnSdk.Region{"EU", "US"},
				BlockedCountries: []string{"XX", "YY", "ZZ"},
			},
			IsValid: true,
		},
		"happy_path_with_waf": {
			Input: modelFixture(func(m *Model) {
				m.Config = createTestConfig(map[string]attr.Value{
					"backend":                backend,
					"regions":                regionsFixture,
					"optimizer":              types.ObjectNull(optimizerTypes),
					"blocked_countries":      blockedCountriesFixture,
					"redirects":              types.ObjectNull(redirectsAttrTypes),
					"waf":                    populatedWaf,
					"tls":                    types.ObjectNull(tlsTypes),
					"strip_response_cookies": types.BoolUnknown(),
					"forward_host_header":    types.BoolUnknown(),
				})
			}),
			Expected: &cdnSdk.CreateDistributionPayload{
				Regions:          []cdnSdk.Region{"EU", "US"},
				BlockedCountries: []string{"XX", "YY", "ZZ"},
				Waf:              &expectedWafConfig,
				Backend: cdnSdk.CreateDistributionPayloadBackend{
					HttpBackendCreate: &cdnSdk.HttpBackendCreate{
						Geofencing:           &map[string][]string{"https://de.mycoolapp.com": {"DE", "FR"}},
						OriginRequestHeaders: &map[string]string{"testHeader0": "testHeaderValue0", "testHeader1": "testHeaderValue1"},
						OriginUrl:            "https://www.mycoolapp.com",
						Type:                 "http",
					},
				},
			},
			IsValid: true,
		},
		"happy_path_with_log_sink_otlp_bearer": {
			Input: modelFixture(func(m *Model) {
				m.Config = createTestConfig(map[string]attr.Value{
					"backend":                backend,
					"regions":                regionsFixture,
					"optimizer":              types.ObjectNull(optimizerTypes),
					"blocked_countries":      blockedCountriesFixture,
					"redirects":              types.ObjectNull(redirectsAttrTypes),
					"waf":                    types.ObjectNull(wafTypes),
					"tls":                    types.ObjectNull(tlsTypes),
					"strip_response_cookies": types.BoolUnknown(),
					"forward_host_header":    types.BoolUnknown(),
					"log_sink":               testLogSinkOtlpBearerConfig, // otlp bearer
				})
			}),
			Expected: &cdnSdk.CreateDistributionPayload{
				Regions:          []cdnSdk.Region{"EU", "US"},
				BlockedCountries: []string{"XX", "YY", "ZZ"},
				Waf:              nil,
				LogSink:          &expectedLogSinkOtlpBearerConfig, // otlp bearer
				Backend: cdnSdk.CreateDistributionPayloadBackend{
					HttpBackendCreate: &cdnSdk.HttpBackendCreate{
						Geofencing:           &map[string][]string{"https://de.mycoolapp.com": {"DE", "FR"}},
						OriginRequestHeaders: &map[string]string{"testHeader0": "testHeaderValue0", "testHeader1": "testHeaderValue1"},
						OriginUrl:            "https://www.mycoolapp.com",
						Type:                 "http",
					},
				},
			},
			IsValid: true,
		},
		"happy_path_with_log_sink_otlp_basic": {
			Input: modelFixture(func(m *Model) {
				m.Config = createTestConfig(map[string]attr.Value{
					"backend":                backend,
					"regions":                regionsFixture,
					"optimizer":              types.ObjectNull(optimizerTypes),
					"blocked_countries":      blockedCountriesFixture,
					"redirects":              types.ObjectNull(redirectsAttrTypes),
					"waf":                    types.ObjectNull(wafTypes),
					"tls":                    types.ObjectNull(tlsTypes),
					"strip_response_cookies": types.BoolUnknown(),
					"forward_host_header":    types.BoolUnknown(),
					"log_sink":               testLogSinkOtlpBasicConfig, // otlp basic
				})
			}),
			Expected: &cdnSdk.CreateDistributionPayload{
				Regions:          []cdnSdk.Region{"EU", "US"},
				BlockedCountries: []string{"XX", "YY", "ZZ"},
				Waf:              nil,
				LogSink:          &expectedLogSinkOtlpBasicConfig, // otlp basic
				Backend: cdnSdk.CreateDistributionPayloadBackend{
					HttpBackendCreate: &cdnSdk.HttpBackendCreate{
						Geofencing:           &map[string][]string{"https://de.mycoolapp.com": {"DE", "FR"}},
						OriginRequestHeaders: &map[string]string{"testHeader0": "testHeaderValue0", "testHeader1": "testHeaderValue1"},
						OriginUrl:            "https://www.mycoolapp.com",
						Type:                 "http",
					},
				},
			},
			IsValid: true,
		},
		"happy_path_with_log_sink_loki": {
			Input: modelFixture(func(m *Model) {
				m.Config = createTestConfig(map[string]attr.Value{
					"backend":                backend,
					"regions":                regionsFixture,
					"optimizer":              types.ObjectNull(optimizerTypes),
					"blocked_countries":      blockedCountriesFixture,
					"redirects":              types.ObjectNull(redirectsAttrTypes),
					"waf":                    types.ObjectNull(wafTypes),
					"tls":                    types.ObjectNull(tlsTypes),
					"strip_response_cookies": types.BoolUnknown(),
					"forward_host_header":    types.BoolUnknown(),
					"log_sink":               testLogSinkLokiConfig, // loki basic
				})
			}),
			Expected: &cdnSdk.CreateDistributionPayload{
				Regions:          []cdnSdk.Region{"EU", "US"},
				BlockedCountries: []string{"XX", "YY", "ZZ"},
				Waf:              nil,
				LogSink:          &expectedLogSinkLokiConfig, // loki basic
				Backend: cdnSdk.CreateDistributionPayloadBackend{
					HttpBackendCreate: &cdnSdk.HttpBackendCreate{
						Geofencing:           &map[string][]string{"https://de.mycoolapp.com": {"DE", "FR"}},
						OriginRequestHeaders: &map[string]string{"testHeader0": "testHeaderValue0", "testHeader1": "testHeaderValue1"},
						OriginUrl:            "https://www.mycoolapp.com",
						Type:                 "http",
					},
				},
			},
			IsValid: true,
		},
		"happy_path_with_strip_response_and_cookies_forward": {
			Input: modelFixture(func(m *Model) {
				m.Config = createTestConfig(map[string]attr.Value{
					"backend":                backend,
					"regions":                regionsFixture,
					"optimizer":              types.ObjectNull(optimizerTypes),
					"blocked_countries":      blockedCountriesFixture,
					"redirects":              types.ObjectNull(redirectsAttrTypes),
					"waf":                    types.ObjectNull(wafTypes),
					"tls":                    types.ObjectNull(tlsTypes),
					"strip_response_cookies": types.BoolValue(true),
					"forward_host_header":    types.BoolValue(true),
				})
			}),
			Expected: &cdnSdk.CreateDistributionPayload{
				Regions:              []cdnSdk.Region{"EU", "US"},
				BlockedCountries:     []string{"XX", "YY", "ZZ"},
				Waf:                  nil,
				StripResponseCookies: new(true),
				ForwardHostHeader:    new(true),
				Backend: cdnSdk.CreateDistributionPayloadBackend{
					HttpBackendCreate: &cdnSdk.HttpBackendCreate{
						Geofencing:           &map[string][]string{"https://de.mycoolapp.com": {"DE", "FR"}},
						OriginRequestHeaders: &map[string]string{"testHeader0": "testHeaderValue0", "testHeader1": "testHeaderValue1"},
						OriginUrl:            "https://www.mycoolapp.com",
						Type:                 "http",
					},
				},
			},
			IsValid: true,
		},
		"happy_path_with_tls": {
			Input: modelFixture(func(m *Model) {
				m.Config = createTestConfig(map[string]attr.Value{
					"backend":           backend,
					"regions":           regionsFixture,
					"optimizer":         types.ObjectNull(optimizerTypes),
					"blocked_countries": blockedCountriesFixture,
					"redirects":         types.ObjectNull(redirectsAttrTypes),
					"waf":               types.ObjectNull(wafTypes),
					"tls": types.ObjectValueMust(tlsTypes, map[string]attr.Value{
						"enable_tls_10": types.BoolValue(true),
						"enable_tls_11": types.BoolValue(true),
					}),
					"strip_response_cookies": types.BoolUnknown(),
					"forward_host_header":    types.BoolUnknown(),
				})
			}),
			Expected: &cdnSdk.CreateDistributionPayload{
				Regions:          []cdnSdk.Region{"EU", "US"},
				BlockedCountries: []string{"XX", "YY", "ZZ"},
				Waf:              nil,
				Tls: &cdnSdk.TlsConfig{
					EnableTls10: true,
					EnableTls11: true,
				},
				Backend: cdnSdk.CreateDistributionPayloadBackend{
					HttpBackendCreate: &cdnSdk.HttpBackendCreate{
						Geofencing:           &map[string][]string{"https://de.mycoolapp.com": {"DE", "FR"}},
						OriginRequestHeaders: &map[string]string{"testHeader0": "testHeaderValue0", "testHeader1": "testHeaderValue1"},
						OriginUrl:            "https://www.mycoolapp.com",
						Type:                 "http",
					},
				},
			},
			IsValid: true,
		},
		"happy_path_with_blocked_ips": {
			Input: modelFixture(func(m *Model) {
				m.Config = configFixture(func(v map[string]attr.Value) {
					v["backend"] = backend
					v["regions"] = regionsFixture
					v["blocked_countries"] = blockedCountriesFixture
					v["waf"] = defaultWaf
					v["blocked_ips"] = types.ListValueMust(types.StringType, []attr.Value{
						types.StringValue("1.2.3.4"),
						types.StringValue("5.6.7.8"),
					})
				})
			}),
			Expected: &cdnSdk.CreateDistributionPayload{
				Regions:          []cdnSdk.Region{"EU", "US"},
				BlockedCountries: []string{"XX", "YY", "ZZ"},
				BlockedIps:       []string{"1.2.3.4", "5.6.7.8"},
				Waf:              &expectedDefaultWafConfig,
				Backend: cdnSdk.CreateDistributionPayloadBackend{
					HttpBackendCreate: &cdnSdk.HttpBackendCreate{
						Geofencing:           &map[string][]string{"https://de.mycoolapp.com": {"DE", "FR"}},
						OriginRequestHeaders: &map[string]string{"testHeader0": "testHeaderValue0", "testHeader1": "testHeaderValue1"},
						OriginUrl:            "https://www.mycoolapp.com",
						Type:                 "http",
					},
				},
			},
			IsValid: true,
		},
		"happy_path_with_default_cache_duration": {
			Input: modelFixture(func(m *Model) {
				m.Config = configFixture(func(v map[string]attr.Value) {
					v["backend"] = backend
					v["regions"] = regionsFixture
					v["blocked_countries"] = blockedCountriesFixture
					v["waf"] = defaultWaf
					v["default_cache_duration"] = types.StringValue("P1DT2H30M")
				})
			}),
			Expected: &cdnSdk.CreateDistributionPayload{
				Regions:              []cdnSdk.Region{"EU", "US"},
				BlockedCountries:     []string{"XX", "YY", "ZZ"},
				DefaultCacheDuration: cdnSdk.PtrString("P1DT2H30M"),
				Waf:                  &expectedDefaultWafConfig,
				Backend: cdnSdk.CreateDistributionPayloadBackend{
					HttpBackendCreate: &cdnSdk.HttpBackendCreate{
						Geofencing:           &map[string][]string{"https://de.mycoolapp.com": {"DE", "FR"}},
						OriginRequestHeaders: &map[string]string{"testHeader0": "testHeaderValue0", "testHeader1": "testHeaderValue1"},
						OriginUrl:            "https://www.mycoolapp.com",
						Type:                 "http",
					},
				},
			},
			IsValid: true,
		},
		"happy_path_with_monthly_limit_bytes": {
			Input: modelFixture(func(m *Model) {
				m.Config = configFixture(func(v map[string]attr.Value) {
					v["backend"] = backend
					v["regions"] = regionsFixture
					v["blocked_countries"] = blockedCountriesFixture
					v["waf"] = defaultWaf
					v["monthly_limit_bytes"] = types.Int64Value(1073741824)
				})
			}),
			Expected: &cdnSdk.CreateDistributionPayload{
				Regions:           []cdnSdk.Region{"EU", "US"},
				BlockedCountries:  []string{"XX", "YY", "ZZ"},
				MonthlyLimitBytes: cdnSdk.PtrInt64(1073741824),
				Waf:               &expectedDefaultWafConfig,
				Backend: cdnSdk.CreateDistributionPayloadBackend{
					HttpBackendCreate: &cdnSdk.HttpBackendCreate{
						Geofencing:           &map[string][]string{"https://de.mycoolapp.com": {"DE", "FR"}},
						OriginRequestHeaders: &map[string]string{"testHeader0": "testHeaderValue0", "testHeader1": "testHeaderValue1"},
						OriginUrl:            "https://www.mycoolapp.com",
						Type:                 "http",
					},
				},
			},
			IsValid: true,
		},
		"happy_path_with_cache_config": {
			Input: modelFixture(func(m *Model) {
				m.Config = configFixture(func(v map[string]attr.Value) {
					v["backend"] = backend
					v["regions"] = regionsFixture
					v["blocked_countries"] = blockedCountriesFixture
					v["waf"] = defaultWaf
					v["cache_config"] = types.ObjectValueMust(cacheConfigTypes, map[string]attr.Value{
						"cache_key_headers": types.ListValueMust(types.StringType, []attr.Value{
							types.StringValue("Authorization"),
							types.StringValue("Accept-Language"),
						}),
						"query_string_vary_enabled": types.BoolValue(true),
						"query_string_vary_parameters": types.ListValueMust(types.StringType, []attr.Value{
							types.StringValue("utm_source"),
							types.StringValue("page"),
						}),
					})
				})
			}),
			Expected: &cdnSdk.CreateDistributionPayload{
				Regions:          []cdnSdk.Region{"EU", "US"},
				BlockedCountries: []string{"XX", "YY", "ZZ"},
				Waf:              &expectedDefaultWafConfig,
				CacheConfig: &cdnSdk.CacheConfigCreate{
					CacheKeyHeaders:           []string{"Authorization", "Accept-Language"},
					QueryStringVaryEnabled:    cdnSdk.PtrBool(true),
					QueryStringVaryParameters: []string{"utm_source", "page"},
				},
				Backend: cdnSdk.CreateDistributionPayloadBackend{
					HttpBackendCreate: &cdnSdk.HttpBackendCreate{
						Geofencing:           &map[string][]string{"https://de.mycoolapp.com": {"DE", "FR"}},
						OriginRequestHeaders: &map[string]string{"testHeader0": "testHeaderValue0", "testHeader1": "testHeaderValue1"},
						OriginUrl:            "https://www.mycoolapp.com",
						Type:                 "http",
					},
				},
			},
			IsValid: true,
		},
		"happy_path_with_cache_config_vary_disabled_with_parameters": {
			Input: modelFixture(func(m *Model) {
				m.Config = configFixture(func(v map[string]attr.Value) {
					v["backend"] = backend
					v["regions"] = regionsFixture
					v["blocked_countries"] = blockedCountriesFixture
					v["waf"] = defaultWaf
					v["cache_config"] = types.ObjectValueMust(cacheConfigTypes, map[string]attr.Value{
						"cache_key_headers":         types.ListNull(types.StringType),
						"query_string_vary_enabled": types.BoolValue(false),
						"query_string_vary_parameters": types.ListValueMust(types.StringType, []attr.Value{
							types.StringValue("utm_source"),
						}),
					})
				})
			}),
			Expected: &cdnSdk.CreateDistributionPayload{
				Regions:          []cdnSdk.Region{"EU", "US"},
				BlockedCountries: []string{"XX", "YY", "ZZ"},
				Waf:              &expectedDefaultWafConfig,
				CacheConfig: &cdnSdk.CacheConfigCreate{
					QueryStringVaryEnabled:    cdnSdk.PtrBool(false),
					QueryStringVaryParameters: []string{"utm_source"},
				},
				Backend: cdnSdk.CreateDistributionPayloadBackend{
					HttpBackendCreate: &cdnSdk.HttpBackendCreate{
						Geofencing:           &map[string][]string{"https://de.mycoolapp.com": {"DE", "FR"}},
						OriginRequestHeaders: &map[string]string{"testHeader0": "testHeaderValue0", "testHeader1": "testHeaderValue1"},
						OriginUrl:            "https://www.mycoolapp.com",
						Type:                 "http",
					},
				},
			},
			IsValid: true,
		},
		"happy_path_with_default_root_object": {
			Input: modelFixture(func(m *Model) {
				m.Config = configFixture(func(v map[string]attr.Value) {
					v["backend"] = backend
					v["regions"] = regionsFixture
					v["blocked_countries"] = blockedCountriesFixture
					v["waf"] = defaultWaf
					v["default_root_object"] = types.StringValue("index.html")
				})
			}),
			Expected: &cdnSdk.CreateDistributionPayload{
				Regions:           []cdnSdk.Region{"EU", "US"},
				BlockedCountries:  []string{"XX", "YY", "ZZ"},
				Waf:               &expectedDefaultWafConfig,
				DefaultRootObject: cdnSdk.PtrString("index.html"),
				Backend: cdnSdk.CreateDistributionPayloadBackend{
					HttpBackendCreate: &cdnSdk.HttpBackendCreate{
						Geofencing:           &map[string][]string{"https://de.mycoolapp.com": {"DE", "FR"}},
						OriginRequestHeaders: &map[string]string{"testHeader0": "testHeaderValue0", "testHeader1": "testHeaderValue1"},
						OriginUrl:            "https://www.mycoolapp.com",
						Type:                 "http",
					},
				},
			},
			IsValid: true,
		},
		"happy_path_with_custom_404_error_response": {
			Input: modelFixture(func(m *Model) {
				m.Config = configFixture(func(v map[string]attr.Value) {
					v["backend"] = backend
					v["regions"] = regionsFixture
					v["blocked_countries"] = blockedCountriesFixture
					v["waf"] = defaultWaf
					v["custom_404_error_response"] = types.StringValue("404.html")
				})
			}),
			Expected: &cdnSdk.CreateDistributionPayload{
				Regions:                []cdnSdk.Region{"EU", "US"},
				BlockedCountries:       []string{"XX", "YY", "ZZ"},
				Waf:                    &expectedDefaultWafConfig,
				Custom404ErrorResponse: cdnSdk.PtrString("404.html"),
				Backend: cdnSdk.CreateDistributionPayloadBackend{
					HttpBackendCreate: &cdnSdk.HttpBackendCreate{
						Geofencing:           &map[string][]string{"https://de.mycoolapp.com": {"DE", "FR"}},
						OriginRequestHeaders: &map[string]string{"testHeader0": "testHeaderValue0", "testHeader1": "testHeaderValue1"},
						OriginUrl:            "https://www.mycoolapp.com",
						Type:                 "http",
					},
				},
			},
			IsValid: true,
		},
		"sad_path_model_nil": {
			Input:    nil,
			Expected: nil,
			IsValid:  false,
		},
		"sad_path_config_error": {
			Input: modelFixture(func(m *Model) {
				m.Config = types.ObjectNull(configTypes)
			}),
			Expected: nil,
			IsValid:  false,
		},
	}
	for tn, tc := range tests {
		t.Run(tn, func(t *testing.T) {
			res, err := toCreatePayload(context.Background(), tc.Input, tc.Input)
			if err != nil && tc.IsValid {
				t.Fatalf("Error converting model to create payload: %v", err)
			}

			if err == nil && !tc.IsValid {
				t.Fatalf("Should have failed")
			}

			if tc.IsValid {
				// set generated ID before diffing
				tc.Expected.IntentId = res.IntentId

				diff := cmp.Diff(res, tc.Expected, cmpopts.EquateEmpty())
				if diff != "" {
					t.Fatalf("Create Payload not as expected: %s", diff)
				}
			}
		})
	}
}

func TestToPatchPayload(t *testing.T) {
	headersMap := map[string]string{
		"testHeader0": "testHeaderValue0",
		"testHeader1": "testHeaderValue1",
	}
	headers := map[string]attr.Value{
		"testHeader0": types.StringValue("testHeaderValue0"),
		"testHeader1": types.StringValue("testHeaderValue1"),
	}
	defaultCacheConfigPatch := cdnSdk.NewCacheConfigPatch()
	defaultCacheConfigPatch.SetCacheKeyHeaders([]string{})
	defaultCacheConfigPatch.SetQueryStringVaryParameters([]string{})
	defaultCacheConfigPatch.SetQueryStringVaryEnabled(false)

	originRequestHeaders := types.MapValueMust(types.StringType, headers)
	geofencingCountries := types.ListValueMust(types.StringType, []attr.Value{
		types.StringValue("DE"),
		types.StringValue("FR"),
	})
	geofencing := types.MapValueMust(geofencingTypes.ElemType, map[string]attr.Value{
		"https://de.mycoolapp.com": geofencingCountries,
	})
	backend := types.ObjectValueMust(backendTypes, map[string]attr.Value{
		"type":                   types.StringValue("http"),
		"origin_url":             types.StringValue("https://www.mycoolapp.com"),
		"origin_request_headers": originRequestHeaders,
		"geofencing":             geofencing,
		"bucket_url":             types.StringNull(),
		"region":                 types.StringNull(),
		"credentials":            types.ObjectNull(backendCredentialsTypes),
	})
	regions := []attr.Value{types.StringValue("EU"), types.StringValue("US")}
	regionsFixture := types.ListValueMust(types.StringType, regions)
	blockedCountries := []attr.Value{types.StringValue("XX"), types.StringValue("YY"), types.StringValue("ZZ")}
	blockedCountriesFixture := types.ListValueMust(types.StringType, blockedCountries)

	defaultWafPatch := &cdnSdk.WafConfigPatch{
		Mode: new(cdnSdk.WAFMODE_DISABLED),
		Type: new(cdnSdk.WAFTYPE_FREE),
	}

	modelFixture := func(mods ...func(*Model)) *Model {
		model := &Model{
			DistributionId: types.StringValue("test-distribution-id"),
			ProjectId:      types.StringValue("test-project-id"),
			Config:         configFixture(),
		}
		for _, mod := range mods {
			mod(model)
		}

		return model
	}

	tests := map[string]struct {
		Input    *Model
		Expected *cdnSdk.PatchDistributionPayload
		IsValid  bool
	}{
		"happy_path_without_cache_config": {
			Input: modelFixture(func(m *Model) {
				m.Config = configFixture(func(v map[string]attr.Value) {
					v["backend"] = backend
					v["regions"] = regionsFixture
					v["blocked_countries"] = blockedCountriesFixture
				})
			}),
			Expected: &cdnSdk.PatchDistributionPayload{
				Config: &cdnSdk.ConfigPatch{
					Regions:          []cdnSdk.Region{"EU", "US"},
					BlockedCountries: []string{"XX", "YY", "ZZ"},
					Waf:              defaultWafPatch,
					CacheConfig:      nil,
					Backend: &cdnSdk.ConfigPatchBackend{
						HttpBackendPatch: &cdnSdk.HttpBackendPatch{
							Geofencing:           &map[string][]string{"https://de.mycoolapp.com": {"DE", "FR"}},
							OriginRequestHeaders: &headersMap,
							OriginUrl:            cdnSdk.PtrString("https://www.mycoolapp.com"),
							Type:                 "http",
						},
					},
				},
			},
			IsValid: true,
		},
		"happy_path_cache_config_resolved_defaults": {
			Input: modelFixture(func(m *Model) {
				m.Config = configFixture(func(v map[string]attr.Value) {
					v["backend"] = backend
					v["regions"] = regionsFixture
					v["blocked_countries"] = blockedCountriesFixture
					v["cache_config"] = defaultCacheConfig
				})
			}),
			Expected: &cdnSdk.PatchDistributionPayload{
				Config: &cdnSdk.ConfigPatch{
					Regions:          []cdnSdk.Region{"EU", "US"},
					BlockedCountries: []string{"XX", "YY", "ZZ"},
					Waf:              defaultWafPatch,
					CacheConfig:      defaultCacheConfigPatch,
					Backend: &cdnSdk.ConfigPatchBackend{
						HttpBackendPatch: &cdnSdk.HttpBackendPatch{
							Geofencing:           &map[string][]string{"https://de.mycoolapp.com": {"DE", "FR"}},
							OriginRequestHeaders: &headersMap,
							OriginUrl:            cdnSdk.PtrString("https://www.mycoolapp.com"),
							Type:                 "http",
						},
					},
				},
			},
			IsValid: true,
		},
		"happy_path_with_cache_config": {
			Input: modelFixture(func(m *Model) {
				m.Config = configFixture(func(v map[string]attr.Value) {
					v["backend"] = backend
					v["regions"] = regionsFixture
					v["blocked_countries"] = blockedCountriesFixture
					v["cache_config"] = types.ObjectValueMust(cacheConfigTypes, map[string]attr.Value{
						"cache_key_headers": types.ListValueMust(types.StringType, []attr.Value{
							types.StringValue("Authorization"),
						}),
						"query_string_vary_enabled": types.BoolValue(true),
						"query_string_vary_parameters": types.ListValueMust(types.StringType, []attr.Value{
							types.StringValue("utm_source"),
						}),
					})
				})
			}),
			Expected: &cdnSdk.PatchDistributionPayload{
				Config: &cdnSdk.ConfigPatch{
					Regions:          []cdnSdk.Region{"EU", "US"},
					BlockedCountries: []string{"XX", "YY", "ZZ"},
					Waf:              defaultWafPatch,
					CacheConfig: &cdnSdk.CacheConfigPatch{
						CacheKeyHeaders:           []string{"Authorization"},
						QueryStringVaryEnabled:    cdnSdk.PtrBool(true),
						QueryStringVaryParameters: []string{"utm_source"},
					},
					Backend: &cdnSdk.ConfigPatchBackend{
						HttpBackendPatch: &cdnSdk.HttpBackendPatch{
							Geofencing:           &map[string][]string{"https://de.mycoolapp.com": {"DE", "FR"}},
							OriginRequestHeaders: &headersMap,
							OriginUrl:            cdnSdk.PtrString("https://www.mycoolapp.com"),
							Type:                 "http",
						},
					},
				},
			},
			IsValid: true,
		},
		"happy_path_cache_config_empty_lists_to_clear": {
			Input: modelFixture(func(m *Model) {
				m.Config = configFixture(func(v map[string]attr.Value) {
					v["backend"] = backend
					v["regions"] = regionsFixture
					v["blocked_countries"] = blockedCountriesFixture
					v["cache_config"] = types.ObjectValueMust(cacheConfigTypes, map[string]attr.Value{
						"cache_key_headers":            types.ListValueMust(types.StringType, []attr.Value{}),
						"query_string_vary_enabled":    types.BoolValue(false),
						"query_string_vary_parameters": types.ListValueMust(types.StringType, []attr.Value{}),
					})
				})
			}),
			Expected: &cdnSdk.PatchDistributionPayload{
				Config: &cdnSdk.ConfigPatch{
					Regions:          []cdnSdk.Region{"EU", "US"},
					BlockedCountries: []string{"XX", "YY", "ZZ"},
					Waf:              defaultWafPatch,
					CacheConfig: &cdnSdk.CacheConfigPatch{
						CacheKeyHeaders:           []string{},
						QueryStringVaryEnabled:    cdnSdk.PtrBool(false),
						QueryStringVaryParameters: []string{},
					},
					Backend: &cdnSdk.ConfigPatchBackend{
						HttpBackendPatch: &cdnSdk.HttpBackendPatch{
							Geofencing:           &map[string][]string{"https://de.mycoolapp.com": {"DE", "FR"}},
							OriginRequestHeaders: &headersMap,
							OriginUrl:            cdnSdk.PtrString("https://www.mycoolapp.com"),
							Type:                 "http",
						},
					},
				},
			},
			IsValid: true,
		},
		"sad_path_model_nil": {
			Input:    nil,
			Expected: nil,
			IsValid:  false,
		},
		"sad_path_config_error": {
			Input: modelFixture(func(m *Model) {
				m.Config = types.ObjectNull(configTypes)
			}),
			Expected: nil,
			IsValid:  false,
		},
	}

	for tn, tc := range tests {
		t.Run(tn, func(t *testing.T) {
			res, err := toPatchPayload(context.Background(), tc.Input)
			if err != nil && tc.IsValid {
				t.Fatalf("Error converting model to patch payload: %v", err)
			}

			if err == nil && !tc.IsValid {
				t.Fatalf("Should have failed")
			}

			if tc.IsValid {
				tc.Expected.IntentId = res.IntentId

				diff := cmp.Diff(
					res, tc.Expected,
					cmpopts.IgnoreUnexported(
						cdnSdk.NullableString{},
						cdnSdk.NullableInt64{},
						cdnSdk.NullableConfigPatchLogSink{},
					),
					cmpopts.EquateEmpty(),
				)
				if diff != "" {
					t.Fatalf("Patch Payload not as expected: %s", diff)
				}
			}
		})
	}
}

func TestConvertConfig(t *testing.T) {
	headers := map[string]attr.Value{
		"testHeader0": types.StringValue("testHeaderValue0"),
		"testHeader1": types.StringValue("testHeaderValue1"),
	}
	originRequestHeaders := types.MapValueMust(types.StringType, headers)
	geofencingCountries := types.ListValueMust(types.StringType, []attr.Value{
		types.StringValue("DE"),
		types.StringValue("FR"),
	})
	geofencing := types.MapValueMust(geofencingTypes.ElemType, map[string]attr.Value{
		"https://de.mycoolapp.com": geofencingCountries,
	})
	backend := types.ObjectValueMust(backendTypes, map[string]attr.Value{
		"type":                   types.StringValue("http"),
		"origin_url":             types.StringValue("https://www.mycoolapp.com"),
		"origin_request_headers": originRequestHeaders,
		"geofencing":             geofencing,
		"bucket_url":             types.StringNull(),
		"region":                 types.StringNull(),
		"credentials":            types.ObjectNull(backendCredentialsTypes),
	})
	regions := []attr.Value{types.StringValue("EU"), types.StringValue("US")}
	regionsFixture := types.ListValueMust(types.StringType, regions)
	blockedCountries := []attr.Value{types.StringValue("XX"), types.StringValue("YY"), types.StringValue("ZZ")}
	blockedCountriesFixture := types.ListValueMust(types.StringType, blockedCountries)
	optimizer := types.ObjectValueMust(optimizerTypes, map[string]attr.Value{"enabled": types.BoolValue(true)})

	config := createTestConfig(map[string]attr.Value{
		"backend":                backend,
		"regions":                regionsFixture,
		"optimizer":              types.ObjectNull(optimizerTypes),
		"blocked_countries":      blockedCountriesFixture,
		"redirects":              types.ObjectNull(redirectsTypes),
		"waf":                    types.ObjectNull(wafTypes),
		"tls":                    types.ObjectNull(tlsTypes),
		"strip_response_cookies": types.BoolUnknown(),
		"forward_host_header":    types.BoolUnknown(),
	})

	matcherValues := types.ListValueMust(types.StringType, []attr.Value{
		types.StringValue("/shop/*"),
	})
	matcherVal := types.ObjectValueMust(matcherTypes, map[string]attr.Value{
		"values":                matcherValues,
		"value_match_condition": types.StringValue("ALL"),
	})
	matchersList := types.ListValueMust(types.ObjectType{AttrTypes: matcherTypes}, []attr.Value{matcherVal})

	ruleVal := types.ObjectValueMust(redirectRuleTypes, map[string]attr.Value{
		"description":          types.StringValue("Test redirect"),
		"enabled":              types.BoolValue(true),
		"target_url":           types.StringValue("https://example.com/redirect"),
		"status_code":          types.Int32Value(301),
		"rule_match_condition": types.StringValue("ALL"),
		"matchers":             matchersList,
	})
	rulesList := types.ListValueMust(types.ObjectType{AttrTypes: redirectRuleTypes}, []attr.Value{ruleVal})
	populatedWafSet := types.SetValueMust(types.StringType, []attr.Value{
		types.StringValue("rule1"),
		types.StringValue("rule2"),
	})

	redirectsConfigVal := types.ObjectValueMust(redirectsTypes, map[string]attr.Value{
		"rules": rulesList,
	})
	populatedWaf := types.ObjectValueMust(wafTypes, map[string]attr.Value{
		"mode":                          types.StringValue("ENABLED"),
		"type":                          types.StringValue("PREMIUM"),
		"paranoia_level":                types.StringValue("L2"),
		"allowed_http_versions":         populatedWafSet,
		"allowed_request_content_types": populatedWafSet,
		"allowed_http_methods":          populatedWafSet,
		"enabled_rule_ids":              populatedWafSet,
		"disabled_rule_ids":             populatedWafSet,
		"log_only_rule_ids":             populatedWafSet,
		"enabled_rule_group_ids":        populatedWafSet,
		"disabled_rule_group_ids":       populatedWafSet,
		"log_only_rule_group_ids":       populatedWafSet,
		"enabled_rule_collection_ids":   populatedWafSet,
		"disabled_rule_collection_ids":  populatedWafSet,
		"log_only_rule_collection_ids":  populatedWafSet,
	})

	expectedParanoiaLevel := cdnSdk.WafParanoiaLevel("L2")
	expectedWafConfig := cdnSdk.WafConfig{
		Mode:                       cdnSdk.WafMode("ENABLED"),
		Type:                       cdnSdk.WafType("PREMIUM"),
		ParanoiaLevel:              &expectedParanoiaLevel,
		AllowedHttpVersions:        []string{"rule1", "rule2"},
		AllowedRequestContentTypes: []string{"rule1", "rule2"},
		AllowedHttpMethods:         []string{"rule1", "rule2"},
		EnabledRuleIds:             []string{"rule1", "rule2"},
		DisabledRuleIds:            []string{"rule1", "rule2"},
		LogOnlyRuleIds:             []string{"rule1", "rule2"},
		EnabledRuleGroupIds:        []string{"rule1", "rule2"},
		DisabledRuleGroupIds:       []string{"rule1", "rule2"},
		LogOnlyRuleGroupIds:        []string{"rule1", "rule2"},
		EnabledRuleCollectionIds:   []string{"rule1", "rule2"},
		DisabledRuleCollectionIds:  []string{"rule1", "rule2"},
		LogOnlyRuleCollectionIds:   []string{"rule1", "rule2"},
	}

	modelFixture := func(mods ...func(*Model)) *Model {
		model := &Model{
			DistributionId: types.StringValue("test-distribution-id"),
			ProjectId:      types.StringValue("test-project-id"),
			Config:         config,
		}
		for _, mod := range mods {
			mod(model)
		}

		return model
	}

	tests := map[string]struct {
		Input    *Model
		Expected *cdnSdk.Config
		IsValid  bool
	}{
		"happy_path": {
			Input: modelFixture(),
			Expected: &cdnSdk.Config{
				Backend: cdnSdk.ConfigBackend{
					HttpBackend: &cdnSdk.HttpBackend{
						OriginRequestHeaders: map[string]string{
							"testHeader0": "testHeaderValue0",
							"testHeader1": "testHeaderValue1",
						},
						OriginUrl: "https://www.mycoolapp.com",
						Type:      "http",
						Geofencing: map[string][]string{
							"https://de.mycoolapp.com": {"DE", "FR"},
						},
					},
				},
				Regions:          []cdnSdk.Region{"EU", "US"},
				BlockedCountries: []string{"XX", "YY", "ZZ"},
			},
			IsValid: true,
		},
		"happy_path_with_optimizer": {
			Input: modelFixture(func(m *Model) {
				m.Config = createTestConfig(map[string]attr.Value{
					"backend":                backend,
					"regions":                regionsFixture,
					"optimizer":              optimizer,
					"blocked_countries":      blockedCountriesFixture,
					"redirects":              types.ObjectNull(redirectsTypes),
					"waf":                    types.ObjectNull(wafTypes),
					"tls":                    types.ObjectNull(tlsTypes),
					"strip_response_cookies": types.BoolUnknown(),
					"forward_host_header":    types.BoolUnknown(),
				})
			}),
			Expected: &cdnSdk.Config{
				Backend: cdnSdk.ConfigBackend{
					HttpBackend: &cdnSdk.HttpBackend{
						OriginRequestHeaders: map[string]string{
							"testHeader0": "testHeaderValue0",
							"testHeader1": "testHeaderValue1",
						},
						OriginUrl: "https://www.mycoolapp.com",
						Type:      "http",
						Geofencing: map[string][]string{
							"https://de.mycoolapp.com": {"DE", "FR"},
						},
					},
				},
				Regions:          []cdnSdk.Region{"EU", "US"},
				Optimizer:        cdnSdk.NewOptimizer(true),
				BlockedCountries: []string{"XX", "YY", "ZZ"},
			},
			IsValid: true,
		},
		"happy_path_with_tls": {
			Input: modelFixture(func(m *Model) {
				m.Config = createTestConfig(map[string]attr.Value{
					"backend":           backend,
					"regions":           regionsFixture,
					"optimizer":         types.ObjectNull(optimizerTypes),
					"blocked_countries": blockedCountriesFixture,
					"redirects":         types.ObjectNull(redirectsTypes),
					"waf":               types.ObjectNull(wafTypes),
					"tls": types.ObjectValueMust(tlsTypes, map[string]attr.Value{
						"enable_tls_10": types.BoolValue(true),
						"enable_tls_11": types.BoolValue(true),
					}),
					"strip_response_cookies": types.BoolUnknown(),
					"forward_host_header":    types.BoolUnknown(),
				})
			}),
			Expected: &cdnSdk.Config{
				Backend: cdnSdk.ConfigBackend{
					HttpBackend: &cdnSdk.HttpBackend{
						OriginRequestHeaders: map[string]string{
							"testHeader0": "testHeaderValue0",
							"testHeader1": "testHeaderValue1",
						},
						OriginUrl: "https://www.mycoolapp.com",
						Type:      "http",
						Geofencing: map[string][]string{
							"https://de.mycoolapp.com": {"DE", "FR"},
						},
					},
				},
				Regions:          []cdnSdk.Region{"EU", "US"},
				BlockedCountries: []string{"XX", "YY", "ZZ"},
				Tls: cdnSdk.TlsConfig{
					EnableTls10: true,
					EnableTls11: true,
				},
			},
			IsValid: true,
		},
		"happy_path_with_waf": {
			Input: modelFixture(func(m *Model) {
				m.Config = createTestConfig(map[string]attr.Value{
					"backend":                backend,
					"regions":                regionsFixture,
					"optimizer":              types.ObjectNull(optimizerTypes),
					"blocked_countries":      blockedCountriesFixture,
					"redirects":              types.ObjectNull(redirectsTypes),
					"waf":                    populatedWaf,
					"tls":                    types.ObjectNull(tlsTypes),
					"strip_response_cookies": types.BoolUnknown(),
					"forward_host_header":    types.BoolUnknown(),
				})
			}),
			Expected: &cdnSdk.Config{
				Backend: cdnSdk.ConfigBackend{
					HttpBackend: &cdnSdk.HttpBackend{
						OriginRequestHeaders: map[string]string{
							"testHeader0": "testHeaderValue0",
							"testHeader1": "testHeaderValue1",
						},
						OriginUrl: "https://www.mycoolapp.com",
						Type:      "http",
						Geofencing: map[string][]string{
							"https://de.mycoolapp.com": {"DE", "FR"},
						},
					},
				},
				Regions:          []cdnSdk.Region{"EU", "US"},
				BlockedCountries: []string{"XX", "YY", "ZZ"},
				Waf:              expectedWafConfig,
			},
			IsValid: true,
		},
		"happy_path_with_redirects": {
			Input: modelFixture(func(m *Model) {
				m.Config = createTestConfig(map[string]attr.Value{
					"backend":                backend,
					"regions":                regionsFixture,
					"optimizer":              types.ObjectNull(optimizerTypes),
					"blocked_countries":      blockedCountriesFixture,
					"redirects":              redirectsConfigVal,
					"waf":                    types.ObjectNull(wafTypes),
					"tls":                    types.ObjectNull(tlsTypes),
					"strip_response_cookies": types.BoolUnknown(),
					"forward_host_header":    types.BoolUnknown(),
				})
			}),
			Expected: &cdnSdk.Config{
				Backend: cdnSdk.ConfigBackend{
					HttpBackend: &cdnSdk.HttpBackend{
						OriginRequestHeaders: map[string]string{
							"testHeader0": "testHeaderValue0",
							"testHeader1": "testHeaderValue1",
						},
						OriginUrl: "https://www.mycoolapp.com",
						Type:      "http",
						Geofencing: map[string][]string{
							"https://de.mycoolapp.com": {"DE", "FR"},
						},
					},
				},
				Regions:          []cdnSdk.Region{"EU", "US"},
				BlockedCountries: []string{"XX", "YY", "ZZ"},
				Redirects: &cdnSdk.RedirectConfig{
					Rules: []cdnSdk.RedirectRule{
						{
							Description:        cdnSdk.PtrString("Test redirect"),
							Enabled:            cdnSdk.PtrBool(true),
							TargetUrl:          "https://example.com/redirect",
							StatusCode:         301,
							RuleMatchCondition: cdnSdk.MATCHCONDITION_ALL.Ptr(),
							Matchers: []cdnSdk.Matcher{
								{
									Values:              []string{"/shop/*"},
									ValueMatchCondition: cdnSdk.MATCHCONDITION_ALL.Ptr(),
								},
							},
						},
					},
				},
			},
			IsValid: true,
		},
		"happy_path_bucket": {
			Input: modelFixture(func(m *Model) {
				creds := types.ObjectValueMust(backendCredentialsTypes, map[string]attr.Value{
					"access_key_id":     types.StringValue("my-access"),
					"secret_access_key": types.StringValue("my-secret"),
				})
				bucketBackend := types.ObjectValueMust(backendTypes, map[string]attr.Value{
					"type":                   types.StringValue("bucket"),
					"bucket_url":             types.StringValue("https://s3.example.com"),
					"region":                 types.StringValue("eu01"),
					"credentials":            creds,
					"origin_url":             types.StringNull(),
					"origin_request_headers": types.MapNull(types.StringType),
					"geofencing":             types.MapNull(geofencingTypes.ElemType),
				})
				m.Config = createTestConfig(map[string]attr.Value{
					"backend":                bucketBackend,
					"regions":                regionsFixture,
					"blocked_countries":      blockedCountriesFixture,
					"optimizer":              types.ObjectNull(optimizerTypes),
					"redirects":              types.ObjectNull(redirectsTypes),
					"waf":                    types.ObjectNull(wafTypes),
					"tls":                    types.ObjectNull(tlsTypes),
					"strip_response_cookies": types.BoolUnknown(),
					"forward_host_header":    types.BoolUnknown(),
				})
			}),
			Expected: &cdnSdk.Config{
				Backend: cdnSdk.ConfigBackend{
					BucketBackend: &cdnSdk.BucketBackend{
						Type:      "bucket",
						BucketUrl: "https://s3.example.com",
						Region:    "eu01",
						// Note: config does not return credentials

					},
				},
				Regions:          []cdnSdk.Region{"EU", "US"},
				BlockedCountries: []string{"XX", "YY", "ZZ"},
			},
			IsValid: true,
		},
		"happy_path_with_blocked_ips": {
			Input: modelFixture(func(m *Model) {
				m.Config = configFixture(func(v map[string]attr.Value) {
					v["backend"] = backend
					v["regions"] = regionsFixture
					v["blocked_countries"] = blockedCountriesFixture
					v["blocked_ips"] = types.ListValueMust(types.StringType, []attr.Value{
						types.StringValue("1.2.3.4"),
						types.StringValue("5.6.7.8"),
					})
				})
			}),
			Expected: &cdnSdk.Config{
				Backend: cdnSdk.ConfigBackend{
					HttpBackend: &cdnSdk.HttpBackend{
						OriginRequestHeaders: map[string]string{
							"testHeader0": "testHeaderValue0",
							"testHeader1": "testHeaderValue1",
						},
						OriginUrl: "https://www.mycoolapp.com",
						Type:      "http",
						Geofencing: map[string][]string{
							"https://de.mycoolapp.com": {"DE", "FR"},
						},
					},
				},
				Regions:          []cdnSdk.Region{"EU", "US"},
				BlockedCountries: []string{"XX", "YY", "ZZ"},
				BlockedIps:       []string{"1.2.3.4", "5.6.7.8"},
			},
			IsValid: true,
		},
		"happy_path_with_default_cache_duration": {
			Input: modelFixture(func(m *Model) {
				m.Config = configFixture(func(v map[string]attr.Value) {
					v["backend"] = backend
					v["regions"] = regionsFixture
					v["blocked_countries"] = blockedCountriesFixture
					v["default_cache_duration"] = types.StringValue("P1DT2H30M")
				})
			}),
			Expected: &cdnSdk.Config{
				Backend: cdnSdk.ConfigBackend{
					HttpBackend: &cdnSdk.HttpBackend{
						OriginRequestHeaders: map[string]string{
							"testHeader0": "testHeaderValue0",
							"testHeader1": "testHeaderValue1",
						},
						OriginUrl: "https://www.mycoolapp.com",
						Type:      "http",
						Geofencing: map[string][]string{
							"https://de.mycoolapp.com": {"DE", "FR"},
						},
					},
				},
				Regions:              []cdnSdk.Region{"EU", "US"},
				BlockedCountries:     []string{"XX", "YY", "ZZ"},
				DefaultCacheDuration: *cdnSdk.NewNullableString(cdnSdk.PtrString("P1DT2H30M")),
			},
			IsValid: true,
		},
		"happy_path_with_monthly_limit_bytes": {
			Input: modelFixture(func(m *Model) {
				m.Config = configFixture(func(v map[string]attr.Value) {
					v["backend"] = backend
					v["regions"] = regionsFixture
					v["blocked_countries"] = blockedCountriesFixture
					v["monthly_limit_bytes"] = types.Int64Value(1073741824)
				})
			}),
			Expected: &cdnSdk.Config{
				Backend: cdnSdk.ConfigBackend{
					HttpBackend: &cdnSdk.HttpBackend{
						OriginRequestHeaders: map[string]string{
							"testHeader0": "testHeaderValue0",
							"testHeader1": "testHeaderValue1",
						},
						OriginUrl: "https://www.mycoolapp.com",
						Type:      "http",
						Geofencing: map[string][]string{
							"https://de.mycoolapp.com": {"DE", "FR"},
						},
					},
				},
				Regions:           []cdnSdk.Region{"EU", "US"},
				BlockedCountries:  []string{"XX", "YY", "ZZ"},
				MonthlyLimitBytes: *cdnSdk.NewNullableInt64(cdnSdk.PtrInt64(1073741824)),
			},
			IsValid: true,
		},
		"happy_path_with_default_root_object": {
			Input: modelFixture(func(m *Model) {
				m.Config = configFixture(func(v map[string]attr.Value) {
					v["backend"] = backend
					v["regions"] = regionsFixture
					v["blocked_countries"] = blockedCountriesFixture
					v["default_root_object"] = types.StringValue("index.html")
				})
			}),
			Expected: &cdnSdk.Config{
				Backend: cdnSdk.ConfigBackend{
					HttpBackend: &cdnSdk.HttpBackend{
						OriginRequestHeaders: map[string]string{
							"testHeader0": "testHeaderValue0",
							"testHeader1": "testHeaderValue1",
						},
						OriginUrl: "https://www.mycoolapp.com",
						Type:      "http",
						Geofencing: map[string][]string{
							"https://de.mycoolapp.com": {"DE", "FR"},
						},
					},
				},
				Regions:           []cdnSdk.Region{"EU", "US"},
				BlockedCountries:  []string{"XX", "YY", "ZZ"},
				DefaultRootObject: *cdnSdk.NewNullableString(cdnSdk.PtrString("index.html")),
			},
			IsValid: true,
		},
		"happy_path_with_custom_404_error_response": {
			Input: modelFixture(func(m *Model) {
				m.Config = configFixture(func(v map[string]attr.Value) {
					v["backend"] = backend
					v["regions"] = regionsFixture
					v["blocked_countries"] = blockedCountriesFixture
					v["custom_404_error_response"] = types.StringValue("index.html")
				})
			}),
			Expected: &cdnSdk.Config{
				Backend: cdnSdk.ConfigBackend{
					HttpBackend: &cdnSdk.HttpBackend{
						OriginRequestHeaders: map[string]string{
							"testHeader0": "testHeaderValue0",
							"testHeader1": "testHeaderValue1",
						},
						OriginUrl: "https://www.mycoolapp.com",
						Type:      "http",
						Geofencing: map[string][]string{
							"https://de.mycoolapp.com": {"DE", "FR"},
						},
					},
				},
				Regions:                []cdnSdk.Region{"EU", "US"},
				BlockedCountries:       []string{"XX", "YY", "ZZ"},
				Custom404ErrorResponse: *cdnSdk.NewNullableString(cdnSdk.PtrString("index.html")),
			},
			IsValid: true,
		},
		"sad_path_model_nil": {
			Input:    nil,
			Expected: nil,
			IsValid:  false,
		},
		"sad_path_config_error": {
			Input: modelFixture(func(m *Model) {
				m.Config = types.ObjectNull(configTypes)
			}),
			Expected: nil,
			IsValid:  false,
		},
	}

	for tn, tc := range tests {
		t.Run(tn, func(t *testing.T) {
			res, err := convertConfig(context.Background(), tc.Input)
			if err != nil && tc.IsValid {
				t.Fatalf("Error converting model to create payload: %v", err)
			}

			if err == nil && !tc.IsValid {
				t.Fatalf("Should have failed")
			}

			if tc.IsValid {
				diff := cmp.Diff(
					res, tc.Expected,
					// The struct contains now a NullableString and NullableInt64.
					// Previously those were pointers which could be compared but the value of those
					// are unexported and therefore cmp cannot compare them.
					cmp.AllowUnexported(
						cdnSdk.NullableString{},
						cdnSdk.NullableInt64{},
					),
					cmpopts.EquateEmpty(),
				)
				if diff != "" {
					t.Fatalf("Config payload not as expected: %s", diff)
				}
			}
		})
	}
}

func TestMapFields(t *testing.T) {
	createdAt := time.Now()
	updatedAt := time.Now()
	headers := map[string]attr.Value{
		"testHeader0": types.StringValue("testHeaderValue0"),
		"testHeader1": types.StringValue("testHeaderValue1"),
	}
	originRequestHeaders := types.MapValueMust(types.StringType, headers)
	backend := types.ObjectValueMust(backendTypes, map[string]attr.Value{
		"type":                   types.StringValue("http"),
		"origin_url":             types.StringValue("https://www.mycoolapp.com"),
		"origin_request_headers": originRequestHeaders,
		"geofencing":             types.MapNull(geofencingTypes.ElemType),
		"bucket_url":             types.StringNull(),
		"region":                 types.StringNull(),
		"credentials":            types.ObjectNull(backendCredentialsTypes),
	})
	regions := []attr.Value{types.StringValue("EU"), types.StringValue("US")}
	regionsFixture := types.ListValueMust(types.StringType, regions)
	blockedCountries := []attr.Value{types.StringValue("XX"), types.StringValue("YY"), types.StringValue("ZZ")}
	blockedCountriesFixture := types.ListValueMust(types.StringType, blockedCountries)
	geofencingCountries := types.ListValueMust(types.StringType, []attr.Value{types.StringValue("DE"), types.StringValue("BR")})
	geofencing := types.MapValueMust(geofencingTypes.ElemType, map[string]attr.Value{
		"test/": geofencingCountries,
	})
	geofencingInput := map[string][]string{"test/": {"DE", "BR"}}
	optimizer := types.ObjectValueMust(optimizerTypes, map[string]attr.Value{
		"enabled": types.BoolValue(true),
	})

	redirectsObjType, ok := configTypes["redirects"].(basetypes.ObjectType)
	if !ok {
		t.Fatalf("configTypes[\"redirects\"] is not of type basetypes.ObjectType")
	}

	redirectsAttrTypes := redirectsObjType.AttrTypes
	populatedWafSet := types.SetValueMust(types.StringType, []attr.Value{
		types.StringValue("rule1"),
		types.StringValue("rule2"),
	})
	populatedWaf := types.ObjectValueMust(wafTypes, map[string]attr.Value{
		"mode":                          types.StringValue("ENABLED"),
		"type":                          types.StringValue("PREMIUM"),
		"paranoia_level":                types.StringValue("L2"),
		"allowed_http_versions":         populatedWafSet,
		"allowed_request_content_types": populatedWafSet,
		"allowed_http_methods":          populatedWafSet,
		"enabled_rule_ids":              populatedWafSet,
		"disabled_rule_ids":             populatedWafSet,
		"log_only_rule_ids":             populatedWafSet,
		"enabled_rule_group_ids":        populatedWafSet,
		"disabled_rule_group_ids":       populatedWafSet,
		"log_only_rule_group_ids":       populatedWafSet,
		"enabled_rule_collection_ids":   populatedWafSet,
		"disabled_rule_collection_ids":  populatedWafSet,
		"log_only_rule_collection_ids":  populatedWafSet,
	})

	expectedParanoiaLevel := cdnSdk.WafParanoiaLevel("L2")
	expectedWafConfig := cdnSdk.WafConfig{
		Mode:                       cdnSdk.WafMode("ENABLED"),
		Type:                       cdnSdk.WafType("PREMIUM"),
		ParanoiaLevel:              &expectedParanoiaLevel,
		AllowedHttpVersions:        []string{"rule1", "rule2"},
		AllowedRequestContentTypes: []string{"rule1", "rule2"},
		AllowedHttpMethods:         []string{"rule1", "rule2"},
		EnabledRuleIds:             []string{"rule1", "rule2"},
		DisabledRuleIds:            []string{"rule1", "rule2"},
		LogOnlyRuleIds:             []string{"rule1", "rule2"},
		EnabledRuleGroupIds:        []string{"rule1", "rule2"},
		DisabledRuleGroupIds:       []string{"rule1", "rule2"},
		LogOnlyRuleGroupIds:        []string{"rule1", "rule2"},
		EnabledRuleCollectionIds:   []string{"rule1", "rule2"},
		DisabledRuleCollectionIds:  []string{"rule1", "rule2"},
		LogOnlyRuleCollectionIds:   []string{"rule1", "rule2"},
	}
	defaultWaf := types.ObjectValueMust(wafTypes, map[string]attr.Value{
		"mode":                          types.StringValue("DISABLED"),
		"type":                          types.StringValue("FREE"),
		"paranoia_level":                types.StringNull(),
		"allowed_http_versions":         types.SetNull(types.StringType),
		"allowed_request_content_types": types.SetNull(types.StringType),
		"allowed_http_methods":          types.SetNull(types.StringType),
		"enabled_rule_ids":              types.SetNull(types.StringType),
		"disabled_rule_ids":             types.SetNull(types.StringType),
		"log_only_rule_ids":             types.SetNull(types.StringType),
		"enabled_rule_group_ids":        types.SetNull(types.StringType),
		"disabled_rule_group_ids":       types.SetNull(types.StringType),
		"log_only_rule_group_ids":       types.SetNull(types.StringType),
		"enabled_rule_collection_ids":   types.SetNull(types.StringType),
		"disabled_rule_collection_ids":  types.SetNull(types.StringType),
		"log_only_rule_collection_ids":  types.SetNull(types.StringType),
	})

	// LogSink config and fixture
	testLogSinkPushUrlOld := "http://foo.bar"
	testLogSinkPushUrl := "http://foo.bar"
	testLogSinkOtlpType := cdnSdk.OTLPLOGSINKTYPE_OTLP

	// Otlp config with bearer credentials
	expectedLogSinkConfigOld := types.ObjectValueMust(logSinkTypes, map[string]attr.Value{
		"push_url": types.StringValue(testLogSinkPushUrlOld),
		"type":     types.StringValue(string(testLogSinkOtlpType)),
		"credentials": types.ObjectValueMust(logSinkCredentialsTypes, map[string]attr.Value{
			"type":                types.StringValue(string(cdnSdk.OTLPLOGSINKBEARERCREDENTIALSTYPE_BEARER)),
			"token":               types.StringValue("ey1234"),
			"token_wo":            types.StringNull(),
			"token_wo_version":    types.Int64Null(),
			"username":            types.StringNull(),
			"password":            types.StringNull(),
			"password_wo":         types.StringNull(),
			"password_wo_version": types.Int64Null(),
		}),
	})
	expectedLogSinkConfigNew := types.ObjectValueMust(logSinkTypes, map[string]attr.Value{
		"push_url": types.StringValue(testLogSinkPushUrl),
		"type":     types.StringValue(string(testLogSinkOtlpType)),
		"credentials": types.ObjectValueMust(logSinkCredentialsTypes, map[string]attr.Value{
			"type":                types.StringValue(string(cdnSdk.OTLPLOGSINKBEARERCREDENTIALSTYPE_BEARER)),
			"token":               types.StringValue("ey1234"),
			"token_wo":            types.StringNull(),
			"token_wo_version":    types.Int64Null(),
			"username":            types.StringNull(),
			"password":            types.StringNull(),
			"password_wo":         types.StringNull(),
			"password_wo_version": types.Int64Null(),
		}),
	})
	inputLogSinkConfig := cdnSdk.ConfigLogSink{
		OtlpLogSink: &cdnSdk.OtlpLogSink{
			PushUrl: testLogSinkPushUrl,
			Type:    testLogSinkOtlpType,
		},
	}

	defaultTls := types.ObjectValueMust(tlsTypes, map[string]attr.Value{
		"enable_tls_10": types.BoolValue(false),
		"enable_tls_11": types.BoolValue(false),
	})
	defaultCacheConfig := types.ObjectValueMust(cacheConfigTypes, map[string]attr.Value{
		"cache_key_headers":            types.ListValueMust(types.StringType, []attr.Value{}),
		"query_string_vary_enabled":    types.BoolValue(false),
		"query_string_vary_parameters": types.ListValueMust(types.StringType, []attr.Value{}),
	})
	config := createTestConfig(map[string]attr.Value{
		"backend":                backend,
		"regions":                regionsFixture,
		"blocked_countries":      blockedCountriesFixture,
		"optimizer":              types.ObjectNull(optimizerTypes),
		"redirects":              types.ObjectNull(redirectsAttrTypes),
		"waf":                    defaultWaf,
		"tls":                    defaultTls,
		"cache_config":           defaultCacheConfig,
		"strip_response_cookies": types.BoolValue(false),
		"forward_host_header":    types.BoolValue(false),
	})

	redirectsInput := &cdnSdk.RedirectConfig{
		Rules: []cdnSdk.RedirectRule{
			{
				Description:        cdnSdk.PtrString("Test redirect"),
				Enabled:            cdnSdk.PtrBool(true),
				TargetUrl:          "https://example.com/redirect",
				StatusCode:         301,
				RuleMatchCondition: cdnSdk.MATCHCONDITION_ALL.Ptr(),
				Matchers: []cdnSdk.Matcher{
					{
						Values:              []string{"/shop/*"},
						ValueMatchCondition: cdnSdk.MATCHCONDITION_ALL.Ptr(),
					},
				},
			},
		},
	}

	matcherValuesExpected := types.ListValueMust(types.StringType, []attr.Value{
		types.StringValue("/shop/*"),
	})
	matcherValExpected := types.ObjectValueMust(matcherTypes, map[string]attr.Value{
		"values":                matcherValuesExpected,
		"value_match_condition": types.StringValue("ALL"),
	})
	matchersListExpected := types.ListValueMust(types.ObjectType{AttrTypes: matcherTypes}, []attr.Value{matcherValExpected})

	ruleValExpected := types.ObjectValueMust(redirectRuleTypes, map[string]attr.Value{
		"description":          types.StringValue("Test redirect"),
		"enabled":              types.BoolValue(true),
		"target_url":           types.StringValue("https://example.com/redirect"),
		"status_code":          types.Int32Value(301),
		"rule_match_condition": types.StringValue("ALL"),
		"matchers":             matchersListExpected,
	})
	rulesListExpected := types.ListValueMust(types.ObjectType{AttrTypes: redirectRuleTypes}, []attr.Value{ruleValExpected})

	redirectsConfigExpected := types.ObjectValueMust(redirectsTypes, map[string]attr.Value{
		"rules": rulesListExpected,
	})

	emtpyErrorsList := types.ListValueMust(types.StringType, []attr.Value{})
	managedDomain := types.ObjectValueMust(domainTypes, map[string]attr.Value{
		"name":   types.StringValue("test.stackit-cdn.com"),
		"status": types.StringValue("ACTIVE"),
		"type":   types.StringValue("managed"),
		"errors": types.ListValueMust(types.StringType, []attr.Value{}),
	})
	domains := types.ListValueMust(types.ObjectType{AttrTypes: domainTypes}, []attr.Value{managedDomain})
	expectedModel := func(mods ...func(*Model)) *Model {
		model := &Model{
			ID:             types.StringValue("test-project-id,test-distribution-id"),
			DistributionId: types.StringValue("test-distribution-id"),
			ProjectId:      types.StringValue("test-project-id"),
			Config:         config,
			Status:         types.StringValue("ACTIVE"),
			CreatedAt:      types.StringValue(createdAt.String()),
			UpdatedAt:      types.StringValue(updatedAt.String()),
			Errors:         emtpyErrorsList,
			Domains:        domains,
		}
		for _, mod := range mods {
			mod(model)
		}

		return model
	}
	distributionFixture := func(mods ...func(*cdnSdk.Distribution)) *cdnSdk.Distribution {
		distribution := &cdnSdk.Distribution{
			Config: cdnSdk.Config{
				Backend: cdnSdk.ConfigBackend{
					HttpBackend: &cdnSdk.HttpBackend{
						OriginRequestHeaders: map[string]string{
							"testHeader0": "testHeaderValue0",
							"testHeader1": "testHeaderValue1",
						},
						OriginUrl: "https://www.mycoolapp.com",
						Type:      "http",
					},
				},
				Regions:          []cdnSdk.Region{"EU", "US"},
				BlockedCountries: []string{"XX", "YY", "ZZ"},
				Optimizer:        nil,
				Waf: cdnSdk.WafConfig{
					Mode: cdnSdk.WAFMODE_DISABLED,
					Type: cdnSdk.WAFTYPE_FREE,
				},
				Tls: cdnSdk.TlsConfig{
					EnableTls10: false,
					EnableTls11: false,
				},
			},
			CreatedAt: createdAt,
			Domains: []cdnSdk.Domain{
				{
					Name:   "test.stackit-cdn.com",
					Status: cdnSdk.DOMAINSTATUS_ACTIVE,
					Type:   "managed",
				},
			},
			Id:        "test-distribution-id",
			ProjectId: "test-project-id",
			Status:    "ACTIVE",
			UpdatedAt: updatedAt,
		}
		for _, mod := range mods {
			mod(distribution)
		}

		return distribution
	}
	// define old state with the secrets
	oldCreds := types.ObjectValueMust(backendCredentialsTypes, map[string]attr.Value{
		"access_key_id":     types.StringValue("old-access"),
		"secret_access_key": types.StringValue("old-secret"),
	})
	bucketBackendOld := types.ObjectValueMust(backendTypes, map[string]attr.Value{
		"type":                   types.StringValue("bucket"),
		"bucket_url":             types.StringValue("https://s3.example.com"),
		"region":                 types.StringValue("eu01"),
		"credentials":            oldCreds,
		"origin_url":             types.StringNull(),
		"origin_request_headers": types.MapNull(types.StringType),
		"geofencing":             types.MapNull(geofencingTypes.ElemType),
	})
	configOld := createTestConfig(map[string]attr.Value{
		"backend":                bucketBackendOld,
		"regions":                regionsFixture,
		"blocked_countries":      blockedCountriesFixture,
		"optimizer":              types.ObjectNull(optimizerTypes),
		"redirects":              types.ObjectNull(redirectsAttrTypes),
		"waf":                    types.ObjectNull(wafTypes),
		"tls":                    types.ObjectNull(tlsTypes),
		"strip_response_cookies": types.BoolUnknown(),
		"forward_host_header":    types.BoolUnknown(),
	})

	tests := map[string]struct {
		Input        *cdnSdk.Distribution
		Expected     *Model
		InitialState *Model
		IsValid      bool
	}{
		"happy_path": {
			Expected: expectedModel(),
			Input:    distributionFixture(),
			IsValid:  true,
		},
		"happy_path_with_optimizer": {
			Expected: expectedModel(func(m *Model) {
				m.Config = createTestConfig(map[string]attr.Value{
					"backend":                backend,
					"regions":                regionsFixture,
					"optimizer":              optimizer,
					"blocked_countries":      blockedCountriesFixture,
					"redirects":              types.ObjectNull(redirectsAttrTypes),
					"waf":                    defaultWaf,
					"tls":                    defaultTls,
					"cache_config":           defaultCacheConfig,
					"strip_response_cookies": types.BoolValue(false),
					"forward_host_header":    types.BoolValue(false),
				})
			}),
			Input: distributionFixture(func(d *cdnSdk.Distribution) {
				d.Config.Optimizer = &cdnSdk.Optimizer{
					Enabled: true,
				}
			}),
			IsValid: true,
		},
		"happy_path_with_geofencing": {
			Expected: expectedModel(func(m *Model) {
				backendWithGeofencing := types.ObjectValueMust(backendTypes, map[string]attr.Value{
					"type":                   types.StringValue("http"),
					"origin_url":             types.StringValue("https://www.mycoolapp.com"),
					"origin_request_headers": originRequestHeaders,
					"geofencing":             geofencing,
					"bucket_url":             types.StringNull(),
					"region":                 types.StringNull(),
					"credentials":            types.ObjectNull(backendCredentialsTypes),
				})
				m.Config = createTestConfig(map[string]attr.Value{
					"backend":                backendWithGeofencing,
					"regions":                regionsFixture,
					"optimizer":              types.ObjectNull(optimizerTypes),
					"blocked_countries":      blockedCountriesFixture,
					"redirects":              types.ObjectNull(redirectsAttrTypes),
					"waf":                    defaultWaf,
					"tls":                    defaultTls,
					"cache_config":           defaultCacheConfig,
					"strip_response_cookies": types.BoolValue(false),
					"forward_host_header":    types.BoolValue(false),
				})
			}),
			Input: distributionFixture(func(d *cdnSdk.Distribution) {
				d.Config.Backend.HttpBackend.Geofencing = geofencingInput
			}),
			IsValid: true,
		},
		"happy_path_with_redirects": {
			Expected: expectedModel(func(m *Model) {
				m.Config = createTestConfig(map[string]attr.Value{
					"backend":                backend,
					"regions":                regionsFixture,
					"optimizer":              types.ObjectNull(optimizerTypes),
					"blocked_countries":      blockedCountriesFixture,
					"redirects":              redirectsConfigExpected,
					"waf":                    defaultWaf,
					"tls":                    defaultTls,
					"cache_config":           defaultCacheConfig,
					"strip_response_cookies": types.BoolValue(false),
					"forward_host_header":    types.BoolValue(false),
				})
			}),
			Input: distributionFixture(func(d *cdnSdk.Distribution) {
				d.Config.Redirects = redirectsInput
			}),
			IsValid: true,
		},
		"happy_path_status_error": {
			Expected: expectedModel(func(m *Model) {
				m.Status = types.StringValue("ERROR")
			}),
			Input: distributionFixture(func(d *cdnSdk.Distribution) {
				d.Status = "ERROR"
			}),
			IsValid: true,
		},
		"happy_path_with_waf": {
			Expected: expectedModel(func(m *Model) {
				m.Config = createTestConfig(map[string]attr.Value{
					"backend":                backend,
					"regions":                regionsFixture,
					"optimizer":              types.ObjectNull(optimizerTypes),
					"blocked_countries":      blockedCountriesFixture,
					"redirects":              types.ObjectNull(redirectsAttrTypes),
					"waf":                    populatedWaf,
					"tls":                    defaultTls,
					"cache_config":           defaultCacheConfig,
					"strip_response_cookies": types.BoolValue(false),
					"forward_host_header":    types.BoolValue(false),
				})
			}),
			Input: distributionFixture(func(d *cdnSdk.Distribution) {
				d.Config.Waf = expectedWafConfig
			}),
			IsValid: true,
		},
		"happy_path_with_waf_empty_rule_groups": {
			Expected: expectedModel(func(m *Model) {
				emptySet := types.SetValueMust(types.StringType, []attr.Value{})
				wafWithEmptyGroups := types.ObjectValueMust(wafTypes, map[string]attr.Value{
					"mode":                          types.StringValue("ENABLED"),
					"type":                          types.StringValue("PREMIUM"),
					"paranoia_level":                types.StringValue("L2"),
					"allowed_http_versions":         populatedWafSet,
					"allowed_request_content_types": populatedWafSet,
					"allowed_http_methods":          populatedWafSet,
					"enabled_rule_ids":              populatedWafSet,
					"disabled_rule_ids":             populatedWafSet,
					"log_only_rule_ids":             populatedWafSet,
					"enabled_rule_group_ids":        emptySet,
					"disabled_rule_group_ids":       emptySet,
					"log_only_rule_group_ids":       emptySet,
					"enabled_rule_collection_ids":   populatedWafSet,
					"disabled_rule_collection_ids":  populatedWafSet,
					"log_only_rule_collection_ids":  populatedWafSet,
				})
				m.Config = createTestConfig(map[string]attr.Value{
					"backend":                backend,
					"regions":                regionsFixture,
					"optimizer":              types.ObjectNull(optimizerTypes),
					"blocked_countries":      blockedCountriesFixture,
					"redirects":              types.ObjectNull(redirectsAttrTypes),
					"waf":                    wafWithEmptyGroups,
					"tls":                    defaultTls,
					"cache_config":           defaultCacheConfig,
					"strip_response_cookies": types.BoolValue(false),
					"forward_host_header":    types.BoolValue(false),
				})
			}),
			Input: distributionFixture(func(d *cdnSdk.Distribution) {
				wafCopy := expectedWafConfig
				wafCopy.EnabledRuleGroupIds = []string{}
				wafCopy.DisabledRuleGroupIds = []string{}
				wafCopy.LogOnlyRuleGroupIds = []string{}
				d.Config.Waf = wafCopy
			}),
			IsValid: true,
		},
		"happy_path_with_log_sink": {
			Expected: expectedModel(func(m *Model) {
				m.Config = createTestConfig(map[string]attr.Value{
					"backend":                backend,
					"regions":                regionsFixture,
					"optimizer":              types.ObjectNull(optimizerTypes),
					"blocked_countries":      blockedCountriesFixture,
					"redirects":              types.ObjectNull(redirectsAttrTypes),
					"waf":                    defaultWaf,
					"log_sink":               expectedLogSinkConfigNew,
					"tls":                    defaultTls,
					"cache_config":           defaultCacheConfig,
					"strip_response_cookies": types.BoolValue(false),
					"forward_host_header":    types.BoolValue(false),
				})
			}),
			InitialState: expectedModel(func(m *Model) {
				m.Config = createTestConfig(map[string]attr.Value{
					"backend":                backend,
					"regions":                regionsFixture,
					"optimizer":              types.ObjectNull(optimizerTypes),
					"blocked_countries":      blockedCountriesFixture,
					"redirects":              types.ObjectNull(redirectsAttrTypes),
					"waf":                    defaultWaf,
					"log_sink":               expectedLogSinkConfigOld,
					"tls":                    defaultTls,
					"cache_config":           defaultCacheConfig,
					"strip_response_cookies": types.BoolValue(false),
					"forward_host_header":    types.BoolValue(false),
				})
			}),
			Input: distributionFixture(func(d *cdnSdk.Distribution) {
				d.Config.LogSink = &inputLogSinkConfig
			}),
			IsValid: true,
		},
		"happy_path_with_tls_and_strip_response_and_cookies_forward": {
			Expected: expectedModel(func(m *Model) {
				m.Config = createTestConfig(map[string]attr.Value{
					"backend":           backend,
					"regions":           regionsFixture,
					"optimizer":         types.ObjectNull(optimizerTypes),
					"blocked_countries": blockedCountriesFixture,
					"redirects":         types.ObjectNull(redirectsAttrTypes),
					"waf":               defaultWaf,
					"tls": types.ObjectValueMust(tlsTypes, map[string]attr.Value{
						"enable_tls_10": types.BoolValue(true),
						"enable_tls_11": types.BoolValue(true),
					}),
					"cache_config":           defaultCacheConfig,
					"strip_response_cookies": types.BoolValue(false),
					"forward_host_header":    types.BoolValue(false),
				})
			}),
			Input: distributionFixture(func(d *cdnSdk.Distribution) {
				d.Config.Tls = cdnSdk.TlsConfig{
					EnableTls10: true,
					EnableTls11: true,
				}
				d.Config.ForwardHostHeader = false
				d.Config.StripResponseCookies = false
			}),
			IsValid: true,
		},
		"happy_path_custom_domain": {
			Expected: expectedModel(func(m *Model) {
				managedDomain := types.ObjectValueMust(domainTypes, map[string]attr.Value{
					"name":   types.StringValue("test.stackit-cdn.com"),
					"status": types.StringValue("ACTIVE"),
					"type":   types.StringValue("managed"),
					"errors": types.ListValueMust(types.StringType, []attr.Value{}),
				})
				customDomain := types.ObjectValueMust(domainTypes, map[string]attr.Value{
					"name":   types.StringValue("mycoolapp.info"),
					"status": types.StringValue("ACTIVE"),
					"type":   types.StringValue("custom"),
					"errors": types.ListValueMust(types.StringType, []attr.Value{}),
				})
				domains := types.ListValueMust(types.ObjectType{AttrTypes: domainTypes}, []attr.Value{managedDomain, customDomain})
				m.Domains = domains
			}),
			Input: distributionFixture(func(d *cdnSdk.Distribution) {
				d.Domains = []cdnSdk.Domain{
					{
						Name:   "test.stackit-cdn.com",
						Status: cdnSdk.DOMAINSTATUS_ACTIVE,
						Type:   "managed",
					},
					{
						Name:   "mycoolapp.info",
						Status: cdnSdk.DOMAINSTATUS_ACTIVE,
						Type:   "custom",
					},
				}
			}),
			IsValid: true,
		},
		"happy_path_bucket_restore_creds": {
			Input: distributionFixture(func(d *cdnSdk.Distribution) {
				d.Config.Backend = cdnSdk.ConfigBackend{
					BucketBackend: &cdnSdk.BucketBackend{
						Type:      "bucket",
						BucketUrl: "https://s3.example.com",
						Region:    "eu01",
					},
				}
			}),
			InitialState: expectedModel(func(m *Model) {
				m.Config = configOld
			}),
			Expected: expectedModel(func(m *Model) {
				m.Config = createTestConfig(map[string]attr.Value{
					"backend":                bucketBackendOld,
					"regions":                regionsFixture,
					"blocked_countries":      blockedCountriesFixture,
					"optimizer":              types.ObjectNull(optimizerTypes),
					"redirects":              types.ObjectNull(redirectsAttrTypes),
					"waf":                    defaultWaf,
					"tls":                    defaultTls,
					"cache_config":           defaultCacheConfig,
					"strip_response_cookies": types.BoolValue(false),
					"forward_host_header":    types.BoolValue(false),
				})
			}),
			IsValid: true,
		},
		"happy_path_with_blocked_ips": {
			Expected: expectedModel(func(m *Model) {
				m.Config = configFixture(func(v map[string]attr.Value) {
					v["backend"] = backend
					v["regions"] = regionsFixture
					v["blocked_countries"] = blockedCountriesFixture
					v["waf"] = defaultWaf
					v["tls"] = defaultTls
					v["cache_config"] = defaultCacheConfig
					v["strip_response_cookies"] = types.BoolValue(false)
					v["forward_host_header"] = types.BoolValue(false)
					v["blocked_ips"] = types.ListValueMust(types.StringType, []attr.Value{
						types.StringValue("1.2.3.4"),
						types.StringValue("5.6.7.8"),
					})
				})
			}),
			Input: distributionFixture(func(d *cdnSdk.Distribution) {
				d.Config.BlockedIps = []string{"1.2.3.4", "5.6.7.8"}
			}),
			IsValid: true,
		},
		"happy_path_with_default_cache_duration": {
			Expected: expectedModel(func(m *Model) {
				m.Config = configFixture(func(v map[string]attr.Value) {
					v["backend"] = backend
					v["regions"] = regionsFixture
					v["blocked_countries"] = blockedCountriesFixture
					v["waf"] = defaultWaf
					v["tls"] = defaultTls
					v["cache_config"] = defaultCacheConfig
					v["strip_response_cookies"] = types.BoolValue(false)
					v["forward_host_header"] = types.BoolValue(false)
					v["default_cache_duration"] = types.StringValue("P1DT2H30M")
				})
			}),
			Input: distributionFixture(func(d *cdnSdk.Distribution) {
				d.Config.DefaultCacheDuration = *cdnSdk.NewNullableString(cdnSdk.PtrString("P1DT2H30M"))
			}),
			IsValid: true,
		},
		"happy_path_with_monthly_limit_bytes": {
			Expected: expectedModel(func(m *Model) {
				m.Config = configFixture(func(v map[string]attr.Value) {
					v["backend"] = backend
					v["regions"] = regionsFixture
					v["blocked_countries"] = blockedCountriesFixture
					v["waf"] = defaultWaf
					v["tls"] = defaultTls
					v["cache_config"] = defaultCacheConfig
					v["strip_response_cookies"] = types.BoolValue(false)
					v["forward_host_header"] = types.BoolValue(false)
					v["monthly_limit_bytes"] = types.Int64Value(1073741824)
				})
			}),
			Input: distributionFixture(func(d *cdnSdk.Distribution) {
				d.Config.MonthlyLimitBytes = *cdnSdk.NewNullableInt64(cdnSdk.PtrInt64(1073741824))
			}),
			IsValid: true,
		},
		"happy_path_with_default_root_object": {
			Expected: expectedModel(func(m *Model) {
				m.Config = configFixture(func(v map[string]attr.Value) {
					v["backend"] = backend
					v["regions"] = regionsFixture
					v["blocked_countries"] = blockedCountriesFixture
					v["waf"] = defaultWaf
					v["tls"] = defaultTls
					v["cache_config"] = defaultCacheConfig
					v["strip_response_cookies"] = types.BoolValue(false)
					v["forward_host_header"] = types.BoolValue(false)
					v["default_root_object"] = types.StringValue("index.html")
				})
			}),
			Input: distributionFixture(func(d *cdnSdk.Distribution) {
				d.Config.DefaultRootObject = *cdnSdk.NewNullableString(cdnSdk.PtrString("index.html"))
			}),
			IsValid: true,
		},
		"happy_path_with_custom_404_error_response": {
			Expected: expectedModel(func(m *Model) {
				m.Config = configFixture(func(v map[string]attr.Value) {
					v["backend"] = backend
					v["regions"] = regionsFixture
					v["blocked_countries"] = blockedCountriesFixture
					v["waf"] = defaultWaf
					v["tls"] = defaultTls
					v["cache_config"] = defaultCacheConfig
					v["strip_response_cookies"] = types.BoolValue(false)
					v["forward_host_header"] = types.BoolValue(false)
					v["custom_404_error_response"] = types.StringValue("index.html")
				})
			}),
			Input: distributionFixture(func(d *cdnSdk.Distribution) {
				d.Config.Custom404ErrorResponse = *cdnSdk.NewNullableString(cdnSdk.PtrString("index.html"))
			}),
			IsValid: true,
		},
		"happy_path_with_cache_config": {
			Expected: expectedModel(func(m *Model) {
				m.Config = createTestConfig(map[string]attr.Value{
					"backend":           backend,
					"regions":           regionsFixture,
					"optimizer":         types.ObjectNull(optimizerTypes),
					"blocked_countries": blockedCountriesFixture,
					"redirects":         types.ObjectNull(redirectsAttrTypes),
					"waf":               defaultWaf,
					"tls":               defaultTls,
					"cache_config": types.ObjectValueMust(cacheConfigTypes, map[string]attr.Value{
						"cache_key_headers": types.ListValueMust(types.StringType, []attr.Value{
							types.StringValue("Authorization"),
							types.StringValue("Accept-Language"),
						}),
						"query_string_vary_enabled": types.BoolValue(true),
						"query_string_vary_parameters": types.ListValueMust(types.StringType, []attr.Value{
							types.StringValue("utm_source"),
							types.StringValue("page"),
						}),
					}),
					"strip_response_cookies": types.BoolValue(false),
					"forward_host_header":    types.BoolValue(false),
				})
			}),
			Input: distributionFixture(func(d *cdnSdk.Distribution) {
				d.Config.CacheConfig = cdnSdk.CacheConfig{
					CacheKeyHeaders:           []string{"Authorization", "Accept-Language"},
					QueryStringVaryEnabled:    true,
					QueryStringVaryParameters: []string{"utm_source", "page"},
				}
			}),
			IsValid: true,
		},
		"happy_path_cache_config_drift": {
			InitialState: expectedModel(func(m *Model) {
				m.Config = createTestConfig(map[string]attr.Value{
					"backend":           backend,
					"regions":           regionsFixture,
					"optimizer":         types.ObjectNull(optimizerTypes),
					"blocked_countries": blockedCountriesFixture,
					"redirects":         types.ObjectNull(redirectsAttrTypes),
					"waf":               defaultWaf,
					"tls":               defaultTls,
					"cache_config": types.ObjectValueMust(cacheConfigTypes, map[string]attr.Value{
						"cache_key_headers":            types.ListValueMust(types.StringType, []attr.Value{}),
						"query_string_vary_enabled":    types.BoolValue(true),
						"query_string_vary_parameters": types.ListValueMust(types.StringType, []attr.Value{types.StringValue("param1")}),
					}),
					"strip_response_cookies": types.BoolValue(false),
					"forward_host_header":    types.BoolValue(false),
				})
			}),
			Expected: expectedModel(func(m *Model) {
				m.Config = createTestConfig(map[string]attr.Value{
					"backend":           backend,
					"regions":           regionsFixture,
					"optimizer":         types.ObjectNull(optimizerTypes),
					"blocked_countries": blockedCountriesFixture,
					"redirects":         types.ObjectNull(redirectsAttrTypes),
					"waf":               defaultWaf,
					"tls":               defaultTls,
					"cache_config": types.ObjectValueMust(cacheConfigTypes, map[string]attr.Value{
						"cache_key_headers":            types.ListValueMust(types.StringType, []attr.Value{}),
						"query_string_vary_enabled":    types.BoolValue(false),
						"query_string_vary_parameters": types.ListValueMust(types.StringType, []attr.Value{types.StringValue("param1")}),
					}),
					"strip_response_cookies": types.BoolValue(false),
					"forward_host_header":    types.BoolValue(false),
				})
			}),
			Input: distributionFixture(func(d *cdnSdk.Distribution) {
				d.Config.CacheConfig = cdnSdk.CacheConfig{
					CacheKeyHeaders:           []string{},
					QueryStringVaryEnabled:    false,
					QueryStringVaryParameters: []string{"param1"},
				}
			}),
			IsValid: true,
		},
		"sad_path_distribution_nil": {
			Expected: nil,
			Input:    nil,
			IsValid:  false,
		},
		"sad_path_project_id_missing": {
			Expected: expectedModel(),
			Input: distributionFixture(func(d *cdnSdk.Distribution) {
				d.ProjectId = ""
			}),
			IsValid: false,
		},
		"sad_path_distribution_id_missing": {
			Expected: expectedModel(),
			Input: distributionFixture(func(d *cdnSdk.Distribution) {
				d.Id = ""
			}),
			IsValid: false,
		},
	}
	for tn, tc := range tests {
		t.Run(tn, func(t *testing.T) {
			model := &Model{}
			if tc.InitialState != nil {
				model = tc.InitialState
			} else {
				model.Config = types.ObjectNull(configTypes)
			}

			err := mapFields(context.Background(), tc.Input, model)
			if err != nil && tc.IsValid {
				t.Fatalf("Error mapping fields: %v", err)
			}

			if err == nil && !tc.IsValid {
				t.Fatalf("Should have failed")
			}

			if tc.IsValid {
				diff := cmp.Diff(model, tc.Expected)
				if diff != "" {
					t.Fatalf("Create Payload not as expected: %s", diff)
				}
			}
		})
	}
}

// TestValidateCountryCode tests the validateCountryCode function with a variety of inputs.
func TestValidateCountryCode(t *testing.T) {
	testCases := []struct {
		name          string
		inputCountry  string
		wantOutput    string
		expectError   bool
		expectedError string
	}{
		// Happy Path
		{
			name:         "Valid lowercase",
			inputCountry: "us",
			wantOutput:   "US",
			expectError:  false,
		},
		{
			name:         "Valid uppercase",
			inputCountry: "DE",
			wantOutput:   "DE",
			expectError:  false,
		},
		{
			name:         "Valid mixed case",
			inputCountry: "cA",
			wantOutput:   "CA",
			expectError:  false,
		},
		{
			name:         "Valid country code FR",
			inputCountry: "fr",
			wantOutput:   "FR",
			expectError:  false,
		},

		// Error Scenarios
		{
			name:          "Invalid length - too short",
			inputCountry:  "a",
			wantOutput:    "",
			expectError:   true,
			expectedError: "country code must be exactly 2 characters long",
		},
		{
			name:          "Invalid length - too long",
			inputCountry:  "USA",
			wantOutput:    "",
			expectError:   true,
			expectedError: "country code must be exactly 2 characters long",
		},
		{
			name:          "Invalid characters - contains number",
			inputCountry:  "U1",
			wantOutput:    "",
			expectError:   true,
			expectedError: "country code 'U1' must consist of two alphabetical letters (A-Z or a-z)",
		},
		{
			name:          "Invalid characters - contains symbol",
			inputCountry:  "D!",
			wantOutput:    "",
			expectError:   true,
			expectedError: "country code 'D!' must consist of two alphabetical letters (A-Z or a-z)",
		},
		{
			name:          "Invalid characters - both are numbers",
			inputCountry:  "42",
			wantOutput:    "",
			expectError:   true,
			expectedError: "country code '42' must consist of two alphabetical letters (A-Z or a-z)",
		},
		{
			name:          "Empty string",
			inputCountry:  "",
			wantOutput:    "",
			expectError:   true,
			expectedError: "country code must be exactly 2 characters long",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			gotOutput, err := validateCountryCode(tc.inputCountry)

			if tc.expectError {
				if err == nil {
					t.Errorf("expected an error for input '%s', but got none", tc.inputCountry)
				} else if err.Error() != tc.expectedError {
					t.Errorf("for input '%s', expected error '%s', but got '%s'", tc.inputCountry, tc.expectedError, err.Error())
				}

				if gotOutput != "" {
					t.Errorf("expected empty string on error, but got '%s'", gotOutput)
				}
			} else {
				if err != nil {
					t.Errorf("did not expect an error for input '%s', but got: %v", tc.inputCountry, err)
				}

				if gotOutput != tc.wantOutput {
					t.Errorf("for input '%s', expected output '%s', but got '%s'", tc.inputCountry, tc.wantOutput, gotOutput)
				}
			}
		})
	}
}

func testBuildCredentialsObject(credType, username, password, token attr.Value) types.Object {
	return testBuildCredentialsObjectWithWo(credType, username, password, types.StringNull(), types.Int64Null(), token, types.StringNull(), types.Int64Null())
}

func testBuildCredentialsObjectWithWo(credType, username, password, passwordWo, passwordWoVersion, token, tokenWo, tokenWoVersion attr.Value) types.Object {
	return types.ObjectValueMust(logSinkCredentialsTypes, map[string]attr.Value{
		"type":                credType,
		"username":            username,
		"password":            password,
		"password_wo":         passwordWo,
		"password_wo_version": passwordWoVersion,
		"token":               token,
		"token_wo":            tokenWo,
		"token_wo_version":    tokenWoVersion,
	})
}

func testBuildLogSinkObject(sinkType, pushUrl attr.Value, creds types.Object) types.Object {
	return types.ObjectValueMust(logSinkTypes, map[string]attr.Value{
		"type":        sinkType,
		"push_url":    pushUrl,
		"credentials": creds,
	})
}

func TestValidateLogSinkConfig(t *testing.T) {
	testCases := []struct {
		name        string
		logSink     types.Object
		expectError bool
	}{
		{
			name:        "skip_when_log_sink_null",
			logSink:     types.ObjectNull(logSinkTypes),
			expectError: false,
		},
		{
			name:        "skip_when_log_sink_unknown",
			logSink:     types.ObjectUnknown(logSinkTypes),
			expectError: false,
		},
		{
			name: "skip_when_credentials_null",
			logSink: testBuildLogSinkObject(
				types.StringValue("otlp"),
				types.StringValue("https://example.com"),
				types.ObjectNull(logSinkCredentialsTypes),
			),
			expectError: false,
		},
		{
			name: "skip_when_credentials_unknown",
			logSink: testBuildLogSinkObject(
				types.StringValue("otlp"),
				types.StringValue("https://example.com"),
				types.ObjectUnknown(logSinkCredentialsTypes),
			),
			expectError: false,
		},
		{
			name: "skip_when_sink_type_unknown",
			logSink: testBuildLogSinkObject(
				types.StringUnknown(),
				types.StringValue("https://example.com"),
				testBuildCredentialsObject(types.StringNull(), types.StringValue("u"), types.StringValue("p"), types.StringNull()),
			),
			expectError: false,
		},
		{
			name: "skip_when_creds_type_unknown",
			logSink: testBuildLogSinkObject(
				types.StringValue("otlp"),
				types.StringValue("https://example.com"),
				testBuildCredentialsObject(types.StringUnknown(), types.StringValue("u"), types.StringValue("p"), types.StringNull()),
			),
			expectError: false,
		},
		{
			name: "validates_even_when_push_url_unknown",
			logSink: testBuildLogSinkObject(
				types.StringValue("otlp"),
				types.StringUnknown(),
				testBuildCredentialsObject(types.StringValue("basic"), types.StringValue("u"), types.StringValue("p"), types.StringNull()),
			),
			expectError: false,
		},
		{
			name: "skip_when_token_unknown",
			logSink: testBuildLogSinkObject(
				types.StringValue("otlp"),
				types.StringValue("https://example.com"),
				testBuildCredentialsObject(types.StringValue("bearer"), types.StringNull(), types.StringNull(), types.StringUnknown()),
			),
			expectError: false,
		},
		{
			name: "skip_when_username_unknown",
			logSink: testBuildLogSinkObject(
				types.StringValue("loki"),
				types.StringValue("https://example.com"),
				testBuildCredentialsObject(types.StringNull(), types.StringUnknown(), types.StringValue("p"), types.StringNull()),
			),
			expectError: false,
		},
		{
			name: "skip_when_password_unknown",
			logSink: testBuildLogSinkObject(
				types.StringValue("loki"),
				types.StringValue("https://example.com"),
				testBuildCredentialsObject(types.StringNull(), types.StringValue("u"), types.StringUnknown(), types.StringNull()),
			),
			expectError: false,
		},
		{
			name: "loki_happy",
			logSink: testBuildLogSinkObject(
				types.StringValue("loki"),
				types.StringValue("https://example.com"),
				testBuildCredentialsObject(types.StringNull(), types.StringValue("u"), types.StringValue("p"), types.StringNull()),
			),
			expectError: false,
		},
		{
			name: "loki_with_creds_type_set",
			logSink: testBuildLogSinkObject(
				types.StringValue("loki"),
				types.StringValue("https://example.com"),
				testBuildCredentialsObject(types.StringValue("basic"), types.StringValue("u"), types.StringValue("p"), types.StringNull()),
			),
			expectError: true,
		},
		{
			name: "loki_with_token_set",
			logSink: testBuildLogSinkObject(
				types.StringValue("loki"),
				types.StringValue("https://example.com"),
				testBuildCredentialsObject(types.StringNull(), types.StringValue("u"), types.StringValue("p"), types.StringValue("tok")),
			),
			expectError: true,
		},
		{
			name: "loki_missing_username",
			logSink: testBuildLogSinkObject(
				types.StringValue("loki"),
				types.StringValue("https://example.com"),
				testBuildCredentialsObject(types.StringNull(), types.StringNull(), types.StringValue("p"), types.StringNull()),
			),
			expectError: true,
		},
		{
			name: "loki_missing_password",
			logSink: testBuildLogSinkObject(
				types.StringValue("loki"),
				types.StringValue("https://example.com"),
				testBuildCredentialsObject(types.StringNull(), types.StringValue("u"), types.StringNull(), types.StringNull()),
			),
			expectError: true,
		},
		{
			name: "otlp_basic_happy",
			logSink: testBuildLogSinkObject(
				types.StringValue("otlp"),
				types.StringValue("https://example.com"),
				testBuildCredentialsObject(types.StringValue("basic"), types.StringValue("u"), types.StringValue("p"), types.StringNull()),
			),
			expectError: false,
		},
		{
			name: "otlp_bearer_happy",
			logSink: testBuildLogSinkObject(
				types.StringValue("otlp"),
				types.StringValue("https://example.com"),
				testBuildCredentialsObject(types.StringValue("bearer"), types.StringNull(), types.StringNull(), types.StringValue("tok")),
			),
			expectError: false,
		},
		{
			name: "otlp_missing_creds_type",
			logSink: testBuildLogSinkObject(
				types.StringValue("otlp"),
				types.StringValue("https://example.com"),
				testBuildCredentialsObject(types.StringNull(), types.StringValue("u"), types.StringValue("p"), types.StringNull()),
			),
			expectError: true,
		},
		{
			name: "otlp_basic_with_token",
			logSink: testBuildLogSinkObject(
				types.StringValue("otlp"),
				types.StringValue("https://example.com"),
				testBuildCredentialsObject(types.StringValue("basic"), types.StringValue("u"), types.StringValue("p"), types.StringValue("tok")),
			),
			expectError: true,
		},
		{
			name: "otlp_basic_missing_username",
			logSink: testBuildLogSinkObject(
				types.StringValue("otlp"),
				types.StringValue("https://example.com"),
				testBuildCredentialsObject(types.StringValue("basic"), types.StringNull(), types.StringValue("p"), types.StringNull()),
			),
			expectError: true,
		},
		{
			name: "otlp_basic_missing_password",
			logSink: testBuildLogSinkObject(
				types.StringValue("otlp"),
				types.StringValue("https://example.com"),
				testBuildCredentialsObject(types.StringValue("basic"), types.StringValue("u"), types.StringNull(), types.StringNull()),
			),
			expectError: true,
		},
		{
			name: "otlp_bearer_with_username",
			logSink: testBuildLogSinkObject(
				types.StringValue("otlp"),
				types.StringValue("https://example.com"),
				testBuildCredentialsObject(types.StringValue("bearer"), types.StringValue("u"), types.StringNull(), types.StringValue("tok")),
			),
			expectError: true,
		},
		{
			name: "otlp_bearer_with_password",
			logSink: testBuildLogSinkObject(
				types.StringValue("otlp"),
				types.StringValue("https://example.com"),
				testBuildCredentialsObject(types.StringValue("bearer"), types.StringNull(), types.StringValue("p"), types.StringValue("tok")),
			),
			expectError: true,
		},
		{
			name: "otlp_bearer_missing_token",
			logSink: testBuildLogSinkObject(
				types.StringValue("otlp"),
				types.StringValue("https://example.com"),
				testBuildCredentialsObject(types.StringValue("bearer"), types.StringNull(), types.StringNull(), types.StringNull()),
			),
			expectError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &distributionConfig{
				LogSink: tc.logSink,
			}

			var diags diag.Diagnostics
			validateLogSinkConfig(context.Background(), cfg, &diags)

			if tc.expectError && !diags.HasError() {
				t.Fatalf("expected validation error, got none")
			}

			if !tc.expectError && diags.HasError() {
				t.Fatalf("unexpected validation errors: %v", diags)
			}
		})
	}
}

func TestToPatchLogSinkPayload(t *testing.T) {
	pushURL := "https://example.com"

	expectedLoki := &cdnSdk.ConfigPatchLogSink{
		LokiLogSinkPatch: &cdnSdk.LokiLogSinkPatch{
			Credentials: &cdnSdk.LokiLogSinkCredentials{
				Username: "testuser",
				Password: "testpassword",
			},
			PushUrl: &pushURL,
			Type:    cdnSdk.LOKILOGSINKPATCHTYPE_LOKI,
		},
	}

	expectedOtlpBasic := &cdnSdk.ConfigPatchLogSink{
		OtlpLogSinkPatch: &cdnSdk.OtlpLogSinkPatch{
			Credentials: &cdnSdk.OtlpLogSinkPatchCredentials{
				OtlpLogSinkBasicCredentials: &cdnSdk.OtlpLogSinkBasicCredentials{
					Type:     cdnSdk.OTLPLOGSINKBASICCREDENTIALSTYPE_BASIC,
					Username: "testuser",
					Password: "testpassword",
				},
			},
			PushUrl: &pushURL,
			Type:    cdnSdk.OTLPLOGSINKPATCHTYPE_OTLP,
		},
	}

	expectedOtlpBearer := &cdnSdk.ConfigPatchLogSink{
		OtlpLogSinkPatch: &cdnSdk.OtlpLogSinkPatch{
			Credentials: &cdnSdk.OtlpLogSinkPatchCredentials{
				OtlpLogSinkBearerCredentials: &cdnSdk.OtlpLogSinkBearerCredentials{
					Type:  cdnSdk.OTLPLOGSINKBEARERCREDENTIALSTYPE_BEARER,
					Token: "testtoken",
				},
			},
			PushUrl: &pushURL,
			Type:    cdnSdk.OTLPLOGSINKPATCHTYPE_OTLP,
		},
	}

	testCases := []struct {
		name        string
		input       types.Object
		expected    *cdnSdk.ConfigPatchLogSink
		expectError bool
	}{
		{
			name: "happy_path_loki",
			input: testBuildLogSinkObject(
				types.StringValue("loki"),
				types.StringValue(pushURL),
				testBuildCredentialsObject(types.StringNull(), types.StringValue("testuser"), types.StringValue("testpassword"), types.StringNull()),
			),
			expected:    expectedLoki,
			expectError: false,
		},
		{
			name: "happy_path_otlp_basic",
			input: testBuildLogSinkObject(
				types.StringValue("otlp"),
				types.StringValue(pushURL),
				testBuildCredentialsObject(types.StringValue("basic"), types.StringValue("testuser"), types.StringValue("testpassword"), types.StringNull()),
			),
			expected:    expectedOtlpBasic,
			expectError: false,
		},
		{
			name: "happy_path_otlp_bearer",
			input: testBuildLogSinkObject(
				types.StringValue("otlp"),
				types.StringValue(pushURL),
				testBuildCredentialsObject(types.StringValue("bearer"), types.StringNull(), types.StringNull(), types.StringValue("testtoken")),
			),
			expected:    expectedOtlpBearer,
			expectError: false,
		},
		{
			name: "error_unknown_sink_type",
			input: testBuildLogSinkObject(
				types.StringValue("invalid"),
				types.StringValue(pushURL),
				testBuildCredentialsObject(types.StringNull(), types.StringValue("testuser"), types.StringValue("testpassword"), types.StringNull()),
			),
			expected:    nil,
			expectError: true,
		},
		{
			name: "error_unknown_otlp_creds_type",
			input: testBuildLogSinkObject(
				types.StringValue("otlp"),
				types.StringValue(pushURL),
				testBuildCredentialsObject(types.StringValue("invalid"), types.StringValue("testuser"), types.StringValue("testpassword"), types.StringNull()),
			),
			expected:    nil,
			expectError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := toPatchLogSinkPayload(context.Background(), tc.input, types.ObjectNull(logSinkTypes), tc.input)

			if tc.expectError {
				if err == nil {
					t.Fatalf("expected error, got none")
				}

				if result != nil {
					t.Fatalf("expected nil result on error, got %v", result)
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			diff := cmp.Diff(tc.expected, result, cmpopts.EquateEmpty())
			if diff != "" {
				t.Fatalf("Patch payload not as expected: %s", diff)
			}
		})
	}
}

func TestMapLogSinkResource(t *testing.T) {
	testPushURL := "https://logs.example.com/push"

	testCases := []struct {
		name        string
		apiLogSink  *cdnSdk.ConfigLogSink
		oldLogSink  types.Object
		expected    types.Object
		expectError bool
	}{
		{
			name:        "api_nil_returns_null",
			apiLogSink:  nil,
			oldLogSink:  types.ObjectNull(logSinkTypes),
			expected:    types.ObjectNull(logSinkTypes),
			expectError: false,
		},
		{
			name: "no_drift_loki_preserves_creds",
			apiLogSink: &cdnSdk.ConfigLogSink{
				LokiLogSink: &cdnSdk.LokiLogSink{
					Type:    cdnSdk.LOKILOGSINKTYPE_LOKI,
					PushUrl: testPushURL,
				},
			},
			oldLogSink: testBuildLogSinkObject(
				types.StringValue("loki"),
				types.StringValue("https://old.example.com"),
				testBuildCredentialsObject(types.StringNull(), types.StringValue("olduser"), types.StringValue("oldpass"), types.StringNull()),
			),
			expected: testBuildLogSinkObject(
				types.StringValue("loki"),
				types.StringValue(testPushURL),
				testBuildCredentialsObject(types.StringNull(), types.StringValue("olduser"), types.StringValue("oldpass"), types.StringNull()),
			),
			expectError: false,
		},
		{
			name: "no_drift_otlp_basic_preserves_creds",
			apiLogSink: &cdnSdk.ConfigLogSink{
				OtlpLogSink: &cdnSdk.OtlpLogSink{
					Type:    cdnSdk.OTLPLOGSINKTYPE_OTLP,
					PushUrl: testPushURL,
				},
			},
			oldLogSink: testBuildLogSinkObject(
				types.StringValue("otlp"),
				types.StringValue("https://old.example.com"),
				testBuildCredentialsObject(types.StringValue("basic"), types.StringValue("olduser"), types.StringValue("oldpass"), types.StringNull()),
			),
			expected: testBuildLogSinkObject(
				types.StringValue("otlp"),
				types.StringValue(testPushURL),
				testBuildCredentialsObject(types.StringValue("basic"), types.StringValue("olduser"), types.StringValue("oldpass"), types.StringNull()),
			),
			expectError: false,
		},
		{
			name: "no_drift_otlp_bearer_preserves_token",
			apiLogSink: &cdnSdk.ConfigLogSink{
				OtlpLogSink: &cdnSdk.OtlpLogSink{
					Type:    cdnSdk.OTLPLOGSINKTYPE_OTLP,
					PushUrl: testPushURL,
				},
			},
			oldLogSink: testBuildLogSinkObject(
				types.StringValue("otlp"),
				types.StringValue("https://old.example.com"),
				testBuildCredentialsObject(types.StringValue("bearer"), types.StringNull(), types.StringNull(), types.StringValue("oldtoken")),
			),
			expected: testBuildLogSinkObject(
				types.StringValue("otlp"),
				types.StringValue(testPushURL),
				testBuildCredentialsObject(types.StringValue("bearer"), types.StringNull(), types.StringNull(), types.StringValue("oldtoken")),
			),
			expectError: false,
		},
		{
			name: "drift_loki_to_otlp_clears_creds",
			apiLogSink: &cdnSdk.ConfigLogSink{
				OtlpLogSink: &cdnSdk.OtlpLogSink{
					Type:    cdnSdk.OTLPLOGSINKTYPE_OTLP,
					PushUrl: testPushURL,
				},
			},
			oldLogSink: testBuildLogSinkObject(
				types.StringValue("loki"),
				types.StringValue("https://loki.example.com"),
				testBuildCredentialsObject(types.StringNull(), types.StringValue("lokiuser"), types.StringValue("lokipass"), types.StringNull()),
			),
			expected: testBuildLogSinkObject(
				types.StringValue("otlp"),
				types.StringValue(testPushURL),
				testBuildCredentialsObject(types.StringNull(), types.StringNull(), types.StringNull(), types.StringNull()),
			),
			expectError: false,
		},
		{
			name: "drift_otlp_basic_to_loki_clears_creds",
			apiLogSink: &cdnSdk.ConfigLogSink{
				LokiLogSink: &cdnSdk.LokiLogSink{
					Type:    cdnSdk.LOKILOGSINKTYPE_LOKI,
					PushUrl: testPushURL,
				},
			},
			oldLogSink: testBuildLogSinkObject(
				types.StringValue("otlp"),
				types.StringValue("https://otlp.example.com"),
				testBuildCredentialsObject(types.StringValue("basic"), types.StringValue("otlpuser"), types.StringValue("otlppass"), types.StringNull()),
			),
			expected: testBuildLogSinkObject(
				types.StringValue("loki"),
				types.StringValue(testPushURL),
				testBuildCredentialsObject(types.StringNull(), types.StringNull(), types.StringNull(), types.StringNull()),
			),
			expectError: false,
		},
		{
			name: "drift_otlp_bearer_to_loki_clears_token",
			apiLogSink: &cdnSdk.ConfigLogSink{
				LokiLogSink: &cdnSdk.LokiLogSink{
					Type:    cdnSdk.LOKILOGSINKTYPE_LOKI,
					PushUrl: testPushURL,
				},
			},
			oldLogSink: testBuildLogSinkObject(
				types.StringValue("otlp"),
				types.StringValue("https://otlp.example.com"),
				testBuildCredentialsObject(types.StringValue("bearer"), types.StringNull(), types.StringNull(), types.StringValue("otlptoken")),
			),
			expected: testBuildLogSinkObject(
				types.StringValue("loki"),
				types.StringValue(testPushURL),
				testBuildCredentialsObject(types.StringNull(), types.StringNull(), types.StringNull(), types.StringNull()),
			),
			expectError: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := mapLogSinkResource(context.Background(), tc.apiLogSink, tc.oldLogSink)

			if tc.expectError {
				if err == nil {
					t.Fatalf("expected error, got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			diff := cmp.Diff(tc.expected, result)
			if diff != "" {
				t.Fatalf("mapped log_sink not as expected: %s", diff)
			}
		})
	}
}

func TestWriteOnlyLogSinkCredentials(t *testing.T) {
	testPushURL := "https://logs.example.com/push"

	t.Run("create_loki_with_password_wo", func(t *testing.T) {
		planSink := testBuildLogSinkObject(
			types.StringValue("loki"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringNull(),
				types.StringValue("user"),
				types.StringNull(), // plain password not set
				types.StringNull(), // WO stripped from plan
				types.Int64Value(1),
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
			),
		)
		configSink := testBuildLogSinkObject(
			types.StringValue("loki"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringNull(),
				types.StringValue("user"),
				types.StringNull(),
				types.StringValue("supersecret-password"), // WO in config
				types.Int64Value(1),
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
			),
		)

		payload, err := toCreateLogSinkPayload(context.Background(), planSink, configSink)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if payload.LokiLogSinkCreate == nil {
			t.Fatalf("expected LokiLogSinkCreate, got nil")
		}

		if payload.LokiLogSinkCreate.Credentials.Password != "supersecret-password" {
			t.Fatalf("expected password %q, got %q", "supersecret-password", payload.LokiLogSinkCreate.Credentials.Password)
		}
	})

	t.Run("create_otlp_basic_with_password_wo", func(t *testing.T) {
		planSink := testBuildLogSinkObject(
			types.StringValue("otlp"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringValue("basic"),
				types.StringValue("user"),
				types.StringNull(),
				types.StringNull(),
				types.Int64Value(1),
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
			),
		)
		configSink := testBuildLogSinkObject(
			types.StringValue("otlp"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringValue("basic"),
				types.StringValue("user"),
				types.StringNull(),
				types.StringValue("otlp-password"),
				types.Int64Value(1),
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
			),
		)

		payload, err := toCreateLogSinkPayload(context.Background(), planSink, configSink)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if payload.OtlpLogSinkCreate == nil || payload.OtlpLogSinkCreate.Credentials.OtlpLogSinkBasicCredentials == nil {
			t.Fatalf("expected OtlpLogSinkBasicCredentials, got nil")
		}

		if payload.OtlpLogSinkCreate.Credentials.OtlpLogSinkBasicCredentials.Password != "otlp-password" {
			t.Fatalf("expected password %q, got %q", "otlp-password", payload.OtlpLogSinkCreate.Credentials.OtlpLogSinkBasicCredentials.Password)
		}
	})

	t.Run("create_otlp_bearer_with_token_wo", func(t *testing.T) {
		planSink := testBuildLogSinkObject(
			types.StringValue("otlp"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringValue("bearer"),
				types.StringNull(),
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
				types.StringNull(),
				types.StringNull(),
				types.Int64Value(1),
			),
		)
		configSink := testBuildLogSinkObject(
			types.StringValue("otlp"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringValue("bearer"),
				types.StringNull(),
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
				types.StringNull(),
				types.StringValue("otlp-bearer-token"),
				types.Int64Value(1),
			),
		)

		payload, err := toCreateLogSinkPayload(context.Background(), planSink, configSink)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if payload.OtlpLogSinkCreate == nil || payload.OtlpLogSinkCreate.Credentials.OtlpLogSinkBearerCredentials == nil {
			t.Fatalf("expected OtlpLogSinkBearerCredentials, got nil")
		}

		if payload.OtlpLogSinkCreate.Credentials.OtlpLogSinkBearerCredentials.Token != "otlp-bearer-token" {
			t.Fatalf("expected token %q, got %q", "otlp-bearer-token", payload.OtlpLogSinkCreate.Credentials.OtlpLogSinkBearerCredentials.Token)
		}
	})

	t.Run("patch_loki_version_bumped_rotates_password", func(t *testing.T) {
		planSink := testBuildLogSinkObject(
			types.StringValue("loki"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringNull(),
				types.StringValue("user"),
				types.StringNull(),
				types.StringNull(),
				types.Int64Value(2), // version bumped to 2
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
			),
		)
		stateSink := testBuildLogSinkObject(
			types.StringValue("loki"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringNull(),
				types.StringValue("user"),
				types.StringNull(),
				types.StringNull(),
				types.Int64Value(1), // old version 1
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
			),
		)
		configSink := testBuildLogSinkObject(
			types.StringValue("loki"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringNull(),
				types.StringValue("user"),
				types.StringNull(),
				types.StringValue("new-secret"),
				types.Int64Value(2),
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
			),
		)

		patch, err := toPatchLogSinkPayload(context.Background(), planSink, stateSink, configSink)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if patch.LokiLogSinkPatch == nil || patch.LokiLogSinkPatch.Credentials == nil {
			t.Fatalf("expected credentials rotated, got nil")
		}

		if patch.LokiLogSinkPatch.Credentials.Password != "new-secret" {
			t.Fatalf("expected password %q, got %q", "new-secret", patch.LokiLogSinkPatch.Credentials.Password)
		}
	})

	t.Run("patch_loki_no_version_bump_omits_credentials", func(t *testing.T) {
		planSink := testBuildLogSinkObject(
			types.StringValue("loki"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringNull(),
				types.StringValue("user"),
				types.StringNull(),
				types.StringNull(),
				types.Int64Value(1), // unchanged version
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
			),
		)
		stateSink := testBuildLogSinkObject(
			types.StringValue("loki"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringNull(),
				types.StringValue("user"),
				types.StringNull(),
				types.StringNull(),
				types.Int64Value(1), // same version
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
			),
		)
		configSink := testBuildLogSinkObject(
			types.StringValue("loki"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringNull(),
				types.StringValue("user"),
				types.StringNull(),
				types.StringValue("new-secret-ignored"),
				types.Int64Value(1),
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
			),
		)

		patch, err := toPatchLogSinkPayload(context.Background(), planSink, stateSink, configSink)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if patch.LokiLogSinkPatch == nil {
			t.Fatalf("expected LokiLogSinkPatch, got nil")
		}

		if patch.LokiLogSinkPatch.Credentials != nil {
			t.Fatalf("expected credentials omitted, got %+v", patch.LokiLogSinkPatch.Credentials)
		}
	})

	t.Run("patch_otlp_bearer_version_bumped_rotates_token", func(t *testing.T) {
		planSink := testBuildLogSinkObject(
			types.StringValue("otlp"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringValue("bearer"),
				types.StringNull(),
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
				types.StringNull(),
				types.StringNull(),
				types.Int64Value(2),
			),
		)
		stateSink := testBuildLogSinkObject(
			types.StringValue("otlp"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringValue("bearer"),
				types.StringNull(),
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
				types.StringNull(),
				types.StringNull(),
				types.Int64Value(1),
			),
		)
		configSink := testBuildLogSinkObject(
			types.StringValue("otlp"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringValue("bearer"),
				types.StringNull(),
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
				types.StringNull(),
				types.StringValue("rotated-token"),
				types.Int64Value(2),
			),
		)

		patch, err := toPatchLogSinkPayload(context.Background(), planSink, stateSink, configSink)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if patch.OtlpLogSinkPatch == nil || patch.OtlpLogSinkPatch.Credentials == nil || patch.OtlpLogSinkPatch.Credentials.OtlpLogSinkBearerCredentials == nil {
			t.Fatalf("expected OtlpLogSinkBearerCredentials rotated, got nil")
		}

		if patch.OtlpLogSinkPatch.Credentials.OtlpLogSinkBearerCredentials.Token != "rotated-token" {
			t.Fatalf("expected token %q, got %q", "rotated-token", patch.OtlpLogSinkPatch.Credentials.OtlpLogSinkBearerCredentials.Token)
		}
	})

	t.Run("map_log_sink_preserves_wo_versions", func(t *testing.T) {
		apiLogSink := &cdnSdk.ConfigLogSink{
			LokiLogSink: &cdnSdk.LokiLogSink{
				Type:    cdnSdk.LOKILOGSINKTYPE_LOKI,
				PushUrl: testPushURL,
			},
		}
		oldLogSink := testBuildLogSinkObject(
			types.StringValue("loki"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringNull(),
				types.StringValue("user"),
				types.StringNull(),
				types.StringNull(), // WO is never in state
				types.Int64Value(42),
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
			),
		)

		result, err := mapLogSinkResource(context.Background(), apiLogSink, oldLogSink)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		var logSink logSinkConfig

		diags := result.As(context.Background(), &logSink, basetypes.ObjectAsOptions{})
		if diags.HasError() {
			t.Fatalf("diags error: %v", diags)
		}

		var creds logSinkCredentialsConfig

		diags = logSink.Credentials.As(context.Background(), &creds, basetypes.ObjectAsOptions{})
		if diags.HasError() {
			t.Fatalf("diags error: %v", diags)
		}

		if creds.PasswordWoVersion.ValueInt64() != 42 {
			t.Fatalf("expected password_wo_version 42, got %v", creds.PasswordWoVersion)
		}

		if !creds.PasswordWo.IsNull() {
			t.Fatalf("expected password_wo to be null in state, got %v", creds.PasswordWo)
		}
	})

	t.Run("patch_loki_username_changed_without_version_bump_sends_password", func(t *testing.T) {
		planSink := testBuildLogSinkObject(
			types.StringValue("loki"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringNull(),
				types.StringValue("new-user"), // username changed
				types.StringNull(),
				types.StringNull(),
				types.Int64Value(1), // version NOT bumped
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
			),
		)
		stateSink := testBuildLogSinkObject(
			types.StringValue("loki"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringNull(),
				types.StringValue("old-user"), // old username
				types.StringNull(),
				types.StringNull(),
				types.Int64Value(1),
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
			),
		)
		configSink := testBuildLogSinkObject(
			types.StringValue("loki"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringNull(),
				types.StringValue("new-user"),
				types.StringNull(),
				types.StringValue("same-password"),
				types.Int64Value(1),
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
			),
		)

		patch, err := toPatchLogSinkPayload(context.Background(), planSink, stateSink, configSink)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if patch.LokiLogSinkPatch == nil || patch.LokiLogSinkPatch.Credentials == nil {
			t.Fatalf("expected credentials re-sent on username change, got nil")
		}

		if patch.LokiLogSinkPatch.Credentials.Username != "new-user" {
			t.Fatalf("expected username %q, got %q", "new-user", patch.LokiLogSinkPatch.Credentials.Username)
		}

		if patch.LokiLogSinkPatch.Credentials.Password != "same-password" {
			t.Fatalf("expected password %q, got %q", "same-password", patch.LokiLogSinkPatch.Credentials.Password)
		}
	})

	t.Run("patch_otlp_basic_username_changed_sends_credentials", func(t *testing.T) {
		planSink := testBuildLogSinkObject(
			types.StringValue("otlp"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringValue("basic"),
				types.StringValue("new-user"),
				types.StringNull(),
				types.StringNull(),
				types.Int64Value(1),
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
			),
		)
		stateSink := testBuildLogSinkObject(
			types.StringValue("otlp"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringValue("basic"),
				types.StringValue("old-user"),
				types.StringNull(),
				types.StringNull(),
				types.Int64Value(1),
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
			),
		)
		configSink := testBuildLogSinkObject(
			types.StringValue("otlp"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringValue("basic"),
				types.StringValue("new-user"),
				types.StringNull(),
				types.StringValue("otlp-password"),
				types.Int64Value(1),
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
			),
		)

		patch, err := toPatchLogSinkPayload(context.Background(), planSink, stateSink, configSink)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if patch.OtlpLogSinkPatch == nil || patch.OtlpLogSinkPatch.Credentials == nil || patch.OtlpLogSinkPatch.Credentials.OtlpLogSinkBasicCredentials == nil {
			t.Fatalf("expected OtlpLogSinkBasicCredentials, got nil")
		}

		if patch.OtlpLogSinkPatch.Credentials.OtlpLogSinkBasicCredentials.Username != "new-user" {
			t.Fatalf("expected username %q, got %q", "new-user", patch.OtlpLogSinkPatch.Credentials.OtlpLogSinkBasicCredentials.Username)
		}

		if patch.OtlpLogSinkPatch.Credentials.OtlpLogSinkBasicCredentials.Password != "otlp-password" {
			t.Fatalf("expected password %q, got %q", "otlp-password", patch.OtlpLogSinkPatch.Credentials.OtlpLogSinkBasicCredentials.Password)
		}
	})

	t.Run("patch_otlp_basic_to_bearer_switch_sends_token", func(t *testing.T) {
		planSink := testBuildLogSinkObject(
			types.StringValue("otlp"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringValue("bearer"), // switched to bearer
				types.StringNull(),
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
				types.StringNull(),
				types.StringNull(),
				types.Int64Value(1),
			),
		)
		stateSink := testBuildLogSinkObject(
			types.StringValue("otlp"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringValue("basic"), // old was basic
				types.StringValue("user"),
				types.StringNull(),
				types.StringNull(),
				types.Int64Value(1),
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
			),
		)
		configSink := testBuildLogSinkObject(
			types.StringValue("otlp"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringValue("bearer"),
				types.StringNull(),
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
				types.StringNull(),
				types.StringValue("bearer-token"),
				types.Int64Value(1),
			),
		)

		patch, err := toPatchLogSinkPayload(context.Background(), planSink, stateSink, configSink)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if patch.OtlpLogSinkPatch == nil || patch.OtlpLogSinkPatch.Credentials == nil || patch.OtlpLogSinkPatch.Credentials.OtlpLogSinkBearerCredentials == nil {
			t.Fatalf("expected OtlpLogSinkBearerCredentials, got nil")
		}

		if patch.OtlpLogSinkPatch.Credentials.OtlpLogSinkBearerCredentials.Token != "bearer-token" {
			t.Fatalf("expected token %q, got %q", "bearer-token", patch.OtlpLogSinkPatch.Credentials.OtlpLogSinkBearerCredentials.Token)
		}
	})

	t.Run("patch_otlp_bearer_to_basic_switch_sends_password", func(t *testing.T) {
		planSink := testBuildLogSinkObject(
			types.StringValue("otlp"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringValue("basic"), // switched to basic
				types.StringValue("user"),
				types.StringNull(),
				types.StringNull(),
				types.Int64Value(1),
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
			),
		)
		stateSink := testBuildLogSinkObject(
			types.StringValue("otlp"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringValue("bearer"), // old was bearer
				types.StringNull(),
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
				types.StringNull(),
				types.StringNull(),
				types.Int64Value(1),
			),
		)
		configSink := testBuildLogSinkObject(
			types.StringValue("otlp"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringValue("basic"),
				types.StringValue("user"),
				types.StringNull(),
				types.StringValue("basic-password"),
				types.Int64Value(1),
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
			),
		)

		patch, err := toPatchLogSinkPayload(context.Background(), planSink, stateSink, configSink)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if patch.OtlpLogSinkPatch == nil || patch.OtlpLogSinkPatch.Credentials == nil || patch.OtlpLogSinkPatch.Credentials.OtlpLogSinkBasicCredentials == nil {
			t.Fatalf("expected OtlpLogSinkBasicCredentials, got nil")
		}

		if patch.OtlpLogSinkPatch.Credentials.OtlpLogSinkBasicCredentials.Password != "basic-password" {
			t.Fatalf("expected password %q, got %q", "basic-password", patch.OtlpLogSinkPatch.Credentials.OtlpLogSinkBasicCredentials.Password)
		}
	})

	t.Run("patch_loki_to_otlp_switch_sends_token", func(t *testing.T) {
		planSink := testBuildLogSinkObject(
			types.StringValue("otlp"), // switched from loki to otlp
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringValue("bearer"),
				types.StringNull(),
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
				types.StringNull(),
				types.StringNull(),
				types.Int64Value(1),
			),
		)
		stateSink := testBuildLogSinkObject(
			types.StringValue("loki"), // old was loki
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringNull(),
				types.StringValue("user"),
				types.StringNull(),
				types.StringNull(),
				types.Int64Value(1),
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
			),
		)
		configSink := testBuildLogSinkObject(
			types.StringValue("otlp"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringValue("bearer"),
				types.StringNull(),
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
				types.StringNull(),
				types.StringValue("new-otlp-token"),
				types.Int64Value(1),
			),
		)

		patch, err := toPatchLogSinkPayload(context.Background(), planSink, stateSink, configSink)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if patch.OtlpLogSinkPatch == nil || patch.OtlpLogSinkPatch.Credentials == nil || patch.OtlpLogSinkPatch.Credentials.OtlpLogSinkBearerCredentials == nil {
			t.Fatalf("expected OtlpLogSinkBearerCredentials, got nil")
		}

		if patch.OtlpLogSinkPatch.Credentials.OtlpLogSinkBearerCredentials.Token != "new-otlp-token" {
			t.Fatalf("expected token %q, got %q", "new-otlp-token", patch.OtlpLogSinkPatch.Credentials.OtlpLogSinkBearerCredentials.Token)
		}
	})

	t.Run("patch_otlp_to_loki_switch_sends_password", func(t *testing.T) {
		planSink := testBuildLogSinkObject(
			types.StringValue("loki"), // switched from otlp to loki
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringNull(),
				types.StringValue("loki-user"),
				types.StringNull(),
				types.StringNull(),
				types.Int64Value(1),
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
			),
		)
		stateSink := testBuildLogSinkObject(
			types.StringValue("otlp"), // old was otlp
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringValue("bearer"),
				types.StringNull(),
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
				types.StringNull(),
				types.StringNull(),
				types.Int64Value(1),
			),
		)
		configSink := testBuildLogSinkObject(
			types.StringValue("loki"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringNull(),
				types.StringValue("loki-user"),
				types.StringNull(),
				types.StringValue("new-loki-password"),
				types.Int64Value(1),
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
			),
		)

		patch, err := toPatchLogSinkPayload(context.Background(), planSink, stateSink, configSink)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if patch.LokiLogSinkPatch == nil || patch.LokiLogSinkPatch.Credentials == nil {
			t.Fatalf("expected LokiLogSinkPatch with credentials, got nil")
		}

		if patch.LokiLogSinkPatch.Credentials.Password != "new-loki-password" {
			t.Fatalf("expected password %q, got %q", "new-loki-password", patch.LokiLogSinkPatch.Credentials.Password)
		}
	})

	t.Run("patch_loki_username_unchanged_after_fresh_import_omits_credentials", func(t *testing.T) {
		planSink := testBuildLogSinkObject(
			types.StringValue("loki"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringNull(),
				types.StringValue("user"),
				types.StringNull(),
				types.StringNull(),
				types.Int64Value(1),
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
			),
		)
		// On fresh import, state credentials have null username (API never returned it)
		stateSink := testBuildLogSinkObject(
			types.StringValue("loki"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringNull(),
				types.StringNull(), // unknown / null from fresh import
				types.StringNull(),
				types.StringNull(),
				types.Int64Value(1), // version imported or default
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
			),
		)
		configSink := testBuildLogSinkObject(
			types.StringValue("loki"),
			types.StringValue(testPushURL),
			testBuildCredentialsObjectWithWo(
				types.StringNull(),
				types.StringValue("user"),
				types.StringNull(),
				types.StringValue("password"),
				types.Int64Value(1),
				types.StringNull(),
				types.StringNull(),
				types.Int64Null(),
			),
		)

		patch, err := toPatchLogSinkPayload(context.Background(), planSink, stateSink, configSink)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// Because state username was null (guarded), we should NOT spuriously rotate
		if patch.LokiLogSinkPatch != nil && patch.LokiLogSinkPatch.Credentials != nil {
			t.Fatalf("expected credentials omitted when state username was null, got %+v", patch.LokiLogSinkPatch.Credentials)
		}
	})
}

func TestToPatchPayloadOriginPaths(t *testing.T) {
	backend := types.ObjectValueMust(backendTypes, map[string]attr.Value{
		"type":                   types.StringValue("bucket"),
		"origin_url":             types.StringNull(),
		"origin_request_headers": types.MapNull(types.StringType),
		"geofencing":             types.MapNull(geofencingTypes.ElemType),
		"bucket_url":             types.StringValue("https://my-bucket.object.storage.eu01.onstackit.cloud"),
		"region":                 types.StringValue("eu01"),
		"credentials": types.ObjectValueMust(backendCredentialsTypes, map[string]attr.Value{
			"access_key_id":     types.StringValue("access-key"),
			"secret_access_key": types.StringValue("secret-key"),
		}),
	})
	regionsFixture := types.ListValueMust(types.StringType, []attr.Value{types.StringValue("EU")})

	t.Run("set_default_root_object", func(t *testing.T) {
		model := &Model{
			DistributionId: types.StringValue("test-distribution-id"),
			ProjectId:      types.StringValue("test-project-id"),
			Config: configFixture(func(v map[string]attr.Value) {
				v["backend"] = backend
				v["regions"] = regionsFixture
				v["default_root_object"] = types.StringValue("index.html")
			}),
		}

		res, err := toPatchPayload(context.Background(), model)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if !res.Config.DefaultRootObject.IsSet() || res.Config.DefaultRootObject.Get() == nil || *res.Config.DefaultRootObject.Get() != "index.html" {
			t.Fatalf("expected DefaultRootObject to be set to %q, got isSet=%v val=%v", "index.html", res.Config.DefaultRootObject.IsSet(), res.Config.DefaultRootObject.Get())
		}
	})

	t.Run("set_custom_404_error_response", func(t *testing.T) {
		model := &Model{
			DistributionId: types.StringValue("test-distribution-id"),
			ProjectId:      types.StringValue("test-project-id"),
			Config: configFixture(func(v map[string]attr.Value) {
				v["backend"] = backend
				v["regions"] = regionsFixture
				v["custom_404_error_response"] = types.StringValue("404.html")
			}),
		}

		res, err := toPatchPayload(context.Background(), model)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if !res.Config.Custom404ErrorResponse.IsSet() || res.Config.Custom404ErrorResponse.Get() == nil || *res.Config.Custom404ErrorResponse.Get() != "404.html" {
			t.Fatalf("expected Custom404ErrorResponse to be set to %q, got isSet=%v val=%v", "404.html", res.Config.Custom404ErrorResponse.IsSet(), res.Config.Custom404ErrorResponse.Get())
		}
	})

	t.Run("clear_default_root_object_sends_explicit_null", func(t *testing.T) {
		model := &Model{
			DistributionId: types.StringValue("test-distribution-id"),
			ProjectId:      types.StringValue("test-project-id"),
			Config: configFixture(func(v map[string]attr.Value) {
				v["backend"] = backend
				v["regions"] = regionsFixture
				v["default_root_object"] = types.StringNull()
			}),
		}

		res, err := toPatchPayload(context.Background(), model)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if !res.Config.DefaultRootObject.IsSet() || res.Config.DefaultRootObject.Get() != nil {
			t.Fatalf("expected DefaultRootObject to be explicitly set to nil, got isSet=%v val=%v", res.Config.DefaultRootObject.IsSet(), res.Config.DefaultRootObject.Get())
		}
	})

	t.Run("clear_custom_404_error_response_sends_explicit_null", func(t *testing.T) {
		model := &Model{
			DistributionId: types.StringValue("test-distribution-id"),
			ProjectId:      types.StringValue("test-project-id"),
			Config: configFixture(func(v map[string]attr.Value) {
				v["backend"] = backend
				v["regions"] = regionsFixture
				v["custom_404_error_response"] = types.StringNull()
			}),
		}

		res, err := toPatchPayload(context.Background(), model)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if !res.Config.Custom404ErrorResponse.IsSet() || res.Config.Custom404ErrorResponse.Get() != nil {
			t.Fatalf("expected Custom404ErrorResponse to be explicitly set to nil, got isSet=%v val=%v", res.Config.Custom404ErrorResponse.IsSet(), res.Config.Custom404ErrorResponse.Get())
		}
	})
}

func TestOriginPathValidator(t *testing.T) {
	testCases := []struct {
		name        string
		val         types.String
		expectError bool
	}{
		{
			name:        "null_is_valid",
			val:         types.StringNull(),
			expectError: false,
		},
		{
			name:        "unknown_is_valid",
			val:         types.StringUnknown(),
			expectError: false,
		},
		{
			name:        "valid_without_leading_slash",
			val:         types.StringValue("index.html"),
			expectError: false,
		},
		{
			name:        "valid_with_leading_slash",
			val:         types.StringValue("/index.html"),
			expectError: false,
		},
		{
			name:        "valid_nested_path",
			val:         types.StringValue("/errors/404.html"),
			expectError: false,
		},
		{
			name:        "valid_nested_path_without_leading_slash",
			val:         types.StringValue("errors/404.html"),
			expectError: false,
		},
		{
			name:        "valid_unreserved_characters",
			val:         types.StringValue("assets/v1.2/404_page-en~1.html"),
			expectError: false,
		},
		{
			name:        "valid_dot_prefix_segment",
			val:         types.StringValue(".well-known/status.json"),
			expectError: false,
		},
		{
			name:        "invalid_empty_string",
			val:         types.StringValue(""),
			expectError: true,
		},
		{
			name:        "invalid_whitespace_only",
			val:         types.StringValue("   "),
			expectError: true,
		},
		{
			name:        "invalid_single_slash_only",
			val:         types.StringValue("/"),
			expectError: true,
		},
		{
			name:        "invalid_multiple_slashes_only",
			val:         types.StringValue("///"),
			expectError: true,
		},
		{
			name:        "invalid_slashes_with_whitespace",
			val:         types.StringValue(" / "),
			expectError: true,
		},
		{
			name:        "invalid_leading_colon",
			val:         types.StringValue(":index.html"),
			expectError: true,
		},
		{
			name:        "invalid_slash_and_colon",
			val:         types.StringValue("/:index.html"),
			expectError: true,
		},
		{
			name:        "invalid_colon_scheme_without_slashes",
			val:         types.StringValue("http:index.html"),
			expectError: true,
		},
		{
			name:        "invalid_contains_url_scheme_https",
			val:         types.StringValue("https://example.com/index.html"),
			expectError: true,
		},
		{
			name:        "invalid_contains_url_scheme_with_leading_slash",
			val:         types.StringValue("/https://example.com/404.html"),
			expectError: true,
		},
		{
			name:        "invalid_consecutive_slashes",
			val:         types.StringValue("foo//bar.html"),
			expectError: true,
		},
		{
			name:        "invalid_double_leading_slash",
			val:         types.StringValue("//index.html"),
			expectError: true,
		},
		{
			name:        "invalid_trailing_slash",
			val:         types.StringValue("index.html/"),
			expectError: true,
		},
		{
			name:        "invalid_query_string",
			val:         types.StringValue("index.html?a=1"),
			expectError: true,
		},
		{
			name:        "invalid_fragment",
			val:         types.StringValue("index.html#frag"),
			expectError: true,
		},
		{
			name:        "invalid_space_in_path",
			val:         types.StringValue("my file.html"),
			expectError: true,
		},
		{
			name:        "invalid_trailing_newline",
			val:         types.StringValue("index.html\n"),
			expectError: true,
		},
	}

	v := stringvalidator.RegexMatches(originPathRegex, originPathValidationMessage)

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := validator.StringRequest{
				Path:        path.Root("config").AtName("default_root_object"),
				ConfigValue: tc.val,
			}
			resp := &validator.StringResponse{}

			v.ValidateString(context.Background(), req, resp)

			if tc.expectError && !resp.Diagnostics.HasError() {
				t.Fatalf("expected validation error for %v, got none", tc.val)
			}

			if !tc.expectError && resp.Diagnostics.HasError() {
				t.Fatalf("unexpected validation error for %v: %v", tc.val, resp.Diagnostics)
			}
		})
	}
}
