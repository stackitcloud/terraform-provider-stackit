package cdn_test

import (
	"context"
	cryptoRand "crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	_ "embed"
	"encoding/pem"
	"errors"
	"fmt"
	"maps"
	"math/big"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stackitcloud/stackit-sdk-go/core/oapierror"
	"github.com/stackitcloud/stackit-sdk-go/services/cdn/v1api/wait"

	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/core"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/testutil"

	cdnSdk "github.com/stackitcloud/stackit-sdk-go/services/cdn/v1api"
)

const (
	// API identifier for RRWG
	productId = "cdn"
)

var (
	bucketName             = "acc-b" + acctest.RandStringFromCharSet(3, acctest.CharSetAlpha)
	bucketNameUpdated      = "acc-b-updated" + acctest.RandStringFromCharSet(3, acctest.CharSetAlpha)
	credentialsName        = "acc-c" + acctest.RandStringFromCharSet(3, acctest.CharSetAlpha)
	credentialsNameUpdated = "acc-c-updated" + acctest.RandStringFromCharSet(3, acctest.CharSetAlpha)
	httpTestName           = "acc-h" + acctest.RandStringFromCharSet(3, acctest.CharSetAlpha)

	// FIX: Reverted to stackit.gg as used in the working old code to avoid reserved domain rejection
	dnsNameHttp       = fmt.Sprintf("tf-acc-%s.stackit.gg", strings.Split(uuid.NewString(), "-")[0])
	dnsRecordNameHttp = uuid.NewString()

	// Build the full domain name here so we can use it to sign the certificate
	fullDomainNameHttp = fmt.Sprintf("%s.%s", dnsRecordNameHttp, dnsNameHttp)

	cert, key = makeCertAndKey(testutil.OrganizationId, fullDomainNameHttp)
)

// WAF Rules for Base and Updated states
var (
	wafRule1 = "@builtin/crs/response/955100"
	wafRule2 = "@builtin/crs/response/955320"
	wafRule3 = "@builtin/crs/response/955102"
)

var (
	//go:embed testdata/resource-bucket.tf
	resourceBucket string

	//go:embed testdata/resource-http-base.tf
	resourceHttpBase string

	//go:embed testdata/resource-http-custom-domain.tf
	resourceHttpCustomDomain string

	//go:embed testdata/resource-http-log-sink-wo.tf
	resourceHttpLogSinkWo string

	//go:embed testdata/resource-waf-custom-rule.tf
	resourceWafCustomRule string

	//go:embed testdata/resource-waf-custom-rule-distribution.tf
	resourceWafCustomRuleDistribution string
)

var (
	resourceHttpFull          = resourceHttpBase + "\n" + resourceHttpCustomDomain
	resourceWafCustomRuleFull = resourceWafCustomRule + "\n" + resourceWafCustomRuleDistribution
)

var testConfigVarsBucket = config.Variables{
	"project_id":          config.StringVariable(testutil.ProjectId),
	"bucket_name":         config.StringVariable(bucketName),
	"credentials_name":    config.StringVariable(credentialsName),
	"backend_bucket_type": config.StringVariable("bucket"),
	"regions":             config.ListVariable(config.StringVariable("EU"), config.StringVariable("US")),
	"region":              config.StringVariable("eu01"),
	"optimizer":           config.BoolVariable(true),
}

func configVarsBucketUpdated() config.Variables {
	updatedConfig := maps.Clone(testConfigVarsBucket)
	updatedConfig["bucket_name"] = config.StringVariable(bucketNameUpdated)
	updatedConfig["credentials_name"] = config.StringVariable(credentialsNameUpdated)

	return updatedConfig
}

// wafConfigVariable builds the nested "waf" object variable used in the CDN
// distribution config.
func wafConfigVariable(mode, wafType, paranoiaLevel, allowedMethod, allowedContentType, allowedVersion, disabledId, enabledId, logOnlyId string) config.Variable {
	return config.ObjectVariable(map[string]config.Variable{
		"mode":                          config.StringVariable(mode),
		"type":                          config.StringVariable(wafType),
		"paranoia_level":                config.StringVariable(paranoiaLevel),
		"allowed_http_methods":          config.ListVariable(config.StringVariable(allowedMethod)),
		"allowed_http_versions":         config.ListVariable(config.StringVariable(allowedVersion)),
		"allowed_request_content_types": config.ListVariable(config.StringVariable(allowedContentType)),
		"disabled_rule_ids":             config.ListVariable(config.StringVariable(disabledId)),
		"disabled_rule_group_ids":       config.ListVariable(config.StringVariable(disabledId)),
		"disabled_rule_collection_ids":  config.ListVariable(config.StringVariable(disabledId)),
		"enabled_rule_ids":              config.ListVariable(config.StringVariable(enabledId)),
		"enabled_rule_group_ids":        config.ListVariable(config.StringVariable(enabledId)),
		"enabled_rule_collection_ids":   config.ListVariable(config.StringVariable(enabledId)),
		"log_only_rule_ids":             config.ListVariable(config.StringVariable(logOnlyId)),
		"log_only_rule_group_ids":       config.ListVariable(config.StringVariable(logOnlyId)),
		"log_only_rule_collection_ids":  config.ListVariable(config.StringVariable(logOnlyId)),
	})
}

var testConfigVarsHttp = config.Variables{
	"project_id":                    config.StringVariable(testutil.ProjectId),
	"name":                          config.StringVariable(httpTestName),
	"regions":                       config.ListVariable(config.StringVariable("EU"), config.StringVariable("US")),
	"dns_zone_name":                 config.StringVariable("acc_cdn_test_zone"),
	"dns_name":                      config.StringVariable(dnsNameHttp),
	"dns_record_name":               config.StringVariable(dnsRecordNameHttp),
	"optimizer":                     config.BoolVariable(true),
	"backend_http_type":             config.StringVariable("http"),
	"blocked_countries":             config.ListVariable(config.StringVariable("CU")),
	"blocked_ips":                   config.ListVariable(config.StringVariable("1.1.1.1")),
	"backend_origin_url":            config.StringVariable("https://test-backend-1.cdn-dev.runs.onstackit.cloud"),
	"geofencing_list":               config.ListVariable(config.StringVariable("DE")),
	"origin_request_headers_name":   config.StringVariable("X-Custom-Header"),
	"origin_request_headers_value":  config.StringVariable("x-custom-value"),
	"certificate":                   config.StringVariable(string(cert)),
	"private_key":                   config.StringVariable(string(key)),
	"redirect_target_url":           config.StringVariable("https://example.com"),
	"redirect_status_code":          config.IntegerVariable(301),
	"redirect_matcher_values":       config.ListVariable(config.StringVariable("/shop/*")),
	"redirect_rule_description":     config.StringVariable("Acc test redirect"),
	"redirect_rule_enabled":         config.BoolVariable(true),
	"redirect_rule_match_condition": config.StringVariable("ANY"),
	"redirect_matcher_condition":    config.StringVariable("ANY"),
	"tls_enable_tls_10":             config.BoolVariable(true),
	"tls_enable_tls_11":             config.BoolVariable(true),
	"strip_response_cookies":        config.BoolVariable(false),
	"forward_host_header":           config.BoolVariable(true),
	"monthly_limit_bytes":           config.IntegerVariable(104857600),
	"default_cache_duration":        config.StringVariable("PT2H"),
	"cache_key_headers":             config.ListVariable(config.StringVariable("Authorization")),
	"query_string_vary_enabled":     config.BoolVariable(true),
	"query_string_vary_parameters":  config.ListVariable(config.StringVariable("utm_source"), config.StringVariable("page")),
	"logs_display_name":             config.StringVariable("TF Acc Test"),
	"log_sink_type":                 config.StringVariable("otlp"), // Options: "loki" or "otlp"
	"waf": wafConfigVariable(
		"ENABLED",
		"FREE",
		"L2",
		"GET",
		"application/json",
		"HTTP/1.0",
		wafRule1,
		wafRule2,
		wafRule3,
	),
}

