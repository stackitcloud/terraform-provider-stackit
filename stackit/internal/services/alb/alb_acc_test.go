package alb_test

import (
	"context"
	_ "embed"
	"fmt"
	"maps"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stackitcloud/stackit-sdk-go/core/utils"
	"github.com/stackitcloud/stackit-sdk-go/services/alb/v2api/wait"

	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/core"

	albSdk "github.com/stackitcloud/stackit-sdk-go/services/alb/v2api"

	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/testutil"
)

const (
	// API identifier for RRWG
	productId = "alb"
)

//go:embed testfiles/resource-min.tf
var resourceMinConfig string

//go:embed testfiles/resource-max.tf
var resourceMaxConfig string

var testConfigVarsMin = config.Variables{
	"project_id":        config.StringVariable(testutil.ProjectId),
	"loadbalancer_name": config.StringVariable(fmt.Sprintf("tf-acc-l%s", acctest.RandStringFromCharSet(7, acctest.CharSetAlphaNum))),
	"network_role":      config.StringVariable("ROLE_LISTENERS_AND_TARGETS"),
	"network_name":      config.StringVariable(fmt.Sprintf("tf-acc-n%s", acctest.RandStringFromCharSet(7, acctest.CharSetAlphaNum))),
	"plan_id":           config.StringVariable("p10"),
	"listener_name":     config.StringVariable("my-listener"),
	"listener_port":     config.StringVariable("5432"),
	"host":              config.StringVariable("*"),
	"protocol_http":     config.StringVariable("PROTOCOL_HTTP"),
	"target_pool_name":  config.StringVariable("my-target-pool"),
	"target_pool_port":  config.StringVariable("5432"),
	"ephemeral_address": config.BoolVariable(true),
}

var testConfigVarsMax = config.Variables{
	"project_id":                        config.StringVariable(testutil.ProjectId),
	"region":                            config.StringVariable(testutil.Region),
	"loadbalancer_name":                 config.StringVariable(fmt.Sprintf("tf-acc-l%s", acctest.RandStringFromCharSet(7, acctest.CharSetAlphaNum))),
	"labels_key_1":                      config.StringVariable("key1"),
	"labels_value_1":                    config.StringVariable("value1"),
	"labels_key_2":                      config.StringVariable("key2"),
	"labels_value_2":                    config.StringVariable("value2"),
	"plan_id":                           config.StringVariable("p10"),
	"protocol_http":                     config.StringVariable("PROTOCOL_HTTP"),
	"disable_security_group_assignment": config.BoolVariable(true),
	"listener_port_1":                   config.StringVariable("445"),
	"listener_port_4":                   config.StringVariable("80"),
	"tls_config_enabled":                config.BoolVariable(true),
	"tls_config_skip":                   config.BoolVariable(false),
	"tls_config_custom_ca":              config.StringVariable("-----BEGIN CERTIFICATE-----\nMIIDCzCCAfOgAwIBAgIUTyPsTWC9ly7o+wNFYm0uu1+P8IEwDQYJKoZIhvcNAQEL\nBQAwFTETMBEGA1UEAwwKTXlDdXN0b21DQTAeFw0yNTAyMTkxOTI0MjBaFw0yNjAy\nMTkxOTI0MjBaMBUxEzARBgNVBAMMCk15Q3VzdG9tQ0EwggEiMA0GCSqGSIb3DQEB\nAQUAA4IBDwAwggEKAoIBAQCQMEYKbiNxU37fEwBOxkvCshBR+0MwxwLW8Mi3/pvo\nn3huxjcm7EaKW9r7kIaoHXbTS1tnO6rHAHKBDxzuoYD7C2SMSiLxddquNRvpkLaP\n8qAXneQY2VP7LzsAgsC04PKG0YC1NgF5sJGsiWIRGIm+csYLnPMnwaAGx4IvY6mH\nAmM64b6QRCg36LK+P6N9KTvSQLvvmFdkA2sDToCmN/Amp6xNDFq+aQGLwdQQqHDP\nTaUqPmEyiFHKvFUaFMNQVk8B1Om8ASo69m8U3Eat4ZOVW1titE393QkOdA6ZypMC\nrJJpeNNLLJq3mIOWOd7GEyAvjUfmJwGhqEFS7lMG67hnAgMBAAGjUzBRMB0GA1Ud\nDgQWBBSk/IM5jaOAJL3/Knyq3cVva04YZDAfBgNVHSMEGDAWgBSk/IM5jaOAJL3/\nKnyq3cVva04YZDAPBgNVHRMBAf8EBTADAQH/MA0GCSqGSIb3DQEBCwUAA4IBAQBe\nZ/mE8rNIbNbHQep/VppshaZUzgdy4nsmh0wvxMuHIQP0KHrxLCkhOn7A9fu4mY/P\nQ+8QqlnjTsM4cqiuFcd5V1Nk9VF/e5X3HXCDHh/jBFw+O5TGVAR/7DBw31lYv/Lt\nHakkjQCdawuvH3osO/UkElM/i2KC+iYBavTenm97AR7WGgW15/MIqxNaYE+nJth/\ndcVD0b5qSuYQaEmZ3CzMUi188R+go5ozCf2cOaa+3/LEYAaI3vKiSE8KTsshyoKm\nO6YZqrVxQCWCDTOsd28k7lHt8wJ+jzYcjCu60DUpg1ZpY+ZnmrE8vPPDb/zXhBn6\n/llXTWOUjmuTKnGsIDP5\n-----END CERTIFICATE-----"),
	"web_socket":                        config.BoolVariable(true),
	"query_parameters": config.ListVariable(
		config.ObjectVariable(map[string]config.Variable{
			"name":        config.StringVariable("a"),
			"exact_match": config.StringVariable("b"),
		}),
		config.ObjectVariable(map[string]config.Variable{
			"name":        config.StringVariable("c"),
			"exact_match": config.StringVariable("d"),
		}),
	),
	"headers": config.ListVariable(
		config.ObjectVariable(map[string]config.Variable{
			"name":        config.StringVariable("1"),
			"exact_match": config.StringVariable("2"),
		}),
		config.ObjectVariable(map[string]config.Variable{
			"name":        config.StringVariable("3"),
			"exact_match": config.StringVariable("4"),
		}),
		// the third header intentionally omits exact_match (an optional field)
		config.ObjectVariable(map[string]config.Variable{
			"name": config.StringVariable("5"),
		}),
	),
	"host_1":                            config.StringVariable("*"),
	"host_3":                            config.StringVariable("www.example.org"),
	"host_4":                            config.StringVariable("www.*"),
	"path_prefix_1":                     config.StringVariable("/specific-path-1"),
	"path_prefix_2":                     config.StringVariable("/specific-path-2"),
	"path_prefix_3":                     config.StringVariable("/specific-path-3"),
	"path_prefix_4":                     config.StringVariable("/specific-path-4"),
	"listener_name_1":                   config.StringVariable("my-listener-1"),
	"listener_name_2":                   config.StringVariable("my-listener-2"),
	"network_name_listener":             config.StringVariable(fmt.Sprintf("tf-acc-l%s", acctest.RandStringFromCharSet(7, acctest.CharSetAlphaNum))),
	"network_name_targets":              config.StringVariable(fmt.Sprintf("tf-acc-t%s", acctest.RandStringFromCharSet(7, acctest.CharSetAlphaNum))),
	"network_role_listeners":            config.StringVariable("ROLE_LISTENERS"),
	"network_role_targets":              config.StringVariable("ROLE_TARGETS"),
	"target_pool_name_1":                config.StringVariable("my-target-pool-1"),
	"target_pool_name_2":                config.StringVariable("my-target-pool-2"),
	"target_pool_name_3":                config.StringVariable("my-target-pool-3"),
	"target_pool_name_4":                config.StringVariable("my-target-pool-4"),
	"target_pool_port_1":                config.StringVariable("443"),
	"target_pool_port_2":                config.StringVariable("1337"),
	"target_pool_port_3":                config.StringVariable("9001"),
	"target_pool_port_4":                config.StringVariable("1234"),
	"target_display_name":               config.StringVariable("example-target"),
	"ahc_alt_port":                      config.StringVariable("8080"),
	"ahc_interval":                      config.StringVariable("1s"),
	"ahc_interval_jitter":               config.StringVariable("0.010s"),
	"ahc_timeout":                       config.StringVariable("1s"),
	"ahc_healthy_threshold":             config.StringVariable("3"),
	"ahc_unhealthy_threshold":           config.StringVariable("5"),
	"ahc_http_ok_status_200":            config.StringVariable("200"),
	"ahc_http_ok_status_201":            config.StringVariable("201"),
	"ahc_http_path":                     config.StringVariable("/healthy"),
	"ahc_http_tls_enabled":              config.BoolVariable(true),
	"ahc_http_tls_skip":                 config.BoolVariable(false),
	"ahc_http_tls_custom_ca":            config.StringVariable("-----BEGIN CERTIFICATE-----\nMIIDCzCCAfOgAwIBAgIUTyPsTWC9ly7o+wNFYm0uu1+P8IEwDQYJKoZIhvcNAQEL\nBQAwFTETMBEGA1UEAwwKTXlDdXN0b21DQTAeFw0yNTAyMTkxOTI0MjBaFw0yNjAy\nMTkxOTI0MjBaMBUxEzARBgNVBAMMCk15Q3VzdG9tQ0EwggEiMA0GCSqGSIb3DQEB\nAQUAA4IBDwAwggEKAoIBAQCQMEYKbiNxU37fEwBOxkvCshBR+0MwxwLW8Mi3/pvo\nn3huxjcm7EaKW9r7kIaoHXbTS1tnO6rHAHKBDxzuoYD7C2SMSiLxddquNRvpkLaP\n8qAXneQY2VP7LzsAgsC04PKG0YC1NgF5sJGsiWIRGIm+csYLnPMnwaAGx4IvY6mH\nAmM64b6QRCg36LK+P6N9KTvSQLvvmFdkA2sDToCmN/Amp6xNDFq+aQGLwdQQqHDP\nTaUqPmEyiFHKvFUaFMNQVk8B1Om8ASo69m8U3Eat4ZOVW1titE393QkOdA6ZypMC\nrJJpeNNLLJq3mIOWOd7GEyAvjUfmJwGhqEFS7lMG67hnAgMBAAGjUzBRMB0GA1Ud\nDgQWBBSk/IM5jaOAJL3/Knyq3cVva04YZDAfBgNVHSMEGDAWgBSk/IM5jaOAJL3/\nKnyq3cVva04YZDAPBgNVHRMBAf8EBTADAQH/MA0GCSqGSIb3DQEBCwUAA4IBAQBe\nZ/mE8rNIbNbHQep/VppshaZUzgdy4nsmh0wvxMuHIQP0KHrxLCkhOn7A9fu4mY/P\nQ+8QqlnjTsM4cqiuFcd5V1Nk9VF/e5X3HXCDHh/jBFw+O5TGVAR/7DBw31lYv/Lt\nHakkjQCdawuvH3osO/UkElM/i2KC+iYBavTenm97AR7WGgW15/MIqxNaYE+nJth/\ndcVD0b5qSuYQaEmZ3CzMUi188R+go5ozCf2cOaa+3/LEYAaI3vKiSE8KTsshyoKm\nO6YZqrVxQCWCDTOsd28k7lHt8wJ+jzYcjCu60DUpg1ZpY+ZnmrE8vPPDb/zXhBn6\n/llXTWOUjmuTKnGsIDP5\n-----END CERTIFICATE-----"),
	"access_logs":                       config.BoolVariable(true),
	"ephemeral_address":                 config.BoolVariable(true),
	"private_network_only":              config.BoolVariable(false),
	"acl":                               config.StringVariable("192.168.0.0/24"),
	"observability_logs_push_url":       config.StringVariable("https://logs.observability.dummy.stackit.cloud"),
	"observability_metrics_push_url":    config.StringVariable("https://metrics.observability.dummy.stackit.cloud"),
	"observability_credential_name":     config.StringVariable(fmt.Sprintf("tf-acc-l%s", acctest.RandStringFromCharSet(7, acctest.CharSetAlphaNum))),
	"observability_credential_username": config.StringVariable("obs-cred-username"),
	"observability_credential_password": config.StringVariable("obs-cred-password"),
}

