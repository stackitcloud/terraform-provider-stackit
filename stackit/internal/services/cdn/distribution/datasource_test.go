package cdn

import (
	"context"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	cdnSdk "github.com/stackitcloud/stackit-sdk-go/services/cdn/v1api"
)

func TestMapDataSourceFields(t *testing.T) {
	createdAt := time.Now()
	updatedAt := time.Now()
	headers := map[string]attr.Value{
		"testHeader0": types.StringValue("testHeaderValue0"),
		"testHeader1": types.StringValue("testHeaderValue1"),
	}
	originRequestHeaders := types.MapValueMust(types.StringType, headers)
	backend := types.ObjectValueMust(dataSourceBackendTypes, map[string]attr.Value{
		"type":                   types.StringValue("http"),
		"origin_url":             types.StringValue("https://www.mycoolapp.com"),
		"origin_request_headers": originRequestHeaders,
		"geofencing":             types.MapNull(geofencingTypes.ElemType),
		"bucket_url":             types.StringNull(),
		"region":                 types.StringNull(),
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

	emptyWafSet := types.SetNull(types.StringType)
	emptyWaf := types.ObjectValueMust(wafTypes, map[string]attr.Value{
		"mode":                          types.StringValue(""),
		"type":                          types.StringValue(""),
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
	defaultTls := types.ObjectValueMust(tlsTypes, map[string]attr.Value{
		"enable_tls_10": types.BoolValue(false),
		"enable_tls_11": types.BoolValue(false),
	})
	defaultCacheConfig := types.ObjectValueMust(cacheConfigTypes, map[string]attr.Value{
		"cache_key_headers":            types.ListValueMust(types.StringType, []attr.Value{}),
		"query_string_vary_enabled":    types.BoolValue(false),
		"query_string_vary_parameters": types.ListValueMust(types.StringType, []attr.Value{}),
	})
	config := types.ObjectValueMust(dataSourceConfigTypes, map[string]attr.Value{
		"backend":                   backend,
		"regions":                   regionsFixture,
		"blocked_countries":         blockedCountriesFixture,
		"blocked_ips":               types.ListValueMust(types.StringType, []attr.Value{}),
		"default_cache_duration":    types.StringNull(),
		"monthly_limit_bytes":       types.Int64Null(),
		"optimizer":                 types.ObjectNull(optimizerTypes),
		"redirects":                 types.ObjectNull(redirectsTypes),
		"waf":                       emptyWaf,
		"tls":                       defaultTls,
		"cache_config":              defaultCacheConfig,
		"log_sink":                  types.ObjectNull(dataSourcelogSinkTypes),
		"strip_response_cookies":    types.BoolValue(false),
		"forward_host_header":       types.BoolValue(false),
		"default_root_object":       types.StringNull(),
		"custom_404_error_response": types.StringNull(),
	})
	redirectsInput := cdnSdk.RedirectConfig{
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

	// WAF Fixtures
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

	// LogSink config and fixture
	testLogSinkPushUrl := "http://foo.bar"
	testLogSinkLokiType := cdnSdk.LOKILOGSINKTYPE_LOKI
	testLogSinkOtlpType := cdnSdk.OTLPLOGSINKTYPE_OTLP

	// Otlp config
	testLogSinkOtlpConfig := types.ObjectValueMust(dataSourcelogSinkTypes, map[string]attr.Value{
		"push_url": types.StringValue(testLogSinkPushUrl),
		"type":     types.StringValue(string(testLogSinkOtlpType)), // otlp
	})
	expectedLogSinkOtlpConfig := cdnSdk.ConfigLogSink{
		OtlpLogSink: &cdnSdk.OtlpLogSink{
			PushUrl: testLogSinkPushUrl,
			Type:    testLogSinkOtlpType,
		},
	}

	// Loki config
	testLogSinkLokiConfig := types.ObjectValueMust(dataSourcelogSinkTypes, map[string]attr.Value{
		"push_url": types.StringValue(testLogSinkPushUrl),
		"type":     types.StringValue(string(testLogSinkLokiType)), // loki
	})
	expectedLogSinkLokiConfig := cdnSdk.ConfigLogSink{
		LokiLogSink: &cdnSdk.LokiLogSink{
			PushUrl: testLogSinkPushUrl,
			Type:    testLogSinkLokiType,
		},
	}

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
			Status:    cdnSdk.DISTRIBUTIONSTATUS_ACTIVE,
			UpdatedAt: updatedAt,
		}
		for _, mod := range mods {
			mod(distribution)
		}

		return distribution
	}

	bucketBackendExpected := types.ObjectValueMust(dataSourceBackendTypes, map[string]attr.Value{
		"type":                   types.StringValue("bucket"),
		"bucket_url":             types.StringValue("https://s3.example.com"),
		"region":                 types.StringValue("eu01"),
		"origin_url":             types.StringNull(),
		"origin_request_headers": types.MapNull(types.StringType),
		"geofencing":             types.MapNull(geofencingTypes.ElemType),
	})

	tests := map[string]struct {
		Input    *cdnSdk.Distribution
		Expected *Model
		IsValid  bool
	}{
		"happy_path": {
			Expected: expectedModel(),
			Input:    distributionFixture(),
			IsValid:  true,
		},
		"happy_path_with_optimizer": {
			Expected: expectedModel(func(m *Model) {
				m.Config = types.ObjectValueMust(dataSourceConfigTypes, map[string]attr.Value{
					"backend":                   backend,
					"regions":                   regionsFixture,
					"blocked_countries":         blockedCountriesFixture,
					"blocked_ips":               types.ListValueMust(types.StringType, []attr.Value{}),
					"default_cache_duration":    types.StringNull(),
					"monthly_limit_bytes":       types.Int64Null(),
					"optimizer":                 optimizer,
					"redirects":                 types.ObjectNull(redirectsTypes),
					"waf":                       emptyWaf,
					"tls":                       defaultTls,
					"cache_config":              defaultCacheConfig,
					"log_sink":                  types.ObjectNull(dataSourcelogSinkTypes),
					"strip_response_cookies":    types.BoolValue(false),
					"forward_host_header":       types.BoolValue(false),
					"default_root_object":       types.StringNull(),
					"custom_404_error_response": types.StringNull(),
				})
			}),
			Input: distributionFixture(func(d *cdnSdk.Distribution) {
				d.Config.Optimizer = &cdnSdk.Optimizer{
					Enabled: true,
				}
			}),
			IsValid: true,
		},
		"happy_path_bucket": {
			Input: distributionFixture(func(d *cdnSdk.Distribution) {
				d.Config.Backend = cdnSdk.ConfigBackend{
					BucketBackend: &cdnSdk.BucketBackend{
						Type:      "bucket",
						BucketUrl: "https://s3.example.com",
						Region:    "eu01",
					},
				}
			}),
			Expected: expectedModel(func(m *Model) {
				m.Config = types.ObjectValueMust(dataSourceConfigTypes, map[string]attr.Value{
					"backend":                   bucketBackendExpected,
					"regions":                   regionsFixture,
					"blocked_countries":         blockedCountriesFixture,
					"blocked_ips":               types.ListValueMust(types.StringType, []attr.Value{}),
					"default_cache_duration":    types.StringNull(),
					"monthly_limit_bytes":       types.Int64Null(),
					"optimizer":                 types.ObjectNull(optimizerTypes),
					"redirects":                 types.ObjectNull(redirectsTypes),
					"waf":                       emptyWaf,
					"tls":                       defaultTls,
					"cache_config":              defaultCacheConfig,
					"log_sink":                  types.ObjectNull(dataSourcelogSinkTypes),
					"strip_response_cookies":    types.BoolValue(false),
					"forward_host_header":       types.BoolValue(false),
					"default_root_object":       types.StringNull(),
					"custom_404_error_response": types.StringNull(),
				})
			}),
			IsValid: true,
		},
		"happy_path_with_geofencing": {
			Expected: expectedModel(func(m *Model) {
				backendWithGeofencing := types.ObjectValueMust(dataSourceBackendTypes, map[string]attr.Value{
					"type":                   types.StringValue("http"),
					"origin_url":             types.StringValue("https://www.mycoolapp.com"),
					"origin_request_headers": originRequestHeaders,
					"geofencing":             geofencing,
					"bucket_url":             types.StringNull(),
					"region":                 types.StringNull(),
				})
				m.Config = types.ObjectValueMust(dataSourceConfigTypes, map[string]attr.Value{
					"backend":                   backendWithGeofencing,
					"regions":                   regionsFixture,
					"blocked_countries":         blockedCountriesFixture,
					"blocked_ips":               types.ListValueMust(types.StringType, []attr.Value{}),
					"default_cache_duration":    types.StringNull(),
					"monthly_limit_bytes":       types.Int64Null(),
					"optimizer":                 types.ObjectNull(optimizerTypes),
					"redirects":                 types.ObjectNull(redirectsTypes),
					"waf":                       emptyWaf,
					"tls":                       defaultTls,
					"cache_config":              defaultCacheConfig,
					"log_sink":                  types.ObjectNull(dataSourcelogSinkTypes),
					"strip_response_cookies":    types.BoolValue(false),
					"forward_host_header":       types.BoolValue(false),
					"default_root_object":       types.StringNull(),
					"custom_404_error_response": types.StringNull(),
				})
			}),
			Input: distributionFixture(func(d *cdnSdk.Distribution) {
				d.Config.Backend.HttpBackend.Geofencing = geofencingInput
			}),
			IsValid: true,
		},
		"happy_path_status_error": {
			Expected: expectedModel(func(m *Model) {
				m.Status = types.StringValue("ERROR")
			}),
			Input: distributionFixture(func(d *cdnSdk.Distribution) {
				d.Status = cdnSdk.DISTRIBUTIONSTATUS_ERROR
			}),
			IsValid: true,
		},
		"happy_path_with_redirects": {
			Expected: expectedModel(func(m *Model) {
				m.Config = types.ObjectValueMust(dataSourceConfigTypes, map[string]attr.Value{
					"backend":                   backend,
					"regions":                   regionsFixture,
					"blocked_countries":         blockedCountriesFixture,
					"blocked_ips":               types.ListValueMust(types.StringType, []attr.Value{}),
					"default_cache_duration":    types.StringNull(),
					"monthly_limit_bytes":       types.Int64Null(),
					"optimizer":                 types.ObjectNull(optimizerTypes),
					"redirects":                 redirectsConfigExpected,
					"waf":                       emptyWaf,
					"tls":                       defaultTls,
					"cache_config":              defaultCacheConfig,
					"log_sink":                  types.ObjectNull(dataSourcelogSinkTypes),
					"strip_response_cookies":    types.BoolValue(false),
					"forward_host_header":       types.BoolValue(false),
					"default_root_object":       types.StringNull(),
					"custom_404_error_response": types.StringNull(),
				})
			}),
			Input: distributionFixture(func(d *cdnSdk.Distribution) {
				d.Config.Redirects = &redirectsInput
			}),
			IsValid: true,
		},
		"happy_path_with_waf": {
			Expected: expectedModel(func(m *Model) {
				m.Config = types.ObjectValueMust(dataSourceConfigTypes, map[string]attr.Value{
					"backend":                   backend,
					"regions":                   regionsFixture,
					"blocked_countries":         blockedCountriesFixture,
					"blocked_ips":               types.ListValueMust(types.StringType, []attr.Value{}),
					"default_cache_duration":    types.StringNull(),
					"monthly_limit_bytes":       types.Int64Null(),
					"optimizer":                 types.ObjectNull(optimizerTypes),
					"redirects":                 types.ObjectNull(redirectsTypes),
					"waf":                       populatedWaf,
					"tls":                       defaultTls,
					"cache_config":              defaultCacheConfig,
					"log_sink":                  types.ObjectNull(dataSourcelogSinkTypes),
					"strip_response_cookies":    types.BoolValue(false),
					"forward_host_header":       types.BoolValue(false),
					"default_root_object":       types.StringNull(),
					"custom_404_error_response": types.StringNull(),
				})
			}),
			Input: distributionFixture(func(d *cdnSdk.Distribution) {
				d.Config.Waf = expectedWafConfig
			}),
			IsValid: true,
		},
		"happy_path_with_log_sink_otlp": {
			Expected: expectedModel(func(m *Model) {
				m.Config = types.ObjectValueMust(dataSourceConfigTypes, map[string]attr.Value{
					"backend":                   backend,
					"regions":                   regionsFixture,
					"blocked_countries":         blockedCountriesFixture,
					"blocked_ips":               types.ListValueMust(types.StringType, []attr.Value{}),
					"default_cache_duration":    types.StringNull(),
					"monthly_limit_bytes":       types.Int64Null(),
					"optimizer":                 types.ObjectNull(optimizerTypes),
					"redirects":                 types.ObjectNull(redirectsTypes),
					"waf":                       emptyWaf,
					"tls":                       defaultTls,
					"cache_config":              defaultCacheConfig,
					"strip_response_cookies":    types.BoolValue(false),
					"forward_host_header":       types.BoolValue(false),
					"log_sink":                  testLogSinkOtlpConfig, // otlp
					"default_root_object":       types.StringNull(),
					"custom_404_error_response": types.StringNull(),
				})
			}),
			Input: distributionFixture(func(d *cdnSdk.Distribution) {
				d.Config.LogSink = &expectedLogSinkOtlpConfig // otlp
			}),
			IsValid: true,
		},
		"happy_path_with_log_sink_loki": {
			Expected: expectedModel(func(m *Model) {
				m.Config = types.ObjectValueMust(dataSourceConfigTypes, map[string]attr.Value{
					"backend":                   backend,
					"regions":                   regionsFixture,
					"blocked_countries":         blockedCountriesFixture,
					"blocked_ips":               types.ListValueMust(types.StringType, []attr.Value{}),
					"default_cache_duration":    types.StringNull(),
					"monthly_limit_bytes":       types.Int64Null(),
					"optimizer":                 types.ObjectNull(optimizerTypes),
					"redirects":                 types.ObjectNull(redirectsTypes),
					"waf":                       emptyWaf,
					"tls":                       defaultTls,
					"cache_config":              defaultCacheConfig,
					"strip_response_cookies":    types.BoolValue(false),
					"forward_host_header":       types.BoolValue(false),
					"log_sink":                  testLogSinkLokiConfig, // loki
					"default_root_object":       types.StringNull(),
					"custom_404_error_response": types.StringNull(),
				})
			}),
			Input: distributionFixture(func(d *cdnSdk.Distribution) {
				d.Config.LogSink = &expectedLogSinkLokiConfig // loki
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
		"happy_path_with_tls_and_strip_response_and_cookies_forward": {
			Expected: expectedModel(func(m *Model) {
				m.Config = types.ObjectValueMust(dataSourceConfigTypes, map[string]attr.Value{
					"backend":                backend,
					"regions":                regionsFixture,
					"blocked_countries":      blockedCountriesFixture,
					"blocked_ips":            types.ListValueMust(types.StringType, []attr.Value{}),
					"default_cache_duration": types.StringNull(),
					"monthly_limit_bytes":    types.Int64Null(),
					"optimizer":              types.ObjectNull(optimizerTypes),
					"redirects":              types.ObjectNull(redirectsTypes),
					"waf":                    emptyWaf,
					"tls": types.ObjectValueMust(tlsTypes, map[string]attr.Value{
						"enable_tls_10": types.BoolValue(true),
						"enable_tls_11": types.BoolValue(true),
					}),
					"cache_config":              defaultCacheConfig,
					"log_sink":                  types.ObjectNull(dataSourcelogSinkTypes),
					"strip_response_cookies":    types.BoolValue(true),
					"forward_host_header":       types.BoolValue(true),
					"default_root_object":       types.StringNull(),
					"custom_404_error_response": types.StringNull(),
				})
			}),
			Input: distributionFixture(func(d *cdnSdk.Distribution) {
				d.Config.Tls = cdnSdk.TlsConfig{
					EnableTls10: true,
					EnableTls11: true,
				}
				d.Config.ForwardHostHeader = true
				d.Config.StripResponseCookies = true
			}),
			IsValid: true,
		},
		"happy_path_with_cache_config": {
			Expected: expectedModel(func(m *Model) {
				m.Config = types.ObjectValueMust(dataSourceConfigTypes, map[string]attr.Value{
					"backend":                backend,
					"regions":                regionsFixture,
					"blocked_countries":      blockedCountriesFixture,
					"blocked_ips":            types.ListValueMust(types.StringType, []attr.Value{}),
					"default_cache_duration": types.StringNull(),
					"monthly_limit_bytes":    types.Int64Null(),
					"optimizer":              types.ObjectNull(optimizerTypes),
					"redirects":              types.ObjectNull(redirectsTypes),
					"waf":                    emptyWaf,
					"tls":                    defaultTls,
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
					"log_sink":                  types.ObjectNull(dataSourcelogSinkTypes),
					"strip_response_cookies":    types.BoolValue(false),
					"forward_host_header":       types.BoolValue(false),
					"default_root_object":       types.StringNull(),
					"custom_404_error_response": types.StringNull(),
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
		"happy_path_with_cache_config_vary_disabled_with_parameters": {
			Expected: expectedModel(func(m *Model) {
				m.Config = types.ObjectValueMust(dataSourceConfigTypes, map[string]attr.Value{
					"backend":                backend,
					"regions":                regionsFixture,
					"blocked_countries":      blockedCountriesFixture,
					"blocked_ips":            types.ListValueMust(types.StringType, []attr.Value{}),
					"default_cache_duration": types.StringNull(),
					"monthly_limit_bytes":    types.Int64Null(),
					"optimizer":              types.ObjectNull(optimizerTypes),
					"redirects":              types.ObjectNull(redirectsTypes),
					"waf":                    emptyWaf,
					"tls":                    defaultTls,
					"cache_config": types.ObjectValueMust(cacheConfigTypes, map[string]attr.Value{
						"cache_key_headers":            types.ListValueMust(types.StringType, []attr.Value{}),
						"query_string_vary_enabled":    types.BoolValue(false),
						"query_string_vary_parameters": types.ListValueMust(types.StringType, []attr.Value{types.StringValue("utm_source")}),
					}),
					"log_sink":                  types.ObjectNull(dataSourcelogSinkTypes),
					"strip_response_cookies":    types.BoolValue(false),
					"forward_host_header":       types.BoolValue(false),
					"default_root_object":       types.StringNull(),
					"custom_404_error_response": types.StringNull(),
				})
			}),
			Input: distributionFixture(func(d *cdnSdk.Distribution) {
				d.Config.CacheConfig = cdnSdk.CacheConfig{
					CacheKeyHeaders:           []string{},
					QueryStringVaryEnabled:    false,
					QueryStringVaryParameters: []string{"utm_source"},
				}
			}),
			IsValid: true,
		},
		"happy_path_with_default_root_object": {
			Expected: expectedModel(func(m *Model) {
				m.Config = types.ObjectValueMust(dataSourceConfigTypes, map[string]attr.Value{
					"backend":                   backend,
					"regions":                   regionsFixture,
					"blocked_countries":         blockedCountriesFixture,
					"blocked_ips":               types.ListValueMust(types.StringType, []attr.Value{}),
					"default_cache_duration":    types.StringNull(),
					"monthly_limit_bytes":       types.Int64Null(),
					"optimizer":                 types.ObjectNull(optimizerTypes),
					"redirects":                 types.ObjectNull(redirectsTypes),
					"waf":                       emptyWaf,
					"tls":                       defaultTls,
					"cache_config":              defaultCacheConfig,
					"log_sink":                  types.ObjectNull(dataSourcelogSinkTypes),
					"strip_response_cookies":    types.BoolValue(false),
					"forward_host_header":       types.BoolValue(false),
					"default_root_object":       types.StringValue("index.html"),
					"custom_404_error_response": types.StringNull(),
				})
			}),
			Input: distributionFixture(func(d *cdnSdk.Distribution) {
				d.Config.DefaultRootObject = *cdnSdk.NewNullableString(cdnSdk.PtrString("index.html"))
			}),
			IsValid: true,
		},
		"happy_path_with_custom_404_error_response": {
			Expected: expectedModel(func(m *Model) {
				m.Config = types.ObjectValueMust(dataSourceConfigTypes, map[string]attr.Value{
					"backend":                   backend,
					"regions":                   regionsFixture,
					"blocked_countries":         blockedCountriesFixture,
					"blocked_ips":               types.ListValueMust(types.StringType, []attr.Value{}),
					"default_cache_duration":    types.StringNull(),
					"monthly_limit_bytes":       types.Int64Null(),
					"optimizer":                 types.ObjectNull(optimizerTypes),
					"redirects":                 types.ObjectNull(redirectsTypes),
					"waf":                       emptyWaf,
					"tls":                       defaultTls,
					"cache_config":              defaultCacheConfig,
					"log_sink":                  types.ObjectNull(dataSourcelogSinkTypes),
					"strip_response_cookies":    types.BoolValue(false),
					"forward_host_header":       types.BoolValue(false),
					"default_root_object":       types.StringNull(),
					"custom_404_error_response": types.StringValue("404.html"),
				})
			}),
			Input: distributionFixture(func(d *cdnSdk.Distribution) {
				d.Config.Custom404ErrorResponse = *cdnSdk.NewNullableString(cdnSdk.PtrString("404.html"))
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

			err := mapDataSourceFields(context.Background(), tc.Input, model)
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