func configVarsHttpUpdated() config.Variables {
	updatedConfig := maps.Clone(testConfigVarsHttp)
	updatedConfig["regions"] = config.ListVariable(config.StringVariable("EU"), config.StringVariable("US"), config.StringVariable("ASIA"))
	updatedConfig["redirect_target_url"] = config.StringVariable("https://example.com/updated")
	updatedConfig["monthly_limit_bytes"] = config.IntegerVariable(209715200)
	updatedConfig["default_cache_duration"] = config.StringVariable("PT4H")
	updatedConfig["blocked_ips"] = config.ListVariable(config.StringVariable("1.1.1.1"), config.StringVariable("2.2.2.2"))

	// Update WAF configuration to test mutation
	updatedConfig["waf"] = wafConfigVariable("LOG_ONLY", "PREMIUM", "L3", "POST", "text/plain", "HTTP/1.1", wafRule3, wafRule2, wafRule1)

	// Update TLS
	updatedConfig["tls_enable_tls_10"] = config.BoolVariable(false)
	updatedConfig["tls_enable_tls_11"] = config.BoolVariable(false)

	// Update small features
	updatedConfig["strip_response_cookies"] = config.BoolVariable(true)
	updatedConfig["forward_host_header"] = config.BoolVariable(false)
	updatedConfig["query_string_vary_enabled"] = config.BoolVariable(false)

	return updatedConfig
}

func makeCertAndKey(organization, domain string) (cert, key []byte) {
	privateKey, err := rsa.GenerateKey(cryptoRand.Reader, 2048)
	if err != nil {
		fmt.Printf("failed to generate key: %s", err.Error())
	}

	template := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Issuer:       pkix.Name{CommonName: organization},
		Subject: pkix.Name{
			Organization: []string{organization},
			CommonName:   domain, // Required by most modern TLS validations
		},
		DNSNames:              []string{domain},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().Add(time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
	}

	cert, err = x509.CreateCertificate(
		cryptoRand.Reader,
		&template,
		&template,
		&privateKey.PublicKey,
		privateKey,
	)
	if err != nil {
		fmt.Printf("failed to generate cert: %s", err.Error())
	}

	return pem.EncodeToMemory(&pem.Block{
			Type:  "CERTIFICATE",
			Bytes: cert,
		}), pem.EncodeToMemory(&pem.Block{
			Type:  "RSA PRIVATE KEY",
			Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
		})
}