func configVarsMinUpdated() config.Variables {
	tempConfig := make(config.Variables, len(testConfigVarsMin))
	maps.Copy(tempConfig, testConfigVarsMin)
	tempConfig["listener_port"] = config.StringVariable("1234")
	tempConfig["host"] = config.StringVariable("www.example.com")
	tempConfig["target_pool_port"] = config.StringVariable("5431")

	return tempConfig
}

func configVarsMaxUpdated() config.Variables {
	tempConfig := make(config.Variables, len(testConfigVarsMax))
	maps.Copy(tempConfig, testConfigVarsMax)
	tempConfig["ephemeral_address"] = config.BoolVariable(false)
	tempConfig["access_logs"] = config.BoolVariable(false)
	tempConfig["web_socket"] = config.BoolVariable(false)
	tempConfig["query_parameters"] = config.ListVariable(
		config.ObjectVariable(map[string]config.Variable{
			"name":        config.StringVariable("e"),
			"exact_match": config.StringVariable("f"),
		}),
		config.ObjectVariable(map[string]config.Variable{
			"name":        config.StringVariable("g"),
			"exact_match": config.StringVariable("h"),
		}),
	)
	tempConfig["headers"] = config.ListVariable(
		config.ObjectVariable(map[string]config.Variable{
			"name":        config.StringVariable("6"),
			"exact_match": config.StringVariable("7"),
		}),
		config.ObjectVariable(map[string]config.Variable{
			"name":        config.StringVariable("8"),
			"exact_match": config.StringVariable("9"),
		}),
		config.ObjectVariable(map[string]config.Variable{
			"name": config.StringVariable("0"),
		}),
	)
	tempConfig["host_1"] = config.StringVariable("www.example.*")
	tempConfig["target_pool_port_1"] = config.StringVariable("444")
	tempConfig["ahc_http_ok_status_200"] = config.StringVariable("202")
	tempConfig["ahc_http_ok_status_201"] = config.StringVariable("203")
	tempConfig["ahc_timeout"] = config.StringVariable("5s")
	tempConfig["ahc_healthy_threshold"] = config.StringVariable("5")
	tempConfig["ahc_alt_port"] = config.StringVariable("8081")
	tempConfig["acl"] = config.StringVariable("10.11.10.8/24")

	return tempConfig
}