func TestAccCDNDistributionHttp(t *testing.T) {
	testutil.PrintMetadata(t, testutil.AccTestMetadata{
		ProductId: productId,
	})

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testutil.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCDNDistributionDestroy,
		Steps: []resource.TestStep{
			// Distribution Create (Only Base config)
			{
				Config:          testutil.NewConfigBuilder().EnableBetaResources(true).BuildProviderConfig() + "\n" + resourceHttpBase,
				ConfigVariables: testConfigVarsHttp,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("stackit_logs_instance.logs", "ingest_otlp_url"),
					resource.TestCheckResourceAttrSet("stackit_cdn_distribution.distribution", "distribution_id"),
					resource.TestCheckResourceAttrSet("stackit_cdn_distribution.distribution", "created_at"),
					resource.TestCheckResourceAttrSet("stackit_cdn_distribution.distribution", "updated_at"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "domains.#", "1"),
					resource.TestCheckResourceAttrSet("stackit_cdn_distribution.distribution", "domains.0.name"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "domains.0.type", "managed"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "domains.0.status", "ACTIVE"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.redirects.rules.#", "1"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.redirects.rules.0.target_url", testutil.ConvertConfigVariable(testConfigVarsHttp["redirect_target_url"])),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.redirects.rules.0.status_code", testutil.ConvertConfigVariable(testConfigVarsHttp["redirect_status_code"])),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.redirects.rules.0.description", testutil.ConvertConfigVariable(testConfigVarsHttp["redirect_rule_description"])),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.redirects.rules.0.enabled", testutil.ConvertConfigVariable(testConfigVarsHttp["redirect_rule_enabled"])),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.redirects.rules.0.rule_match_condition", testutil.ConvertConfigVariable(testConfigVarsHttp["redirect_rule_match_condition"])),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.redirects.rules.0.matchers.#", "1"),
					testutil.CheckListAttr("stackit_cdn_distribution.distribution", "config.redirects.rules.0.matchers.0.values", testConfigVarsHttp["redirect_matcher_values"]),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.redirects.rules.0.matchers.0.value_match_condition", testutil.ConvertConfigVariable(testConfigVarsHttp["redirect_matcher_condition"])),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.regions.#", "2"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.regions.0", "EU"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.regions.1", "US"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.blocked_countries.#", "1"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.blocked_countries.0", "CU"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.blocked_ips.#", "1"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.blocked_ips.0", "1.1.1.1"),
					resource.TestCheckResourceAttr(
						"stackit_cdn_distribution.distribution",
						fmt.Sprintf("config.backend.origin_request_headers.%s", testutil.ConvertConfigVariable(testConfigVarsHttp["origin_request_headers_name"])),
						testutil.ConvertConfigVariable(testConfigVarsHttp["origin_request_headers_value"]),
					),
					testutil.CheckListAttr(
						"stackit_cdn_distribution.distribution",
						fmt.Sprintf("config.backend.geofencing.%s", testutil.ConvertConfigVariable(testConfigVarsHttp["backend_origin_url"])),
						testConfigVarsHttp["geofencing_list"],
					),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.optimizer.enabled", testutil.ConvertConfigVariable(testConfigVarsHttp["optimizer"])),

					// TLS Checks
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.tls.enable_tls_10", testutil.ConvertConfigVariable(testConfigVarsHttp["tls_enable_tls_10"])),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.tls.enable_tls_11", testutil.ConvertConfigVariable(testConfigVarsHttp["tls_enable_tls_11"])),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.forward_host_header", testutil.ConvertConfigVariable(testConfigVarsHttp["forward_host_header"])),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.strip_response_cookies", testutil.ConvertConfigVariable(testConfigVarsHttp["strip_response_cookies"])),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.monthly_limit_bytes", testutil.ConvertConfigVariable(testConfigVarsHttp["monthly_limit_bytes"])),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.default_cache_duration", testutil.ConvertConfigVariable(testConfigVarsHttp["default_cache_duration"])),

					// Cache Config Checks
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.cache_config.query_string_vary_enabled", testutil.ConvertConfigVariable(testConfigVarsHttp["query_string_vary_enabled"])),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.cache_config.cache_key_headers.#", "1"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.cache_config.cache_key_headers.0", testutil.ConvertConfigVariable(testConfigVarsHttp["cache_key_headers"], 0)),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.cache_config.query_string_vary_parameters.#", "2"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.cache_config.query_string_vary_parameters.0", testutil.ConvertConfigVariable(testConfigVarsHttp["query_string_vary_parameters"], 0)),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.cache_config.query_string_vary_parameters.1", testutil.ConvertConfigVariable(testConfigVarsHttp["query_string_vary_parameters"], 1)),

					// WAF Checks
					testutil.CheckObjectAttr("stackit_cdn_distribution.distribution", "config.waf", testConfigVarsHttp["waf"]),

					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.log_sink.type", testutil.ConvertConfigVariable(testConfigVarsHttp["log_sink_type"])),

					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "project_id", testutil.ProjectId),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "status", "ACTIVE"),
				),
			},
			// Wait step, confirms the CNAME record has "propagated" before trying to add the custom domain
			{
				Config:          testutil.NewConfigBuilder().EnableBetaResources(true).BuildProviderConfig() + "\n" + resourceHttpBase,
				ConfigVariables: testConfigVarsHttp,
				Check: func(_ *terraform.State) error {
					_, err := blockUntilDomainResolves(fullDomainNameHttp)
					return err
				},
			},
			// Custom Domain Create (Now using Full config)
			{
				Config:          testutil.NewConfigBuilder().EnableBetaResources(true).BuildProviderConfig() + "\n" + resourceHttpFull,
				ConfigVariables: testConfigVarsHttp,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("stackit_cdn_custom_domain.custom_domain", "status", "ACTIVE"),
					resource.TestCheckResourceAttr("stackit_cdn_custom_domain.custom_domain", "name", fullDomainNameHttp),
					resource.TestCheckResourceAttr("stackit_cdn_custom_domain.custom_domain", "certificate.version", "1"),
					resource.TestCheckResourceAttr("stackit_cdn_custom_domain.custom_domain", "certificate.skip_dns_check", "true"),
					resource.TestCheckResourceAttrPair("stackit_cdn_distribution.distribution", "distribution_id", "stackit_cdn_custom_domain.custom_domain", "distribution_id"),
					resource.TestCheckResourceAttrPair("stackit_cdn_distribution.distribution", "project_id", "stackit_cdn_custom_domain.custom_domain", "project_id"),
				),
			},
			// Import
			{
				ResourceName:    "stackit_cdn_distribution.distribution",
				ConfigVariables: testConfigVarsHttp,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					r, ok := s.RootModule().Resources["stackit_cdn_distribution.distribution"]
					if !ok {
						return "", fmt.Errorf("couldn't find resource stackit_cdn_distribution.distribution")
					}

					distributionId, ok := r.Primary.Attributes["distribution_id"]
					if !ok {
						return "", fmt.Errorf("couldn't find attribute distribution_id")
					}

					return fmt.Sprintf("%s,%s", testutil.ProjectId, distributionId), nil
				},
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"domains",
					"config.log_sink.credentials.type",
					"config.log_sink.credentials.token",
					"config.log_sink.credentials.token_wo",
					"config.log_sink.credentials.token_wo_version",
					"config.log_sink.credentials.username",
					"config.log_sink.credentials.password",
					"config.log_sink.credentials.password_wo",
					"config.log_sink.credentials.password_wo_version",
				},
			},
			{
				ResourceName:    "stackit_cdn_custom_domain.custom_domain",
				ConfigVariables: testConfigVarsHttp,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					r, ok := s.RootModule().Resources["stackit_cdn_custom_domain.custom_domain"]
					if !ok {
						return "", fmt.Errorf("couldn't find resource stackit_cdn_custom_domain.custom_domain")
					}

					distributionId, ok := r.Primary.Attributes["distribution_id"]
					if !ok {
						return "", fmt.Errorf("couldn't find attribute distribution_id")
					}

					name, ok := r.Primary.Attributes["name"]
					if !ok {
						return "", fmt.Errorf("couldn't find attribute name")
					}

					return fmt.Sprintf("%s,%s,%s", testutil.ProjectId, distributionId, name), nil
				},
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"certificate.certificate",
					"certificate.private_key",
				},
			},
			// Data Source
			{
				Config:          testutil.NewConfigBuilder().EnableBetaResources(true).BuildProviderConfig() + "\n" + resourceHttpFull,
				ConfigVariables: testConfigVarsHttp,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.stackit_cdn_distribution.distribution", "distribution_id"),
					resource.TestCheckResourceAttrSet("data.stackit_cdn_distribution.distribution", "created_at"),
					resource.TestCheckResourceAttrSet("data.stackit_cdn_distribution.distribution", "updated_at"),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "domains.#", "2"),
					resource.TestCheckResourceAttrSet("data.stackit_cdn_distribution.distribution", "domains.0.name"),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "domains.1.name", fullDomainNameHttp),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "domains.0.status", "ACTIVE"),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "domains.1.status", "ACTIVE"),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "domains.0.type", "managed"),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "domains.1.type", "custom"),
					testutil.CheckListAttr("data.stackit_cdn_distribution.distribution", "config.regions", testConfigVarsHttp["regions"]),
					resource.TestCheckResourceAttr(
						"data.stackit_cdn_distribution.distribution",
						fmt.Sprintf("config.backend.origin_request_headers.%s", testutil.ConvertConfigVariable(testConfigVarsHttp["origin_request_headers_name"])),
						testutil.ConvertConfigVariable(testConfigVarsHttp["origin_request_headers_value"]),
					),
					testutil.CheckListAttr(
						"data.stackit_cdn_distribution.distribution",
						fmt.Sprintf("config.backend.geofencing.%s", testutil.ConvertConfigVariable(testConfigVarsHttp["backend_origin_url"])),
						testConfigVarsHttp["geofencing_list"],
					),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "config.regions.0", "EU"),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "config.regions.1", "US"),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "config.blocked_countries.#", "1"),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "config.blocked_countries.0", "CU"),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "config.blocked_ips.#", "1"),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "config.blocked_ips.0", "1.1.1.1"),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "config.optimizer.enabled", testutil.ConvertConfigVariable(testConfigVarsHttp["optimizer"])),

					// TLS Checks inside Data Source
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "config.tls.enable_tls_10", testutil.ConvertConfigVariable(testConfigVarsHttp["tls_enable_tls_10"])),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "config.tls.enable_tls_11", testutil.ConvertConfigVariable(testConfigVarsHttp["tls_enable_tls_11"])),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "config.forward_host_header", testutil.ConvertConfigVariable(testConfigVarsHttp["forward_host_header"])),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "config.strip_response_cookies", testutil.ConvertConfigVariable(testConfigVarsHttp["strip_response_cookies"])),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "config.monthly_limit_bytes", testutil.ConvertConfigVariable(testConfigVarsHttp["monthly_limit_bytes"])),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "config.default_cache_duration", testutil.ConvertConfigVariable(testConfigVarsHttp["default_cache_duration"])),

					// Cache Config Checks inside Data Source
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "config.cache_config.query_string_vary_enabled", testutil.ConvertConfigVariable(testConfigVarsHttp["query_string_vary_enabled"])),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "config.cache_config.cache_key_headers.#", "1"),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "config.cache_config.cache_key_headers.0", testutil.ConvertConfigVariable(testConfigVarsHttp["cache_key_headers"], 0)),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "config.cache_config.query_string_vary_parameters.#", "2"),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "config.cache_config.query_string_vary_parameters.0", testutil.ConvertConfigVariable(testConfigVarsHttp["query_string_vary_parameters"], 0)),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "config.cache_config.query_string_vary_parameters.1", testutil.ConvertConfigVariable(testConfigVarsHttp["query_string_vary_parameters"], 1)),

					// WAF Checks inside Data Source
					testutil.CheckObjectAttr("data.stackit_cdn_distribution.distribution", "config.waf", testConfigVarsHttp["waf"]),

					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "project_id", testutil.ProjectId),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "status", "ACTIVE"),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "config.redirects.rules.#", "1"),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "config.redirects.rules.0.target_url", testutil.ConvertConfigVariable(testConfigVarsHttp["redirect_target_url"])),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "config.redirects.rules.0.status_code", testutil.ConvertConfigVariable(testConfigVarsHttp["redirect_status_code"])),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "config.redirects.rules.0.description", testutil.ConvertConfigVariable(testConfigVarsHttp["redirect_rule_description"])),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "config.redirects.rules.0.enabled", testutil.ConvertConfigVariable(testConfigVarsHttp["redirect_rule_enabled"])),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "config.redirects.rules.0.rule_match_condition", testutil.ConvertConfigVariable(testConfigVarsHttp["redirect_rule_match_condition"])),
					testutil.CheckListAttr("data.stackit_cdn_distribution.distribution", "config.redirects.rules.0.matchers.0.values", testConfigVarsHttp["redirect_matcher_values"]),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.distribution", "config.redirects.rules.0.matchers.0.value_match_condition", testutil.ConvertConfigVariable(testConfigVarsHttp["redirect_matcher_condition"])),

					// LogSink Data Source
					// Security Check: Secrets should NOT be in Data Source
					resource.TestCheckNoResourceAttr("data.stackit_cdn_distribution.distribution", "config.log_sink.credentials.type"),
					resource.TestCheckNoResourceAttr("data.stackit_cdn_distribution.distribution", "config.log_sink.credentials.token"),
					resource.TestCheckNoResourceAttr("data.stackit_cdn_distribution.distribution", "config.log_sink.credentials.username"),
					resource.TestCheckNoResourceAttr("data.stackit_cdn_distribution.distribution", "config.log_sink.credentials.password"),

					resource.TestCheckResourceAttr("data.stackit_cdn_custom_domain.custom_domain", "status", "ACTIVE"),
					resource.TestCheckResourceAttr("data.stackit_cdn_custom_domain.custom_domain", "name", fullDomainNameHttp),
					resource.TestCheckResourceAttr("data.stackit_cdn_custom_domain.custom_domain", "certificate.version", "1"),
					resource.TestCheckResourceAttr("data.stackit_cdn_custom_domain.custom_domain", "certificate.skip_dns_check", "true"),
					resource.TestCheckResourceAttrPair("stackit_cdn_distribution.distribution", "distribution_id", "stackit_cdn_custom_domain.custom_domain", "distribution_id"),
				),
			},
			// Update
			{
				Config:          testutil.NewConfigBuilder().EnableBetaResources(true).BuildProviderConfig() + "\n" + resourceHttpFull,
				ConfigVariables: configVarsHttpUpdated(),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("stackit_cdn_distribution.distribution", "distribution_id"),
					resource.TestCheckResourceAttrSet("stackit_cdn_distribution.distribution", "created_at"),
					resource.TestCheckResourceAttrSet("stackit_cdn_distribution.distribution", "updated_at"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "domains.#", "2"),
					resource.TestCheckResourceAttrSet("stackit_cdn_distribution.distribution", "domains.0.name"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "domains.1.name", fullDomainNameHttp),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "domains.0.status", "ACTIVE"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "domains.1.status", "ACTIVE"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "domains.0.type", "managed"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "domains.1.type", "custom"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.regions.#", "3"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.regions.0", "EU"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.regions.1", "US"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.regions.2", "ASIA"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.blocked_countries.#", "1"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.blocked_countries.0", "CU"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.blocked_ips.#", "2"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.blocked_ips.0", "1.1.1.1"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.blocked_ips.1", "2.2.2.2"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.optimizer.enabled", testutil.ConvertConfigVariable(testConfigVarsHttp["optimizer"])),

					// TLS Configuration
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.tls.enable_tls_10", testutil.ConvertConfigVariable(configVarsHttpUpdated()["tls_enable_tls_10"])),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.tls.enable_tls_11", testutil.ConvertConfigVariable(configVarsHttpUpdated()["tls_enable_tls_11"])),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.forward_host_header", testutil.ConvertConfigVariable(configVarsHttpUpdated()["forward_host_header"])),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.strip_response_cookies", testutil.ConvertConfigVariable(configVarsHttpUpdated()["strip_response_cookies"])),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.monthly_limit_bytes", testutil.ConvertConfigVariable(configVarsHttpUpdated()["monthly_limit_bytes"])),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.default_cache_duration", testutil.ConvertConfigVariable(configVarsHttpUpdated()["default_cache_duration"])),

					// Cache Config Checks
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.cache_config.query_string_vary_enabled", testutil.ConvertConfigVariable(configVarsHttpUpdated()["query_string_vary_enabled"])),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.cache_config.cache_key_headers.#", "1"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.cache_config.cache_key_headers.0", testutil.ConvertConfigVariable(configVarsHttpUpdated()["cache_key_headers"], 0)),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.cache_config.query_string_vary_parameters.#", "2"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.cache_config.query_string_vary_parameters.0", testutil.ConvertConfigVariable(configVarsHttpUpdated()["query_string_vary_parameters"], 0)),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.cache_config.query_string_vary_parameters.1", testutil.ConvertConfigVariable(configVarsHttpUpdated()["query_string_vary_parameters"], 1)),

					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.log_sink.type", testutil.ConvertConfigVariable(configVarsHttpUpdated()["log_sink_type"])),

					// Checking WAF Mutated Configurations
					testutil.CheckObjectAttr("stackit_cdn_distribution.distribution", "config.waf", configVarsHttpUpdated()["waf"]),

					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "project_id", testutil.ProjectId),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "status", "ACTIVE"),
					resource.TestCheckResourceAttr(
						"stackit_cdn_distribution.distribution",
						fmt.Sprintf("config.backend.origin_request_headers.%s", testutil.ConvertConfigVariable(testConfigVarsHttp["origin_request_headers_name"])),
						testutil.ConvertConfigVariable(testConfigVarsHttp["origin_request_headers_value"]),
					),
					testutil.CheckListAttr(
						"stackit_cdn_distribution.distribution",
						fmt.Sprintf("config.backend.geofencing.%s", testutil.ConvertConfigVariable(testConfigVarsHttp["backend_origin_url"])),
						testConfigVarsHttp["geofencing_list"],
					),

					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.redirects.rules.#", "1"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.redirects.rules.0.target_url", testutil.ConvertConfigVariable(configVarsHttpUpdated()["redirect_target_url"])),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.redirects.rules.0.status_code", testutil.ConvertConfigVariable(testConfigVarsHttp["redirect_status_code"])),

					resource.TestCheckResourceAttr("stackit_cdn_custom_domain.custom_domain", "status", "ACTIVE"),
					resource.TestCheckResourceAttr("stackit_cdn_custom_domain.custom_domain", "name", fullDomainNameHttp),
					resource.TestCheckResourceAttr("stackit_cdn_custom_domain.custom_domain", "certificate.version", "1"),
					resource.TestCheckResourceAttr("stackit_cdn_custom_domain.custom_domain", "certificate.skip_dns_check", "true"),
					resource.TestCheckResourceAttrPair("stackit_cdn_distribution.distribution", "distribution_id", "stackit_cdn_custom_domain.custom_domain", "distribution_id"),
					resource.TestCheckResourceAttrPair("stackit_cdn_distribution.distribution", "project_id", "stackit_cdn_custom_domain.custom_domain", "project_id"),
				),
			},
		},
	})
}

func TestAccCDNDistributionBucket(t *testing.T) {
	testutil.PrintMetadata(t, testutil.AccTestMetadata{
		ProductId: productId,
	})

	expectedBucketUrl := fmt.Sprintf("https://%s.object.storage.eu01.onstackit.cloud", bucketName)
	expectedBucketUrlUpdated := fmt.Sprintf("https://%s.object.storage.eu01.onstackit.cloud", bucketNameUpdated)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testutil.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCDNDistributionDestroy,
		Steps: []resource.TestStep{
			// Distribution Create
			{
				Config:          testutil.NewConfigBuilder().EnableBetaResources(true).BuildProviderConfig() + "\n" + resourceBucket,
				ConfigVariables: testConfigVarsBucket,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("stackit_cdn_distribution.distribution", "distribution_id"),
					resource.TestCheckResourceAttrSet("stackit_cdn_distribution.distribution", "created_at"),
					resource.TestCheckResourceAttrSet("stackit_cdn_distribution.distribution", "updated_at"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "domains.#", "1"),
					resource.TestCheckResourceAttrSet("stackit_cdn_distribution.distribution", "domains.0.name"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "domains.0.type", "managed"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "domains.0.status", "ACTIVE"),
					testutil.CheckListAttr("stackit_cdn_distribution.distribution", "config.regions", testConfigVarsBucket["regions"]),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.optimizer.enabled", testutil.ConvertConfigVariable(testConfigVarsBucket["optimizer"])),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "project_id", testutil.ProjectId),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "status", "ACTIVE"),

					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.backend.type", testutil.ConvertConfigVariable(testConfigVarsBucket["backend_bucket_type"])),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.backend.bucket_url", expectedBucketUrl),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.backend.region", testutil.ConvertConfigVariable(testConfigVarsBucket["region"])),

					// CRITICAL: Verify that the CDN keys match the Object Storage keys
					// We use AttrPair because the values are generated dynamically on the server side
					resource.TestCheckResourceAttrPair(
						"stackit_cdn_distribution.distribution", "config.backend.credentials.access_key_id",
						"stackit_objectstorage_credential.creds", "access_key",
					),
					resource.TestCheckResourceAttrPair(
						"stackit_cdn_distribution.distribution", "config.backend.credentials.secret_access_key",
						"stackit_objectstorage_credential.creds", "secret_access_key",
					),
				),
			},
			// Import
			{
				ResourceName:    "stackit_cdn_distribution.distribution",
				ConfigVariables: testConfigVarsBucket,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					r, ok := s.RootModule().Resources["stackit_cdn_distribution.distribution"]
					if !ok {
						return "", fmt.Errorf("couldn't find resource stackit_cdn_distribution.distribution")
					}

					distributionId, ok := r.Primary.Attributes["distribution_id"]
					if !ok {
						return "", fmt.Errorf("couldn't find attribute distribution_id")
					}

					return fmt.Sprintf("%s,%s", testutil.ProjectId, distributionId), nil
				},
				ImportState:       true,
				ImportStateVerify: true,
				// We MUST ignore credentials on import verification
				// 1. API doesn't return them (security).
				// 2. State has them (from resource creation).
				ImportStateVerifyIgnore: []string{
					"config.backend.credentials",
				},
			},
			// Data Source
			{
				Config:          testutil.NewConfigBuilder().EnableBetaResources(true).BuildProviderConfig() + "\n" + resourceBucket,
				ConfigVariables: testConfigVarsBucket,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.stackit_cdn_distribution.bucket_ds", "distribution_id"),
					resource.TestCheckResourceAttrSet("data.stackit_cdn_distribution.bucket_ds", "created_at"),
					resource.TestCheckResourceAttrSet("data.stackit_cdn_distribution.bucket_ds", "updated_at"),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.bucket_ds", "domains.#", "1"),
					resource.TestCheckResourceAttrSet("data.stackit_cdn_distribution.bucket_ds", "domains.0.name"),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.bucket_ds", "domains.0.status", "ACTIVE"),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.bucket_ds", "domains.0.type", "managed"),
					testutil.CheckListAttr("data.stackit_cdn_distribution.bucket_ds", "config.regions", testConfigVarsBucket["regions"]),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.bucket_ds", "config.optimizer.enabled", testutil.ConvertConfigVariable(testConfigVarsBucket["optimizer"])),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.bucket_ds", "project_id", testutil.ProjectId),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.bucket_ds", "status", "ACTIVE"),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.bucket_ds", "config.backend.type", testutil.ConvertConfigVariable(testConfigVarsBucket["backend_bucket_type"])),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.bucket_ds", "config.backend.bucket_url", expectedBucketUrl),
					resource.TestCheckResourceAttr("data.stackit_cdn_distribution.bucket_ds", "config.backend.region", testutil.ConvertConfigVariable(testConfigVarsBucket["region"])),

					// Security Check: Secrets should NOT be in Data Source
					resource.TestCheckNoResourceAttr("data.stackit_cdn_distribution.bucket_ds", "config.backend.credentials.access_key_id"),
					resource.TestCheckNoResourceAttr("data.stackit_cdn_distribution.bucket_ds", "config.backend.credentials.secret_access_key"),
				),
			},
			// Update
			{
				Config:          testutil.NewConfigBuilder().EnableBetaResources(true).BuildProviderConfig() + "\n" + resourceBucket,
				ConfigVariables: configVarsBucketUpdated(),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "status", "ACTIVE"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.backend.bucket_url", expectedBucketUrlUpdated),

					// Verify that keys have been updated to the new credentials
					resource.TestCheckResourceAttrPair(
						"stackit_cdn_distribution.distribution", "config.backend.credentials.access_key_id",
						"stackit_objectstorage_credential.creds", "access_key",
					),
					resource.TestCheckResourceAttrPair(
						"stackit_cdn_distribution.distribution", "config.backend.credentials.secret_access_key",
						"stackit_objectstorage_credential.creds", "secret_access_key",
					),
				),
			},
			// Bug Fix Verification: Omitted Field Handling
			//
			// This step verifies that omitting 'blocked_countries' from the Terraform configuration
			// (by setting the pointer to nil) does not cause an "inconsistent result" error.
			//
			// Previously, omitting the field resulted in a 'null' config, but the API returned an
			// empty list '[]', causing a state mismatch. The 'Default' modifier in the schema now
			// ensures the missing config is treated as an empty list, matching the API response.
			{
				Config:          testutil.NewConfigBuilder().EnableBetaResources(true).BuildProviderConfig() + "\n" + resourceBucket,
				ConfigVariables: configVarsBucketUpdated(),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.blocked_countries.#", "0"),
				),
			},
		},
	})
}