func TestAccALBResourceMin(t *testing.T) {
	testutil.PrintMetadata(t, testutil.AccTestMetadata{
		ProductId: productId,
	})

	resource.ParallelTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testutil.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckALBDestroy,
		Steps: []resource.TestStep{
			// Creation
			{
				ConfigVariables: testConfigVarsMin,
				Config:          testutil.NewConfigBuilder().BuildProviderConfig() + resourceMinConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					// Load balancer instance resource
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "project_id", testutil.ConvertConfigVariable(testConfigVarsMin["project_id"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "name", testutil.ConvertConfigVariable(testConfigVarsMin["loadbalancer_name"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "networks.0.role", testutil.ConvertConfigVariable(testConfigVarsMin["network_role"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "plan_id", testutil.ConvertConfigVariable(testConfigVarsMin["plan_id"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.name", testutil.ConvertConfigVariable(testConfigVarsMin["listener_name"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.port", testutil.ConvertConfigVariable(testConfigVarsMin["listener_port"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.0.host", testutil.ConvertConfigVariable(testConfigVarsMin["host"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.0.rules.0.target_pool", testutil.ConvertConfigVariable(testConfigVarsMin["target_pool_name"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.protocol", testutil.ConvertConfigVariable(testConfigVarsMin["protocol_http"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.name", testutil.ConvertConfigVariable(testConfigVarsMin["target_pool_name"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.target_port", testutil.ConvertConfigVariable(testConfigVarsMin["target_pool_port"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "options.ephemeral_address", testutil.ConvertConfigVariable(testConfigVarsMin["ephemeral_address"])),
					resource.TestCheckResourceAttrPair("stackit_application_load_balancer.loadbalancer", "networks.0.network_id", "stackit_network.network", "network_id"),
					resource.TestCheckResourceAttrPair("stackit_application_load_balancer.loadbalancer", "target_pools.0.targets.0.ip", "stackit_network_interface.network_interface", "ipv4"),
					resource.TestCheckResourceAttrSet("stackit_application_load_balancer.loadbalancer", "external_address"),
					resource.TestCheckResourceAttrSet("stackit_application_load_balancer.loadbalancer", "target_security_group.id"),
					resource.TestCheckResourceAttrSet("stackit_application_load_balancer.loadbalancer", "target_security_group.name"),
					resource.TestCheckResourceAttrSet("stackit_application_load_balancer.loadbalancer", "load_balancer_security_group.id"),
					resource.TestCheckResourceAttrSet("stackit_application_load_balancer.loadbalancer", "load_balancer_security_group.name"),
					resource.TestCheckResourceAttrSet("stackit_application_load_balancer.loadbalancer", "version"),
					resource.TestCheckNoResourceAttr("stackit_application_load_balancer.loadbalancer", "disable_security_group_assignment"),
					resource.TestCheckNoResourceAttr("stackit_application_load_balancer.loadbalancer", "labels"),
				),
			},
			// Data source
			{
				ConfigVariables: testConfigVarsMin,
				Config: fmt.Sprintf(`
						%s

						data "stackit_application_load_balancer" "loadbalancer" {
							project_id     = stackit_application_load_balancer.loadbalancer.project_id
							name    = stackit_application_load_balancer.loadbalancer.name
						}
						`,
					testutil.NewConfigBuilder().BuildProviderConfig()+resourceMinConfig,
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Load balancer instance
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "project_id", testutil.ConvertConfigVariable(testConfigVarsMin["project_id"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "name", testutil.ConvertConfigVariable(testConfigVarsMin["loadbalancer_name"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "networks.0.role", testutil.ConvertConfigVariable(testConfigVarsMin["network_role"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "plan_id", testutil.ConvertConfigVariable(testConfigVarsMin["plan_id"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "listeners.0.name", testutil.ConvertConfigVariable(testConfigVarsMin["listener_name"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "listeners.0.port", testutil.ConvertConfigVariable(testConfigVarsMin["listener_port"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.0.host", testutil.ConvertConfigVariable(testConfigVarsMin["host"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.0.rules.0.target_pool", testutil.ConvertConfigVariable(testConfigVarsMin["target_pool_name"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "listeners.0.protocol", testutil.ConvertConfigVariable(testConfigVarsMin["protocol_http"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "target_pools.0.name", testutil.ConvertConfigVariable(testConfigVarsMin["target_pool_name"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "target_pools.0.target_port", testutil.ConvertConfigVariable(testConfigVarsMin["target_pool_port"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "options.ephemeral_address", testutil.ConvertConfigVariable(testConfigVarsMin["ephemeral_address"])),
					resource.TestCheckResourceAttrPair("data.stackit_application_load_balancer.loadbalancer", "networks.0.network_id", "stackit_network.network", "network_id"),
					resource.TestCheckResourceAttrPair("data.stackit_application_load_balancer.loadbalancer", "target_pools.0.targets.0.ip", "stackit_network_interface.network_interface", "ipv4"),
					resource.TestCheckResourceAttrSet("data.stackit_application_load_balancer.loadbalancer", "external_address"),
					resource.TestCheckResourceAttrSet("data.stackit_application_load_balancer.loadbalancer", "target_security_group.id"),
					resource.TestCheckResourceAttrSet("data.stackit_application_load_balancer.loadbalancer", "target_security_group.name"),
					resource.TestCheckResourceAttrSet("data.stackit_application_load_balancer.loadbalancer", "load_balancer_security_group.id"),
					resource.TestCheckResourceAttrSet("data.stackit_application_load_balancer.loadbalancer", "load_balancer_security_group.name"),
					resource.TestCheckResourceAttrSet("data.stackit_application_load_balancer.loadbalancer", "version"),
					resource.TestCheckNoResourceAttr("data.stackit_application_load_balancer.loadbalancer", "disable_security_group_assignment"),
					resource.TestCheckNoResourceAttr("data.stackit_application_load_balancer.loadbalancer", "labels"),
					resource.TestCheckNoResourceAttr("data.stackit_application_load_balancer.loadbalancer", "errors"),
					resource.TestCheckResourceAttrPair(
						"data.stackit_application_load_balancer.loadbalancer", "project_id",
						"stackit_application_load_balancer.loadbalancer", "project_id",
					),
					resource.TestCheckResourceAttrPair(
						"data.stackit_application_load_balancer.loadbalancer", "region",
						"stackit_application_load_balancer.loadbalancer", "region",
					),
					resource.TestCheckResourceAttrPair(
						"data.stackit_application_load_balancer.loadbalancer", "name",
						"stackit_application_load_balancer.loadbalancer", "name",
					),
					resource.TestCheckResourceAttrPair(
						"data.stackit_application_load_balancer.loadbalancer", "plan_id",
						"stackit_application_load_balancer.loadbalancer", "plan_id",
					),
					resource.TestCheckResourceAttrPair(
						"stackit_application_load_balancer.loadbalancer", "external_address",
						"data.stackit_application_load_balancer.loadbalancer", "external_address",
					),
					resource.TestCheckResourceAttrPair(
						"stackit_application_load_balancer.loadbalancer", "target_security_group.id",
						"data.stackit_application_load_balancer.loadbalancer", "target_security_group.id",
					),
					resource.TestCheckResourceAttrPair(
						"stackit_application_load_balancer.loadbalancer", "target_security_group.name",
						"data.stackit_application_load_balancer.loadbalancer", "target_security_group.name",
					),
					resource.TestCheckResourceAttrPair(
						"stackit_application_load_balancer.loadbalancer", "load_balancer_security_group.id",
						"data.stackit_application_load_balancer.loadbalancer", "load_balancer_security_group.id",
					),
					resource.TestCheckResourceAttrPair(
						"stackit_application_load_balancer.loadbalancer", "load_balancer_security_group.name",
						"data.stackit_application_load_balancer.loadbalancer", "load_balancer_security_group.name",
					),
					resource.TestCheckResourceAttrPair(
						"stackit_application_load_balancer.loadbalancer", "version",
						"data.stackit_application_load_balancer.loadbalancer", "version",
					),
					resource.TestCheckResourceAttrPair(
						"stackit_application_load_balancer.loadbalancer", "status",
						"data.stackit_application_load_balancer.loadbalancer", "status",
					),
				)},
			// Import
			{
				ConfigVariables: testConfigVarsMin,
				ResourceName:    "stackit_application_load_balancer.loadbalancer",
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					r, ok := s.RootModule().Resources["stackit_application_load_balancer.loadbalancer"]
					if !ok {
						return "", fmt.Errorf("couldn't find resource stackit_application_load_balancer.loadbalancer")
					}

					name, ok := r.Primary.Attributes["name"]
					if !ok {
						return "", fmt.Errorf("couldn't find attribute name")
					}

					region, ok := r.Primary.Attributes["region"]
					if !ok {
						return "", fmt.Errorf("couldn't find attribute region")
					}

					return fmt.Sprintf("%s,%s,%s", testutil.ProjectId, region, name), nil
				},
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update
			{
				ConfigVariables: configVarsMinUpdated(),
				Config:          testutil.NewConfigBuilder().BuildProviderConfig() + resourceMinConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "project_id", testutil.ConvertConfigVariable(testConfigVarsMin["project_id"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "name", testutil.ConvertConfigVariable(testConfigVarsMin["loadbalancer_name"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "networks.0.role", testutil.ConvertConfigVariable(testConfigVarsMin["network_role"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "plan_id", testutil.ConvertConfigVariable(testConfigVarsMin["plan_id"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.name", testutil.ConvertConfigVariable(testConfigVarsMin["listener_name"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.0.rules.0.target_pool", testutil.ConvertConfigVariable(testConfigVarsMin["target_pool_name"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.protocol", testutil.ConvertConfigVariable(testConfigVarsMin["protocol_http"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.name", testutil.ConvertConfigVariable(testConfigVarsMin["target_pool_name"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "options.ephemeral_address", testutil.ConvertConfigVariable(testConfigVarsMin["ephemeral_address"])),
					resource.TestCheckResourceAttrPair("stackit_application_load_balancer.loadbalancer", "networks.0.network_id", "stackit_network.network", "network_id"),
					resource.TestCheckResourceAttrPair("stackit_application_load_balancer.loadbalancer", "target_pools.0.targets.0.ip", "stackit_network_interface.network_interface", "ipv4"),
					resource.TestCheckResourceAttrSet("stackit_application_load_balancer.loadbalancer", "external_address"),
					resource.TestCheckResourceAttrSet("stackit_application_load_balancer.loadbalancer", "target_security_group.id"),
					resource.TestCheckResourceAttrSet("stackit_application_load_balancer.loadbalancer", "target_security_group.name"),
					resource.TestCheckResourceAttrSet("stackit_application_load_balancer.loadbalancer", "load_balancer_security_group.id"),
					resource.TestCheckResourceAttrSet("stackit_application_load_balancer.loadbalancer", "load_balancer_security_group.name"),
					resource.TestCheckResourceAttrSet("stackit_application_load_balancer.loadbalancer", "version"),
					resource.TestCheckNoResourceAttr("stackit_application_load_balancer.loadbalancer", "disable_security_group_assignment"),
					resource.TestCheckNoResourceAttr("stackit_application_load_balancer.loadbalancer", "labels"),

					// updated fields
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.port", testutil.ConvertConfigVariable(configVarsMinUpdated()["listener_port"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.0.host", testutil.ConvertConfigVariable(configVarsMinUpdated()["host"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.target_port", testutil.ConvertConfigVariable(configVarsMinUpdated()["target_pool_port"])),
				),
			},
			// Deletion is done by the framework implicitly
		},
	})
}

func TestAccALBResourceMax(t *testing.T) {
	testutil.PrintMetadata(t, testutil.AccTestMetadata{
		ProductId: productId,
	})

	resource.ParallelTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testutil.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckALBDestroy,
		Steps: []resource.TestStep{
			// Creation
			{
				ConfigVariables: testConfigVarsMax,
				Config:          testutil.NewConfigBuilder().BuildProviderConfig() + resourceMaxConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					// Load balancer instance resource
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "project_id", testutil.ConvertConfigVariable(testConfigVarsMax["project_id"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "region", testutil.ConvertConfigVariable(testConfigVarsMax["region"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "name", testutil.ConvertConfigVariable(testConfigVarsMax["loadbalancer_name"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "plan_id", testutil.ConvertConfigVariable(testConfigVarsMax["plan_id"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "labels.key1", testutil.ConvertConfigVariable(testConfigVarsMax["labels_value_1"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "labels.key2", testutil.ConvertConfigVariable(testConfigVarsMax["labels_value_2"])),
					resource.TestCheckTypeSetElemNestedAttrs("stackit_application_load_balancer.loadbalancer", "networks.*", map[string]string{"role": testutil.ConvertConfigVariable(testConfigVarsMax["network_role_listeners"])}),
					resource.TestCheckTypeSetElemNestedAttrs("stackit_application_load_balancer.loadbalancer", "networks.*", map[string]string{"role": testutil.ConvertConfigVariable(testConfigVarsMax["network_role_targets"])}),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "disable_target_security_group_assignment", testutil.ConvertConfigVariable(testConfigVarsMax["disable_security_group_assignment"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.name", testutil.ConvertConfigVariable(testConfigVarsMax["listener_name_1"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.port", testutil.ConvertConfigVariable(testConfigVarsMax["listener_port_1"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.0.host", testutil.ConvertConfigVariable(testConfigVarsMax["host_1"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.0.rules.0.target_pool", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_name_1"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.0.rules.0.web_socket", testutil.ConvertConfigVariable(testConfigVarsMax["web_socket"])),
					testutil.CheckListAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.0.rules.0.query_parameters", testConfigVarsMax["query_parameters"]),
					testutil.CheckListAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.0.rules.0.headers", testConfigVarsMax["headers"]),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.0.rules.0.path.prefix", testutil.ConvertConfigVariable(testConfigVarsMax["path_prefix_1"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.0.rules.1.path.prefix", testutil.ConvertConfigVariable(testConfigVarsMax["path_prefix_2"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.0.rules.1.target_pool", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_name_2"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.1.host", testutil.ConvertConfigVariable(testConfigVarsMax["host_3"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.1.rules.0.path.prefix", testutil.ConvertConfigVariable(testConfigVarsMax["path_prefix_3"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.1.rules.0.target_pool", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_name_3"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.protocol", testutil.ConvertConfigVariable(testConfigVarsMax["protocol_http"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.1.name", testutil.ConvertConfigVariable(testConfigVarsMax["listener_name_2"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.1.port", testutil.ConvertConfigVariable(testConfigVarsMax["listener_port_4"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.1.http.hosts.0.host", testutil.ConvertConfigVariable(testConfigVarsMax["host_4"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.1.http.hosts.0.rules.0.path.prefix", testutil.ConvertConfigVariable(testConfigVarsMax["path_prefix_4"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.1.http.hosts.0.rules.0.target_pool", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_name_4"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.1.protocol", testutil.ConvertConfigVariable(testConfigVarsMax["protocol_http"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.name", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_name_1"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.target_port", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_port_1"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.targets.0.display_name", testutil.ConvertConfigVariable(testConfigVarsMax["target_display_name"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.alt_port", testutil.ConvertConfigVariable(testConfigVarsMax["ahc_alt_port"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.interval", testutil.ConvertConfigVariable(testConfigVarsMax["ahc_interval"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.interval_jitter", testutil.ConvertConfigVariable(testConfigVarsMax["ahc_interval_jitter"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.timeout", testutil.ConvertConfigVariable(testConfigVarsMax["ahc_timeout"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.healthy_threshold", testutil.ConvertConfigVariable(testConfigVarsMax["ahc_healthy_threshold"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.unhealthy_threshold", testutil.ConvertConfigVariable(testConfigVarsMax["ahc_unhealthy_threshold"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.http_health_checks.ok_status.0", testutil.ConvertConfigVariable(testConfigVarsMax["ahc_http_ok_status_200"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.http_health_checks.ok_status.1", testutil.ConvertConfigVariable(testConfigVarsMax["ahc_http_ok_status_201"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.http_health_checks.path", testutil.ConvertConfigVariable(testConfigVarsMax["ahc_http_path"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.http_health_checks.tls.enabled", testutil.ConvertConfigVariable(testConfigVarsMax["ahc_http_tls_enabled"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.http_health_checks.tls.skip_certificate_validation", testutil.ConvertConfigVariable(testConfigVarsMax["ahc_http_tls_skip"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.http_health_checks.tls.custom_ca", testutil.ConvertConfigVariable(testConfigVarsMax["ahc_http_tls_custom_ca"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.tls_config.enabled", testutil.ConvertConfigVariable(testConfigVarsMax["tls_config_enabled"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.tls_config.skip_certificate_validation", testutil.ConvertConfigVariable(testConfigVarsMax["tls_config_skip"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.tls_config.custom_ca", testutil.ConvertConfigVariable(testConfigVarsMax["tls_config_custom_ca"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.1.name", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_name_2"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.1.target_port", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_port_2"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.1.targets.0.display_name", testutil.ConvertConfigVariable(testConfigVarsMax["target_display_name"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.2.name", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_name_3"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.2.target_port", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_port_3"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.2.targets.0.display_name", testutil.ConvertConfigVariable(testConfigVarsMax["target_display_name"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.3.name", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_name_4"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.3.target_port", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_port_4"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.3.targets.0.display_name", testutil.ConvertConfigVariable(testConfigVarsMax["target_display_name"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "options.access_logs", testutil.ConvertConfigVariable(testConfigVarsMax["access_logs"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "options.private_network_only", testutil.ConvertConfigVariable(testConfigVarsMax["private_network_only"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "options.ephemeral_address", testutil.ConvertConfigVariable(testConfigVarsMax["ephemeral_address"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "options.access_control.allowed_source_ranges.0", testutil.ConvertConfigVariable(testConfigVarsMax["acl"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "options.observability.logs.push_url", testutil.ConvertConfigVariable(testConfigVarsMax["observability_logs_push_url"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "options.observability.metrics.push_url", testutil.ConvertConfigVariable(testConfigVarsMax["observability_metrics_push_url"])),
					resource.TestCheckTypeSetElemAttrPair("stackit_application_load_balancer.loadbalancer", "networks.*.network_id", "stackit_network.target_network", "network_id"),
					resource.TestCheckTypeSetElemAttrPair("stackit_application_load_balancer.loadbalancer", "networks.*.network_id", "stackit_network.listener_network", "network_id"),
					resource.TestCheckResourceAttrPair("stackit_application_load_balancer.loadbalancer", "options.observability.logs.credentials_ref", "stackit_loadbalancer_observability_credential.observer", "credentials_ref"),
					resource.TestCheckResourceAttrPair("stackit_application_load_balancer.loadbalancer", "options.observability.metrics.credentials_ref", "stackit_loadbalancer_observability_credential.observer", "credentials_ref"),
					resource.TestCheckResourceAttrPair("stackit_application_load_balancer.loadbalancer", "target_pools.0.targets.0.ip", "stackit_network_interface.network_interface_target", "ipv4"),
					resource.TestCheckResourceAttrPair("stackit_application_load_balancer.loadbalancer", "target_pools.1.targets.0.ip", "stackit_network_interface.network_interface_target", "ipv4"),
					resource.TestCheckResourceAttrPair("stackit_application_load_balancer.loadbalancer", "target_pools.2.targets.0.ip", "stackit_network_interface.network_interface_target", "ipv4"),
					resource.TestCheckResourceAttrPair("stackit_application_load_balancer.loadbalancer", "target_pools.3.targets.0.ip", "stackit_network_interface.network_interface_target", "ipv4"),
					resource.TestCheckResourceAttrSet("stackit_application_load_balancer.loadbalancer", "target_security_group.id"),
					resource.TestCheckResourceAttrSet("stackit_application_load_balancer.loadbalancer", "target_security_group.name"),
					resource.TestCheckResourceAttrSet("stackit_application_load_balancer.loadbalancer", "load_balancer_security_group.id"),
					resource.TestCheckResourceAttrSet("stackit_application_load_balancer.loadbalancer", "load_balancer_security_group.name"),
					resource.TestCheckResourceAttrSet("stackit_application_load_balancer.loadbalancer", "external_address"),
					resource.TestCheckResourceAttrSet("stackit_application_load_balancer.loadbalancer", "status"),
					resource.TestCheckResourceAttrSet("stackit_application_load_balancer.loadbalancer", "version"),
					resource.TestCheckNoResourceAttr("stackit_application_load_balancer.loadbalancer", "errors"),
				),
			},
			// Data source
			{
				ConfigVariables: testConfigVarsMax,
				Config: fmt.Sprintf(`
						%s

						data "stackit_application_load_balancer" "loadbalancer" {
							project_id     = stackit_application_load_balancer.loadbalancer.project_id
							name    = stackit_application_load_balancer.loadbalancer.name
						}
						`,
					testutil.NewConfigBuilder().BuildProviderConfig()+resourceMaxConfig,
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Load balancer instance
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "project_id", testutil.ConvertConfigVariable(testConfigVarsMax["project_id"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "region", testutil.ConvertConfigVariable(testConfigVarsMax["region"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "name", testutil.ConvertConfigVariable(testConfigVarsMax["loadbalancer_name"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "plan_id", testutil.ConvertConfigVariable(testConfigVarsMax["plan_id"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "labels.key1", testutil.ConvertConfigVariable(testConfigVarsMax["labels_value_1"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "labels.key2", testutil.ConvertConfigVariable(testConfigVarsMax["labels_value_2"])),
					resource.TestCheckTypeSetElemNestedAttrs("data.stackit_application_load_balancer.loadbalancer", "networks.*", map[string]string{"role": testutil.ConvertConfigVariable(testConfigVarsMax["network_role_listeners"])}),
					resource.TestCheckTypeSetElemNestedAttrs("data.stackit_application_load_balancer.loadbalancer", "networks.*", map[string]string{"role": testutil.ConvertConfigVariable(testConfigVarsMax["network_role_targets"])}),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "disable_target_security_group_assignment", testutil.ConvertConfigVariable(testConfigVarsMax["disable_security_group_assignment"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "listeners.0.name", testutil.ConvertConfigVariable(testConfigVarsMax["listener_name_1"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "listeners.0.port", testutil.ConvertConfigVariable(testConfigVarsMax["listener_port_1"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.0.host", testutil.ConvertConfigVariable(testConfigVarsMax["host_1"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.0.rules.0.target_pool", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_name_1"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.0.rules.0.web_socket", testutil.ConvertConfigVariable(testConfigVarsMax["web_socket"])),
					testutil.CheckListAttr("data.stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.0.rules.0.query_parameters", testConfigVarsMax["query_parameters"]),
					testutil.CheckListAttr("data.stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.0.rules.0.headers", testConfigVarsMax["headers"]),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.0.rules.0.path.prefix", testutil.ConvertConfigVariable(testConfigVarsMax["path_prefix_1"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.0.rules.1.path.prefix", testutil.ConvertConfigVariable(testConfigVarsMax["path_prefix_2"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.0.rules.1.target_pool", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_name_2"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.1.host", testutil.ConvertConfigVariable(testConfigVarsMax["host_3"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.1.rules.0.path.prefix", testutil.ConvertConfigVariable(testConfigVarsMax["path_prefix_3"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.1.rules.0.target_pool", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_name_3"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "listeners.0.protocol", testutil.ConvertConfigVariable(testConfigVarsMax["protocol_http"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "listeners.1.name", testutil.ConvertConfigVariable(testConfigVarsMax["listener_name_2"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "listeners.1.port", testutil.ConvertConfigVariable(testConfigVarsMax["listener_port_4"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "listeners.1.http.hosts.0.host", testutil.ConvertConfigVariable(testConfigVarsMax["host_4"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "listeners.1.http.hosts.0.rules.0.path.prefix", testutil.ConvertConfigVariable(testConfigVarsMax["path_prefix_4"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "listeners.1.http.hosts.0.rules.0.target_pool", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_name_4"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "listeners.1.protocol", testutil.ConvertConfigVariable(testConfigVarsMax["protocol_http"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "target_pools.0.name", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_name_1"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "target_pools.0.target_port", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_port_1"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "target_pools.0.targets.0.display_name", testutil.ConvertConfigVariable(testConfigVarsMax["target_display_name"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.alt_port", testutil.ConvertConfigVariable(testConfigVarsMax["ahc_alt_port"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.interval", testutil.ConvertConfigVariable(testConfigVarsMax["ahc_interval"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.interval_jitter", testutil.ConvertConfigVariable(testConfigVarsMax["ahc_interval_jitter"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.timeout", testutil.ConvertConfigVariable(testConfigVarsMax["ahc_timeout"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.healthy_threshold", testutil.ConvertConfigVariable(testConfigVarsMax["ahc_healthy_threshold"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.unhealthy_threshold", testutil.ConvertConfigVariable(testConfigVarsMax["ahc_unhealthy_threshold"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.http_health_checks.ok_status.0", testutil.ConvertConfigVariable(testConfigVarsMax["ahc_http_ok_status_200"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.http_health_checks.ok_status.1", testutil.ConvertConfigVariable(testConfigVarsMax["ahc_http_ok_status_201"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.http_health_checks.path", testutil.ConvertConfigVariable(testConfigVarsMax["ahc_http_path"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.http_health_checks.tls.enabled", testutil.ConvertConfigVariable(testConfigVarsMax["ahc_http_tls_enabled"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.http_health_checks.tls.skip_certificate_validation", testutil.ConvertConfigVariable(testConfigVarsMax["ahc_http_tls_skip"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.http_health_checks.tls.custom_ca", testutil.ConvertConfigVariable(testConfigVarsMax["ahc_http_tls_custom_ca"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "target_pools.0.tls_config.enabled", testutil.ConvertConfigVariable(testConfigVarsMax["tls_config_enabled"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "target_pools.0.tls_config.skip_certificate_validation", testutil.ConvertConfigVariable(testConfigVarsMax["tls_config_skip"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "target_pools.0.tls_config.custom_ca", testutil.ConvertConfigVariable(testConfigVarsMax["tls_config_custom_ca"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "target_pools.1.name", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_name_2"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "target_pools.1.target_port", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_port_2"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "target_pools.1.targets.0.display_name", testutil.ConvertConfigVariable(testConfigVarsMax["target_display_name"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "target_pools.2.name", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_name_3"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "target_pools.2.target_port", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_port_3"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "target_pools.2.targets.0.display_name", testutil.ConvertConfigVariable(testConfigVarsMax["target_display_name"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "target_pools.3.name", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_name_4"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "target_pools.3.target_port", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_port_4"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "target_pools.3.targets.0.display_name", testutil.ConvertConfigVariable(testConfigVarsMax["target_display_name"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "options.access_logs", testutil.ConvertConfigVariable(testConfigVarsMax["access_logs"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "options.private_network_only", testutil.ConvertConfigVariable(testConfigVarsMax["private_network_only"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "options.ephemeral_address", testutil.ConvertConfigVariable(testConfigVarsMax["ephemeral_address"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "options.access_control.allowed_source_ranges.0", testutil.ConvertConfigVariable(testConfigVarsMax["acl"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "options.observability.logs.push_url", testutil.ConvertConfigVariable(testConfigVarsMax["observability_logs_push_url"])),
					resource.TestCheckResourceAttr("data.stackit_application_load_balancer.loadbalancer", "options.observability.metrics.push_url", testutil.ConvertConfigVariable(testConfigVarsMax["observability_metrics_push_url"])),
					resource.TestCheckTypeSetElemAttrPair("data.stackit_application_load_balancer.loadbalancer", "networks.*.network_id", "stackit_network.target_network", "network_id"),
					resource.TestCheckTypeSetElemAttrPair("data.stackit_application_load_balancer.loadbalancer", "networks.*.network_id", "stackit_network.listener_network", "network_id"),
					resource.TestCheckResourceAttrPair("data.stackit_application_load_balancer.loadbalancer", "options.observability.logs.credentials_ref", "stackit_loadbalancer_observability_credential.observer", "credentials_ref"),
					resource.TestCheckResourceAttrPair("data.stackit_application_load_balancer.loadbalancer", "options.observability.metrics.credentials_ref", "stackit_loadbalancer_observability_credential.observer", "credentials_ref"),
					resource.TestCheckResourceAttrPair("data.stackit_application_load_balancer.loadbalancer", "target_pools.0.targets.0.ip", "stackit_network_interface.network_interface_target", "ipv4"),
					resource.TestCheckResourceAttrPair("data.stackit_application_load_balancer.loadbalancer", "target_pools.1.targets.0.ip", "stackit_network_interface.network_interface_target", "ipv4"),
					resource.TestCheckResourceAttrPair("data.stackit_application_load_balancer.loadbalancer", "target_pools.2.targets.0.ip", "stackit_network_interface.network_interface_target", "ipv4"),
					resource.TestCheckResourceAttrPair("data.stackit_application_load_balancer.loadbalancer", "target_pools.3.targets.0.ip", "stackit_network_interface.network_interface_target", "ipv4"),
					resource.TestCheckResourceAttrSet("data.stackit_application_load_balancer.loadbalancer", "target_security_group.id"),
					resource.TestCheckResourceAttrSet("data.stackit_application_load_balancer.loadbalancer", "target_security_group.name"),
					resource.TestCheckResourceAttrSet("data.stackit_application_load_balancer.loadbalancer", "load_balancer_security_group.id"),
					resource.TestCheckResourceAttrSet("data.stackit_application_load_balancer.loadbalancer", "load_balancer_security_group.name"),
					resource.TestCheckResourceAttrSet("data.stackit_application_load_balancer.loadbalancer", "external_address"),
					resource.TestCheckResourceAttrSet("data.stackit_application_load_balancer.loadbalancer", "status"),
					resource.TestCheckResourceAttrSet("data.stackit_application_load_balancer.loadbalancer", "version"),
					resource.TestCheckNoResourceAttr("data.stackit_application_load_balancer.loadbalancer", "errors"),
				)},
			// Import
			{
				ConfigVariables: testConfigVarsMax,
				ResourceName:    "stackit_application_load_balancer.loadbalancer",
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					r, ok := s.RootModule().Resources["stackit_application_load_balancer.loadbalancer"]
					if !ok {
						return "", fmt.Errorf("couldn't find resource stackit_application_load_balancer.loadbalancer")
					}

					name, ok := r.Primary.Attributes["name"]
					if !ok {
						return "", fmt.Errorf("couldn't find attribute name")
					}

					region, ok := r.Primary.Attributes["region"]
					if !ok {
						return "", fmt.Errorf("couldn't find attribute region")
					}

					return fmt.Sprintf("%s,%s,%s", testutil.ProjectId, region, name), nil
				},
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update
			{
				ConfigVariables: configVarsMaxUpdated(),
				Config:          testutil.NewConfigBuilder().BuildProviderConfig() + resourceMaxConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "project_id", testutil.ConvertConfigVariable(testConfigVarsMax["project_id"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "region", testutil.ConvertConfigVariable(testConfigVarsMax["region"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "name", testutil.ConvertConfigVariable(testConfigVarsMax["loadbalancer_name"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "plan_id", testutil.ConvertConfigVariable(testConfigVarsMax["plan_id"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "labels.key1", testutil.ConvertConfigVariable(testConfigVarsMax["labels_value_1"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "labels.key2", testutil.ConvertConfigVariable(testConfigVarsMax["labels_value_2"])),
					resource.TestCheckTypeSetElemNestedAttrs("stackit_application_load_balancer.loadbalancer", "networks.*", map[string]string{"role": testutil.ConvertConfigVariable(testConfigVarsMax["network_role_listeners"])}),
					resource.TestCheckTypeSetElemNestedAttrs("stackit_application_load_balancer.loadbalancer", "networks.*", map[string]string{"role": testutil.ConvertConfigVariable(testConfigVarsMax["network_role_targets"])}),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "disable_target_security_group_assignment", testutil.ConvertConfigVariable(testConfigVarsMax["disable_security_group_assignment"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.name", testutil.ConvertConfigVariable(testConfigVarsMax["listener_name_1"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.port", testutil.ConvertConfigVariable(testConfigVarsMax["listener_port_1"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.0.rules.0.target_pool", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_name_1"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.0.rules.0.path.prefix", testutil.ConvertConfigVariable(testConfigVarsMax["path_prefix_1"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.0.rules.1.path.prefix", testutil.ConvertConfigVariable(testConfigVarsMax["path_prefix_2"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.0.rules.1.target_pool", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_name_2"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.1.host", testutil.ConvertConfigVariable(testConfigVarsMax["host_3"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.1.rules.0.path.prefix", testutil.ConvertConfigVariable(testConfigVarsMax["path_prefix_3"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.1.rules.0.target_pool", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_name_3"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.protocol", testutil.ConvertConfigVariable(testConfigVarsMax["protocol_http"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.1.name", testutil.ConvertConfigVariable(testConfigVarsMax["listener_name_2"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.1.port", testutil.ConvertConfigVariable(testConfigVarsMax["listener_port_4"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.1.http.hosts.0.host", testutil.ConvertConfigVariable(testConfigVarsMax["host_4"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.1.http.hosts.0.rules.0.path.prefix", testutil.ConvertConfigVariable(testConfigVarsMax["path_prefix_4"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.1.http.hosts.0.rules.0.target_pool", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_name_4"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.1.protocol", testutil.ConvertConfigVariable(testConfigVarsMax["protocol_http"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.name", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_name_1"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.targets.0.display_name", testutil.ConvertConfigVariable(testConfigVarsMax["target_display_name"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.interval", testutil.ConvertConfigVariable(testConfigVarsMax["ahc_interval"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.interval_jitter", testutil.ConvertConfigVariable(testConfigVarsMax["ahc_interval_jitter"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.unhealthy_threshold", testutil.ConvertConfigVariable(testConfigVarsMax["ahc_unhealthy_threshold"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.http_health_checks.path", testutil.ConvertConfigVariable(testConfigVarsMax["ahc_http_path"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.http_health_checks.tls.enabled", testutil.ConvertConfigVariable(testConfigVarsMax["ahc_http_tls_enabled"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.http_health_checks.tls.skip_certificate_validation", testutil.ConvertConfigVariable(testConfigVarsMax["ahc_http_tls_skip"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.http_health_checks.tls.custom_ca", testutil.ConvertConfigVariable(testConfigVarsMax["ahc_http_tls_custom_ca"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.tls_config.enabled", testutil.ConvertConfigVariable(testConfigVarsMax["tls_config_enabled"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.tls_config.skip_certificate_validation", testutil.ConvertConfigVariable(testConfigVarsMax["tls_config_skip"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.tls_config.custom_ca", testutil.ConvertConfigVariable(testConfigVarsMax["tls_config_custom_ca"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.1.name", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_name_2"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.1.target_port", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_port_2"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.1.targets.0.display_name", testutil.ConvertConfigVariable(testConfigVarsMax["target_display_name"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.2.name", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_name_3"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.2.target_port", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_port_3"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.2.targets.0.display_name", testutil.ConvertConfigVariable(testConfigVarsMax["target_display_name"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.3.name", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_name_4"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.3.target_port", testutil.ConvertConfigVariable(testConfigVarsMax["target_pool_port_4"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.3.targets.0.display_name", testutil.ConvertConfigVariable(testConfigVarsMax["target_display_name"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "options.private_network_only", testutil.ConvertConfigVariable(testConfigVarsMax["private_network_only"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "options.observability.logs.push_url", testutil.ConvertConfigVariable(testConfigVarsMax["observability_logs_push_url"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "options.observability.metrics.push_url", testutil.ConvertConfigVariable(testConfigVarsMax["observability_metrics_push_url"])),
					resource.TestCheckTypeSetElemAttrPair("stackit_application_load_balancer.loadbalancer", "networks.*.network_id", "stackit_network.target_network", "network_id"),
					resource.TestCheckTypeSetElemAttrPair("stackit_application_load_balancer.loadbalancer", "networks.*.network_id", "stackit_network.listener_network", "network_id"),
					resource.TestCheckResourceAttrPair("stackit_application_load_balancer.loadbalancer", "options.observability.logs.credentials_ref", "stackit_loadbalancer_observability_credential.observer", "credentials_ref"),
					resource.TestCheckResourceAttrPair("stackit_application_load_balancer.loadbalancer", "options.observability.metrics.credentials_ref", "stackit_loadbalancer_observability_credential.observer", "credentials_ref"),
					resource.TestCheckResourceAttrPair("stackit_application_load_balancer.loadbalancer", "target_pools.0.targets.0.ip", "stackit_network_interface.network_interface_target", "ipv4"),
					resource.TestCheckResourceAttrPair("stackit_application_load_balancer.loadbalancer", "target_pools.1.targets.0.ip", "stackit_network_interface.network_interface_target", "ipv4"),
					resource.TestCheckResourceAttrPair("stackit_application_load_balancer.loadbalancer", "target_pools.2.targets.0.ip", "stackit_network_interface.network_interface_target", "ipv4"),
					resource.TestCheckResourceAttrPair("stackit_application_load_balancer.loadbalancer", "target_pools.3.targets.0.ip", "stackit_network_interface.network_interface_target", "ipv4"),
					resource.TestCheckResourceAttrSet("stackit_application_load_balancer.loadbalancer", "target_security_group.id"),
					resource.TestCheckResourceAttrSet("stackit_application_load_balancer.loadbalancer", "target_security_group.name"),
					resource.TestCheckResourceAttrSet("stackit_application_load_balancer.loadbalancer", "load_balancer_security_group.id"),
					resource.TestCheckResourceAttrSet("stackit_application_load_balancer.loadbalancer", "load_balancer_security_group.name"),
					resource.TestCheckResourceAttrSet("stackit_application_load_balancer.loadbalancer", "external_address"),
					resource.TestCheckResourceAttrSet("stackit_application_load_balancer.loadbalancer", "status"),
					resource.TestCheckResourceAttrSet("stackit_application_load_balancer.loadbalancer", "version"),
					resource.TestCheckNoResourceAttr("stackit_application_load_balancer.loadbalancer", "errors"),

					// updated fields
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "options.access_logs", testutil.ConvertConfigVariable(configVarsMaxUpdated()["access_logs"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "options.ephemeral_address", testutil.ConvertConfigVariable(configVarsMaxUpdated()["ephemeral_address"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.0.host", testutil.ConvertConfigVariable(configVarsMaxUpdated()["host_1"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.0.rules.0.web_socket", testutil.ConvertConfigVariable(configVarsMaxUpdated()["web_socket"])),
					testutil.CheckListAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.0.rules.0.query_parameters", configVarsMaxUpdated()["query_parameters"]),
					testutil.CheckListAttr("stackit_application_load_balancer.loadbalancer", "listeners.0.http.hosts.0.rules.0.headers", configVarsMaxUpdated()["headers"]),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.target_port", testutil.ConvertConfigVariable(configVarsMaxUpdated()["target_pool_port_1"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.alt_port", testutil.ConvertConfigVariable(configVarsMaxUpdated()["ahc_alt_port"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.timeout", testutil.ConvertConfigVariable(configVarsMaxUpdated()["ahc_timeout"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.healthy_threshold", testutil.ConvertConfigVariable(configVarsMaxUpdated()["ahc_healthy_threshold"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.http_health_checks.ok_status.0", testutil.ConvertConfigVariable(configVarsMaxUpdated()["ahc_http_ok_status_200"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "target_pools.0.active_health_check.http_health_checks.ok_status.1", testutil.ConvertConfigVariable(configVarsMaxUpdated()["ahc_http_ok_status_201"])),
					resource.TestCheckResourceAttr("stackit_application_load_balancer.loadbalancer", "options.access_control.allowed_source_ranges.0", testutil.ConvertConfigVariable(configVarsMaxUpdated()["acl"])),
				),
			},
			// Deletion is done by the framework implicitly
		},
	})
}

func testAccCheckALBDestroy(s *terraform.State) error {
	ctx := context.Background()

	client, err := albSdk.NewAPIClient(testutil.NewConfigBuilder().BuildClientOptions(testutil.ALBCustomEndpoint, false)...)
	if err != nil {
		return fmt.Errorf("creating client: %w", err)
	}

	region := "eu01"
	if testutil.Region != "" {
		region = testutil.Region
	}

	loadBalancersToDestroy := []string{}
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "stackit_application_load_balancer" {
			continue
		}
		// loadbalancer terraform ID: = "[project_id],[region],[name]"
		loadBalancerName := strings.Split(rs.Primary.ID, core.Separator)[2]
		loadBalancersToDestroy = append(loadBalancersToDestroy, loadBalancerName)
	}

	loadBalancersResp, err := client.DefaultAPI.ListLoadBalancers(ctx, testutil.ProjectId, region).Execute()
	if err != nil {
		return fmt.Errorf("getting loadBalancersResp: %w", err)
	}

	if loadBalancersResp.LoadBalancers == nil || (loadBalancersResp.LoadBalancers != nil && len(loadBalancersResp.LoadBalancers) == 0) {
		fmt.Print("No load balancers found for project \n")
		return nil
	}

	for i := range loadBalancersToDestroy {
		_, err := client.DefaultAPI.DeleteLoadBalancer(ctx, testutil.ProjectId, region, loadBalancersToDestroy[i]).Execute()
		if err != nil {
			return fmt.Errorf("destroying load balancer %s during CheckDestroy: %w", loadBalancersToDestroy[i], err)
		}

		_, err = wait.DeleteLoadbalancerWaitHandler(ctx, client.DefaultAPI, testutil.ProjectId, region, loadBalancersToDestroy[i]).WaitWithContext(ctx)
		if err != nil {
			return fmt.Errorf("destroying load balancer %s during CheckDestroy: waiting for deletion %w", loadBalancersToDestroy[i], err)
		}
	}

	loadBalancersResp, err = client.DefaultAPI.ListLoadBalancers(ctx, testutil.ProjectId, region).Execute()
	if err != nil {
		return fmt.Errorf("getting loadBalancersResp after destroy: %w", err)
	}

	for i := range loadBalancersResp.LoadBalancers {
		if utils.Contains(loadBalancersToDestroy, *loadBalancersResp.LoadBalancers[i].Name) {
			return fmt.Errorf("load balancer %s has not been destroyed: %w", *loadBalancersResp.LoadBalancers[i].Name, err)
		}
	}

	return nil
}