func testAccCheckCDNDistributionDestroy(s *terraform.State) error {
	ctx := context.Background()

	client, err := cdnSdk.NewAPIClient(testutil.NewConfigBuilder().BuildClientOptions(testutil.CdnCustomEndpoint, false)...)
	if err != nil {
		return fmt.Errorf("creating client: %w", err)
	}

	distributionsToDestroy := []string{}
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "stackit_cdn_distribution" {
			continue
		}
		// terraform ID: "[project_id],[distribution_id]"
		splitId := strings.Split(rs.Primary.ID, core.Separator)
		if len(splitId) > 1 {
			distributionId := strings.Split(rs.Primary.ID, core.Separator)[1]
			distributionsToDestroy = append(distributionsToDestroy, distributionId)
		}
	}

	for _, dist := range distributionsToDestroy {
		_, err := client.DefaultAPI.DeleteDistribution(ctx, testutil.ProjectId, dist).Execute()
		if err != nil {
			return fmt.Errorf("destroying CDN distribution %s during CheckDestroy: %w", dist, err)
		}

		_, err = wait.DeleteDistributionWaitHandler(ctx, client.DefaultAPI, testutil.ProjectId, dist).WaitWithContext(ctx)
		if err != nil {
			return fmt.Errorf("destroying CDN distribution %s during CheckDestroy: waiting for deletion %w", dist, err)
		}
	}

	return nil
}

const (
	recordCheckInterval time.Duration = 3 * time.Second
	recordCheckAttempts               = 100 // wait up to 5 minutes for record to become available (normally takes less than 2 minutes)
)

func blockUntilDomainResolves(domain string) (net.IP, error) {
	// Create a custom resolver that bypasses the local system DNS settings/cache
	// and queries Google DNS (8.8.8.8) directly.
	r := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			d := net.Dialer{
				Timeout: time.Second * time.Duration(10),
			}
			// Force query to Google DNS
			return d.DialContext(ctx, network, "8.8.8.8:53")
		},
	}

	// wait until it becomes ready
	isReady := func() (net.IP, error) {
		// Use a context for the individual query timeout
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		ips, err := r.LookupIP(ctx, "ip", domain)
		if err != nil {
			return nil, fmt.Errorf("error looking up IP for domain %s: %w", domain, err)
		}

		for _, ip := range ips {
			if ip.String() != "<nil>" {
				return ip, nil
			}
		}

		return nil, fmt.Errorf("no IP for domain: %v", domain)
	}

	return retry(recordCheckAttempts, recordCheckInterval, isReady)
}

func retry[T any](attempts int, sleep time.Duration, f func() (T, error)) (T, error) {
	var (
		zero     T
		errOuter error
	)
	for range attempts {
		dist, err := f()
		if err == nil {
			return dist, nil
		}

		errOuter = err

		time.Sleep(sleep)
	}

	return zero, fmt.Errorf("retry timed out, last error: %w", errOuter)
}

func TestAccCDNDistributionLogSinkWriteOnlyRotation(t *testing.T) {
	testutil.PrintMetadata(t, testutil.AccTestMetadata{
		ProductId: productId,
	})

	woTestName := "acc-wo" + acctest.RandStringFromCharSet(3, acctest.CharSetAlpha)

	baseVars := config.Variables{
		"project_id":         config.StringVariable(testutil.ProjectId),
		"backend_http_type":  config.StringVariable("http"),
		"backend_origin_url": config.StringVariable("https://test-backend-1.cdn-dev.runs.onstackit.cloud"),
		"regions":            config.ListVariable(config.StringVariable("EU")),
		"logs_display_name":  config.StringVariable(woTestName),
		"token_wo_version":   config.IntegerVariable(1),
	}

	bumpedVars := maps.Clone(baseVars)
	bumpedVars["token_wo_version"] = config.IntegerVariable(2)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testutil.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCDNDistributionDestroy,
		Steps: []resource.TestStep{
			// Step 1: Create distribution with token_wo and token_wo_version = 1
			{
				Config:          testutil.NewConfigBuilder().EnableBetaResources(true).BuildProviderConfig() + "\n" + resourceHttpLogSinkWo,
				ConfigVariables: baseVars,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("stackit_cdn_distribution.distribution", "distribution_id"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "status", "ACTIVE"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.log_sink.type", "otlp"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.log_sink.credentials.type", "bearer"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.log_sink.credentials.token_wo_version", "1"),
					// Write-only field must NEVER be stored in state
					resource.TestCheckNoResourceAttr("stackit_cdn_distribution.distribution", "config.log_sink.credentials.token_wo"),
					resource.TestCheckNoResourceAttr("stackit_cdn_distribution.distribution", "config.log_sink.credentials.token"),
				),
			},
			// Step 2: Bump token_wo_version to 2 (triggers update)
			{
				Config:          testutil.NewConfigBuilder().EnableBetaResources(true).BuildProviderConfig() + "\n" + resourceHttpLogSinkWo,
				ConfigVariables: bumpedVars,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "status", "ACTIVE"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.distribution", "config.log_sink.credentials.token_wo_version", "2"),
					resource.TestCheckNoResourceAttr("stackit_cdn_distribution.distribution", "config.log_sink.credentials.token_wo"),
				),
			},
		},
	})
}

func TestAccCDNWafCustomRule(t *testing.T) {
	testutil.PrintMetadata(t, testutil.AccTestMetadata{
		ProductId: productId,
	})

	ruleSuffix := acctest.RandStringFromCharSet(6, acctest.CharSetAlphaNum)
	ruleNameInitial := "AccWafRule" + ruleSuffix
	ruleNameUpdated := "AccWafRuleUpd" + ruleSuffix

	initialVars := config.Variables{
		"project_id":       config.StringVariable(testutil.ProjectId),
		"rule_name":        config.StringVariable(ruleNameInitial),
		"rule_description": config.StringVariable("Acceptance test custom WAF rule"),
		"rule_conditions": config.ListVariable(
			config.ObjectVariable(map[string]config.Variable{
				"variable": config.ObjectVariable(map[string]config.Variable{
					"simple": config.StringVariable("REQUEST_URI"),
				}),
				"operator": config.StringVariable("BEGINS_WITH"),
				"value":    config.StringVariable("/admin"),
			}),
			config.ObjectVariable(map[string]config.Variable{
				"variable": config.ObjectVariable(map[string]config.Variable{
					"request_header": config.ObjectVariable(map[string]config.Variable{
						"predefined": config.StringVariable("USER_AGENT"),
					}),
				}),
				"operator": config.StringVariable("CONTAINS"),
				"value":    config.StringVariable("badbot"),
			}),
			config.ObjectVariable(map[string]config.Variable{
				"variable": config.ObjectVariable(map[string]config.Variable{
					"request_header": config.ObjectVariable(map[string]config.Variable{
						"custom": config.StringVariable("X-Acc-Header"),
					}),
				}),
				"operator": config.StringVariable("EQUALS"),
				"value":    config.StringVariable("blocked"),
			}),
		),
		"rule_transformations": config.ListVariable(
			config.StringVariable("URL_DECODE"),
			config.StringVariable("LOWERCASE"),
		),
	}

	updatedVars := config.Variables{
		"project_id": config.StringVariable(testutil.ProjectId),
		"rule_name":  config.StringVariable(ruleNameUpdated),
		"rule_conditions": config.ListVariable(
			config.ObjectVariable(map[string]config.Variable{
				"variable": config.ObjectVariable(map[string]config.Variable{
					"simple": config.StringVariable("REQUEST_URI"),
				}),
				"operator": config.StringVariable("REGEX"),
				"value":    config.StringVariable("^/internal/v[0-9]+$"),
			}),
			config.ObjectVariable(map[string]config.Variable{
				"variable": config.ObjectVariable(map[string]config.Variable{
					"simple": config.StringVariable("REMOTE_ADDR"),
				}),
				"operator": config.StringVariable("MATCH_IP"),
				"value":    config.StringVariable("192.0.2.42"),
			}),
		),
		"rule_transformations": config.ListVariable(),
	}

	attachVars := func(mode string) config.Variables {
		v := maps.Clone(updatedVars)
		v["backend_origin_url"] = config.StringVariable("https://test-backend-1.cdn-dev.runs.onstackit.cloud")
		v["attach_mode"] = config.StringVariable(mode)

		return v
	}

	providerConfig := testutil.NewConfigBuilder().EnableBetaResources(true).BuildProviderConfig()

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testutil.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCDNWafCustomRuleDestroy,
		Steps: []resource.TestStep{
			// Create custom rule and read via data source.
			{
				Config:          providerConfig + "\n" + resourceWafCustomRule,
				ConfigVariables: initialVars,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("stackit_cdn_waf_custom_rule.custom_rule", "id"),
					resource.TestCheckResourceAttrSet("stackit_cdn_waf_custom_rule.custom_rule", "rule_id"),
					resource.TestCheckResourceAttrSet("stackit_cdn_waf_custom_rule.custom_rule", "created_at"),
					resource.TestCheckResourceAttrSet("stackit_cdn_waf_custom_rule.custom_rule", "updated_at"),
					resource.TestCheckResourceAttr("stackit_cdn_waf_custom_rule.custom_rule", "project_id", testutil.ProjectId),
					resource.TestCheckResourceAttr("stackit_cdn_waf_custom_rule.custom_rule", "name", ruleNameInitial),
					resource.TestCheckResourceAttr("stackit_cdn_waf_custom_rule.custom_rule", "description", "Acceptance test custom WAF rule"),
					resource.TestCheckResourceAttr("stackit_cdn_waf_custom_rule.custom_rule", "conditions.#", "3"),
					resource.TestCheckResourceAttr("stackit_cdn_waf_custom_rule.custom_rule", "conditions.0.variable.simple", "REQUEST_URI"),
					resource.TestCheckResourceAttr("stackit_cdn_waf_custom_rule.custom_rule", "conditions.0.operator", "BEGINS_WITH"),
					resource.TestCheckResourceAttr("stackit_cdn_waf_custom_rule.custom_rule", "conditions.0.value", "/admin"),
					resource.TestCheckResourceAttr("stackit_cdn_waf_custom_rule.custom_rule", "conditions.1.variable.request_header.predefined", "USER_AGENT"),
					resource.TestCheckResourceAttr("stackit_cdn_waf_custom_rule.custom_rule", "conditions.2.variable.request_header.custom", "X-Acc-Header"),
					resource.TestCheckResourceAttr("stackit_cdn_waf_custom_rule.custom_rule", "transformations.#", "2"),
					resource.TestCheckResourceAttr("stackit_cdn_waf_custom_rule.custom_rule", "transformations.0", "URL_DECODE"),
					resource.TestCheckResourceAttr("stackit_cdn_waf_custom_rule.custom_rule", "transformations.1", "LOWERCASE"),

					// Data source checks.
					resource.TestCheckResourceAttrPair("data.stackit_cdn_waf_custom_rule.custom_rule", "rule_id", "stackit_cdn_waf_custom_rule.custom_rule", "rule_id"),
					resource.TestCheckResourceAttr("data.stackit_cdn_waf_custom_rule.custom_rule", "name", ruleNameInitial),
					resource.TestCheckResourceAttr("data.stackit_cdn_waf_custom_rule.custom_rule", "description", "Acceptance test custom WAF rule"),
					resource.TestCheckResourceAttr("data.stackit_cdn_waf_custom_rule.custom_rule", "conditions.#", "3"),
					resource.TestCheckResourceAttr("data.stackit_cdn_waf_custom_rule.custom_rule", "transformations.#", "2"),
				),
			},
			// Import custom rule by project_id,rule_id.
			{
				ResourceName:    "stackit_cdn_waf_custom_rule.custom_rule",
				ConfigVariables: initialVars,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					r, ok := s.RootModule().Resources["stackit_cdn_waf_custom_rule.custom_rule"]
					if !ok {
						return "", fmt.Errorf("couldn't find resource stackit_cdn_waf_custom_rule.custom_rule")
					}

					ruleID, ok := r.Primary.Attributes["rule_id"]
					if !ok {
						return "", fmt.Errorf("couldn't find attribute rule_id")
					}

					return fmt.Sprintf("%s,%s", testutil.ProjectId, ruleID), nil
				},
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update name and conditions, clear description and transformations.
			{
				Config:          providerConfig + "\n" + resourceWafCustomRule,
				ConfigVariables: updatedVars,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("stackit_cdn_waf_custom_rule.custom_rule", "name", ruleNameUpdated),
					resource.TestCheckNoResourceAttr("stackit_cdn_waf_custom_rule.custom_rule", "description"),
					resource.TestCheckResourceAttr("stackit_cdn_waf_custom_rule.custom_rule", "conditions.#", "2"),
					resource.TestCheckResourceAttr("stackit_cdn_waf_custom_rule.custom_rule", "conditions.0.operator", "REGEX"),
					resource.TestCheckResourceAttr("stackit_cdn_waf_custom_rule.custom_rule", "conditions.0.value", "^/internal/v[0-9]+$"),
					resource.TestCheckResourceAttr("stackit_cdn_waf_custom_rule.custom_rule", "conditions.1.operator", "MATCH_IP"),
					resource.TestCheckResourceAttr("stackit_cdn_waf_custom_rule.custom_rule", "conditions.1.value", "192.0.2.42"),
					resource.TestCheckResourceAttr("stackit_cdn_waf_custom_rule.custom_rule", "transformations.#", "0"),
					resource.TestCheckResourceAttr("data.stackit_cdn_waf_custom_rule.custom_rule", "name", ruleNameUpdated),
					resource.TestCheckNoResourceAttr("data.stackit_cdn_waf_custom_rule.custom_rule", "description"),
					resource.TestCheckResourceAttr("data.stackit_cdn_waf_custom_rule.custom_rule", "transformations.#", "0"),
				),
			},
			// Attach custom rule to a PREMIUM distribution in blocking mode.
			{
				Config:          providerConfig + "\n" + resourceWafCustomRuleFull,
				ConfigVariables: attachVars("enabled"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("stackit_cdn_distribution.waf_distribution", "status", "ACTIVE"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.waf_distribution", "config.waf.type", "PREMIUM"),
					resource.TestCheckTypeSetElemAttrPair(
						"stackit_cdn_distribution.waf_distribution", "config.waf.enabled_rule_ids.*",
						"stackit_cdn_waf_custom_rule.custom_rule", "rule_id",
					),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.waf_distribution", "config.waf.log_only_rule_ids.#", "0"),
				),
			},
			// Switch attached custom rule to log only mode.
			{
				Config:          providerConfig + "\n" + resourceWafCustomRuleFull,
				ConfigVariables: attachVars("log_only"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("stackit_cdn_distribution.waf_distribution", "status", "ACTIVE"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.waf_distribution", "config.waf.enabled_rule_ids.#", "0"),
					resource.TestCheckTypeSetElemAttrPair(
						"stackit_cdn_distribution.waf_distribution", "config.waf.log_only_rule_ids.*",
						"stackit_cdn_waf_custom_rule.custom_rule", "rule_id",
					),
				),
			},
			// Detach custom rule from distribution before destroy.
			{
				Config:          providerConfig + "\n" + resourceWafCustomRuleFull,
				ConfigVariables: attachVars("detached"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("stackit_cdn_distribution.waf_distribution", "status", "ACTIVE"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.waf_distribution", "config.waf.enabled_rule_ids.#", "0"),
					resource.TestCheckResourceAttr("stackit_cdn_distribution.waf_distribution", "config.waf.log_only_rule_ids.#", "0"),
				),
			},
		},
	})
}

func testAccCheckCDNWafCustomRuleDestroy(s *terraform.State) error {
	ctx := context.Background()

	client, err := cdnSdk.NewAPIClient(testutil.NewConfigBuilder().BuildClientOptions(testutil.CdnCustomEndpoint, false)...)
	if err != nil {
		return fmt.Errorf("creating client: %w", err)
	}

	if err := testAccCheckCDNDistributionDestroy(s); err != nil {
		return err
	}

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "stackit_cdn_waf_custom_rule" {
			continue
		}

		splitID := strings.Split(rs.Primary.ID, core.Separator)
		if len(splitID) != 2 {
			continue
		}

		ruleID := splitID[1]

		_, err := client.DefaultAPI.DeleteWafCustomRule(ctx, testutil.ProjectId, ruleID).Execute()
		if err != nil {
			var oapiErr *oapierror.GenericOpenAPIError
			if errors.As(err, &oapiErr) && oapiErr.StatusCode == http.StatusNotFound {
				continue
			}

			return fmt.Errorf("destroying CDN WAF custom rule %s during CheckDestroy: %w", ruleID, err)
		}
	}

	return nil
}
