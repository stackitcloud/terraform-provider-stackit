package sfs_test

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stackitcloud/stackit-sdk-go/core/oapierror"
	"github.com/stackitcloud/stackit-sdk-go/core/utils"
	iaas "github.com/stackitcloud/stackit-sdk-go/services/iaas/v2api"
	iaas_wait "github.com/stackitcloud/stackit-sdk-go/services/iaas/v2api/wait"
	resourcemanager "github.com/stackitcloud/stackit-sdk-go/services/resourcemanager/v0api"
	resourcemanager_wait "github.com/stackitcloud/stackit-sdk-go/services/resourcemanager/v0api/wait"
	sfs "github.com/stackitcloud/stackit-sdk-go/services/sfs/v1api"
	sfs_wait "github.com/stackitcloud/stackit-sdk-go/services/sfs/v1api/wait"

	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/core"
	snapshot_policy "github.com/stackitcloud/terraform-provider-stackit/stackit/internal/services/sfs/snapshot-policy"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/testutil"
)

const (
	// API identifier for RRWG
	productId = "file-storage"
)

var (
	//go:embed testdata/export-policy-min.tf
	resourceExportPolicyMinConfig string

	//go:embed testdata/export-policy-max.tf
	resourceExportPolicyMaxConfig string

	//go:embed testdata/resource-pool-min.tf
	resourceResourcePoolMinConfig string

	//go:embed testdata/resource-pool-max.tf
	resourceResourcePoolMaxConfig string

	//go:embed testdata/share-min.tf
	resourceShareMinConfig string

	//go:embed testdata/share-max.tf
	resourceShareMaxConfig string

	//go:embed testdata/project-lock-min.tf
	resourceProjectLockConfig string

	//go:embed testdata/snapshot-policies-datasource.tf
	snapshotPoliciesDataSourceConfig string

	//go:embed testdata/nfs-server-min.tf
	resourceNFSServerMinConfig string

	//go:embed testdata/nfs-server-max.tf
	resourceNFSServerMaxConfig string
)

// EXPORT POLICY - MIN

var testConfigExportPolicyVarsMin = config.Variables{
	"project_id": config.StringVariable(testutil.ProjectId),
	"name":       config.StringVariable("tf-acc-" + acctest.RandStringFromCharSet(8, acctest.CharSetAlpha)),
}

var testConfigExportPolicyVarsMinUpdated = func() config.Variables {
	updatedConfig := config.Variables{}
	maps.Copy(updatedConfig, testConfigExportPolicyVarsMin)
	updatedConfig["name"] = config.StringVariable(fmt.Sprintf("%s-updated", testutil.ConvertConfigVariable(updatedConfig["name"])))
	return updatedConfig
}

// EXPORT POLICY - MAX

var testConfigExportPolicyVarsMax = config.Variables{
	"project_id":             config.StringVariable(testutil.ProjectId),
	"region":                 config.StringVariable(testutil.Region),
	"name":                   config.StringVariable("tf-acc-" + acctest.RandStringFromCharSet(8, acctest.CharSetAlpha)),
	"first_rule_description": config.StringVariable("Some description"),
	"first_rule_ip_acl":      config.ListVariable(config.StringVariable("172.16.0.0/24"), config.StringVariable("172.16.0.250/32")),
	"first_rule_set_uuid":    config.BoolVariable(true),
	"second_rule_ip_acl":     config.ListVariable(config.StringVariable("172.16.0.0/24"), config.StringVariable("172.16.0.250/32")),
	"second_rule_read_only":  config.BoolVariable(true),
	"second_rule_super_user": config.BoolVariable(false),
	"label":                  config.StringVariable("foo"),
}

var testConfigExportPolicyVarsMaxUpdated = func() config.Variables {
	updatedConfig := config.Variables{}
	maps.Copy(updatedConfig, testConfigExportPolicyVarsMax)

	updatedConfig["first_rule_description"] = config.StringVariable("Some other description")
	updatedConfig["first_rule_ip_acl"] = config.ListVariable(config.StringVariable("172.17.0.0/24"), config.StringVariable("172.17.0.250/32"))
	updatedConfig["label"] = config.StringVariable("bar")

	return updatedConfig
}

// Resource Pool - MIN

var testConfigResourcePoolVarsMin = config.Variables{
	"project_id":        config.StringVariable(testutil.ProjectId),
	"name":              config.StringVariable("tf-acc-" + acctest.RandStringFromCharSet(8, acctest.CharSetAlpha)),
	"ip_acl":            config.ListVariable(config.StringVariable("192.168.42.1/32"), config.StringVariable("192.168.42.2/32")),
	"availability_zone": config.StringVariable("eu01-m"),
	"performance_class": config.StringVariable("Standard"),
	"size_gigabytes":    config.IntegerVariable(500),
}

var testConfigResourcePoolVarsMinUpdated = func() config.Variables {
	updatedConfig := config.Variables{}
	maps.Copy(updatedConfig, testConfigResourcePoolVarsMin)
	updatedConfig["performance_class"] = config.StringVariable("Premium")
	updatedConfig["size_gigabytes"] = config.IntegerVariable(512)
	updatedConfig["ip_acl"] = config.ListVariable(config.StringVariable("172.17.0.0/24"), config.StringVariable("172.17.0.250/32"))

	return updatedConfig
}

// Resource Pool - MAX

var testConfigResourcePoolVarsMax = config.Variables{
	"project_id":            config.StringVariable(testutil.ProjectId),
	"name":                  config.StringVariable("tf-acc-" + acctest.RandStringFromCharSet(8, acctest.CharSetAlpha)),
	"ip_acl":                config.ListVariable(config.StringVariable("192.168.42.1/32"), config.StringVariable("192.168.42.2/32")),
	"region":                config.StringVariable(testutil.Region),
	"availability_zone":     config.StringVariable("eu01-m"),
	"performance_class":     config.StringVariable("Standard"),
	"size_gigabytes":        config.IntegerVariable(512),
	"snapshots_are_visible": config.BoolVariable(true),
	"snapshot_policy_id":    config.StringVariable("78a4035a-2452-11f1-97cd-d039eac4b54e"),
	"label":                 config.StringVariable("foo"),
}

var testConfigResourcePoolVarsMaxUpdated = func() config.Variables {
	updatedConfig := config.Variables{}
	maps.Copy(updatedConfig, testConfigResourcePoolVarsMax)
	updatedConfig["performance_class"] = config.StringVariable("Premium")
	updatedConfig["snapshots_are_visible"] = config.BoolVariable(false)
	updatedConfig["size_gigabytes"] = config.IntegerVariable(1024)
	updatedConfig["ip_acl"] = config.ListVariable(config.StringVariable("172.17.0.0/24"), config.StringVariable("172.17.0.250/32"))
	updatedConfig["label"] = config.StringVariable("bar")

	return updatedConfig
}

// Share - MIN

var testConfigShareVarsMin = config.Variables{
	"project_id":                 config.StringVariable(testutil.ProjectId),
	"name":                       config.StringVariable("tf-acc-" + acctest.RandStringFromCharSet(8, acctest.CharSetAlpha)),
	"resource_pool_name":         config.StringVariable("tf-acc-" + acctest.RandStringFromCharSet(8, acctest.CharSetAlpha)),
	"space_hard_limit_gigabytes": config.IntegerVariable(42),
}

var testConfigShareVarsMinUpdated = func() config.Variables {
	updatedConfig := config.Variables{}
	maps.Copy(updatedConfig, testConfigShareVarsMin)
	updatedConfig["space_hard_limit_gigabytes"] = config.IntegerVariable(50)
	return updatedConfig
}

// Share - MAX

var testConfigShareVarsMax = config.Variables{
	"project_id":                 config.StringVariable(testutil.ProjectId),
	"name":                       config.StringVariable("tf-acc-" + acctest.RandStringFromCharSet(8, acctest.CharSetAlpha)),
	"region":                     config.StringVariable(testutil.Region),
	"resource_pool_name":         config.StringVariable("tf-acc-" + acctest.RandStringFromCharSet(8, acctest.CharSetAlpha)),
	"space_hard_limit_gigabytes": config.IntegerVariable(42),
	"export_policy_name":         config.StringVariable("tf-acc-" + acctest.RandStringFromCharSet(8, acctest.CharSetAlpha)),
	"label":                      config.StringVariable("foo"),
}

var testConfigShareVarsMaxUpdated = func() config.Variables {
	updatedConfig := config.Variables{}
	maps.Copy(updatedConfig, testConfigShareVarsMax)
	updatedConfig["space_hard_limit_gigabytes"] = config.IntegerVariable(50)
	updatedConfig["label"] = config.StringVariable("bar")

	return updatedConfig
}

// Project lock - MIN

var testConfigProjectLockVarsMin = config.Variables{
	"project_id": config.StringVariable(testutil.ProjectId),
}

// NFS Server - MIN

var testConfigNFSServerVarsMin = config.Variables{
	"organization_id":      config.StringVariable(testutil.OrganizationId),
	"service_account_mail": config.StringVariable(testutil.TestProjectServiceAccountEmail),
	"setup_name":           config.StringVariable("tf-acc-nfs-min-" + acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)),
	"name":                 config.StringVariable("tf-acc-" + acctest.RandStringFromCharSet(8, acctest.CharSetAlpha)),
	"availability_zone":    config.StringVariable("eu01-m"),
}

var testConfigNFSServerVarsMinUpdated = func() config.Variables {
	updatedConfig := config.Variables{}
	maps.Copy(updatedConfig, testConfigNFSServerVarsMin)
	updatedConfig["name"] = config.StringVariable(fmt.Sprintf("%s-updated", testutil.ConvertConfigVariable(updatedConfig["name"])))

	return updatedConfig
}

// NFS Server - MAX

var testConfigNFSServerVarsMax = config.Variables{
	"organization_id":      config.StringVariable(testutil.OrganizationId),
	"service_account_mail": config.StringVariable(testutil.TestProjectServiceAccountEmail),
	"setup_name":           config.StringVariable("tf-acc-nfs-max-" + acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)),
	"region":               config.StringVariable(testutil.Region),
	"name":                 config.StringVariable("tf-acc-" + acctest.RandStringFromCharSet(8, acctest.CharSetAlpha)),
	"availability_zone":    config.StringVariable("eu01-m"),
	"description":          config.StringVariable("Acceptance test NFS server"),
	"label":                config.StringVariable("foo"),
}

var testConfigNFSServerVarsMaxUpdated = func() config.Variables {
	updatedConfig := config.Variables{}
	maps.Copy(updatedConfig, testConfigNFSServerVarsMax)
	updatedConfig["name"] = config.StringVariable(fmt.Sprintf("%s-updated", testutil.ConvertConfigVariable(updatedConfig["name"])))
	updatedConfig["description"] = config.StringVariable("Updated acceptance test NFS server")
	updatedConfig["label"] = config.StringVariable("bar")

	return updatedConfig
}

func TestAccExportPolicyMin(t *testing.T) {
	testutil.PrintMetadata(t, testutil.AccTestMetadata{
		ProductId: productId,
	})

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testutil.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckDestroy,
		Steps: []resource.TestStep{
			// Creation
			{
				ConfigVariables: testConfigExportPolicyVarsMin,
				Config:          fmt.Sprintf("%s\n%s", testutil.NewConfigBuilder().BuildProviderConfig(), resourceExportPolicyMinConfig),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "project_id", testutil.ProjectId),
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "region", testutil.Region),
					resource.TestCheckResourceAttrSet("stackit_sfs_export_policy.exportpolicy", "id"),
					resource.TestCheckResourceAttrSet("stackit_sfs_export_policy.exportpolicy", "policy_id"),
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "name", testutil.ConvertConfigVariable(testConfigExportPolicyVarsMin["name"])),

					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "rules.#", "0"),
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "labels.%", "0"),
				),
			},
			// Data source
			{
				ConfigVariables: testConfigExportPolicyVarsMin,
				Config: fmt.Sprintf(`
					%s
					%s

					data "stackit_sfs_export_policy" "policy_data_test" {
					  project_id = stackit_sfs_export_policy.exportpolicy.project_id
					  policy_id  = stackit_sfs_export_policy.exportpolicy.policy_id
					}
					`,
					testutil.NewConfigBuilder().BuildProviderConfig(), resourceExportPolicyMinConfig,
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.stackit_sfs_export_policy.policy_data_test", "project_id", testutil.ProjectId),
					resource.TestCheckResourceAttr("data.stackit_sfs_export_policy.policy_data_test", "region", testutil.Region),
					resource.TestCheckResourceAttrPair(
						"data.stackit_sfs_export_policy.policy_data_test", "id",
						"stackit_sfs_export_policy.exportpolicy", "id",
					),
					resource.TestCheckResourceAttrPair(
						"data.stackit_sfs_export_policy.policy_data_test", "policy_id",
						"stackit_sfs_export_policy.exportpolicy", "policy_id",
					),
					resource.TestCheckResourceAttr("data.stackit_sfs_export_policy.policy_data_test", "name", testutil.ConvertConfigVariable(testConfigExportPolicyVarsMin["name"])),

					resource.TestCheckResourceAttr("data.stackit_sfs_export_policy.policy_data_test", "labels.%", "0"),
					resource.TestCheckResourceAttr("data.stackit_sfs_export_policy.policy_data_test", "rules.#", "0"),
				),
			},
			// Import
			{
				ConfigVariables: testConfigExportPolicyVarsMin,
				ResourceName:    "stackit_sfs_export_policy.exportpolicy",
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					r, ok := s.RootModule().Resources["stackit_sfs_export_policy.exportpolicy"]
					if !ok {
						return "", fmt.Errorf("couldn't find resource stackit_sfs_export_policy.exportpolicy")
					}

					policyId, ok := r.Primary.Attributes["policy_id"]
					if !ok {
						return "", fmt.Errorf("couldn't find attribute policy_id")
					}

					return fmt.Sprintf("%s,%s,%s", testutil.ProjectId, testutil.Region, policyId), nil
				},
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update
			{
				ConfigVariables: testConfigExportPolicyVarsMinUpdated(),
				Config:          fmt.Sprintf("%s\n%s", testutil.NewConfigBuilder().BuildProviderConfig(), resourceExportPolicyMinConfig),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("stackit_sfs_export_policy.exportpolicy", plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "project_id", testutil.ProjectId),
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "region", testutil.Region),
					resource.TestCheckResourceAttrSet("stackit_sfs_export_policy.exportpolicy", "id"),
					resource.TestCheckResourceAttrSet("stackit_sfs_export_policy.exportpolicy", "policy_id"),
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "name", testutil.ConvertConfigVariable(testConfigExportPolicyVarsMinUpdated()["name"])),

					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "labels.%", "0"),
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "rules.#", "0"),
				),
			},
			// Deletion is done by the framework implicitly
		},
	})
}

func TestAccExportPolicyMax(t *testing.T) {
	testutil.PrintMetadata(t, testutil.AccTestMetadata{
		ProductId: productId,
	})

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testutil.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckDestroy,
		Steps: []resource.TestStep{
			// Creation
			{
				ConfigVariables: testConfigExportPolicyVarsMax,
				Config:          fmt.Sprintf("%s\n%s", testutil.NewConfigBuilder().BuildProviderConfig(), resourceExportPolicyMaxConfig),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "project_id", testutil.ProjectId),
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "region", testutil.Region),
					resource.TestCheckResourceAttrSet("stackit_sfs_export_policy.exportpolicy", "id"),
					resource.TestCheckResourceAttrSet("stackit_sfs_export_policy.exportpolicy", "policy_id"),
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "name", testutil.ConvertConfigVariable(testConfigExportPolicyVarsMax["name"])),

					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "rules.#", "2"),
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "rules.0.description", testutil.ConvertConfigVariable(testConfigExportPolicyVarsMax["first_rule_description"])),
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "rules.0.order", "1"),
					testutil.CheckListAttr("stackit_sfs_export_policy.exportpolicy", "rules.0.ip_acl", testConfigExportPolicyVarsMax["first_rule_ip_acl"]),
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "rules.0.read_only", "false"), // default value
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "rules.0.set_uuid", testutil.ConvertConfigVariable(testConfigExportPolicyVarsMax["first_rule_set_uuid"])),
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "rules.0.super_user", "true"), // default value

					resource.TestCheckNoResourceAttr("stackit_sfs_export_policy.exportpolicy", "rules.1.description"),
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "rules.1.order", "2"),
					testutil.CheckListAttr("stackit_sfs_export_policy.exportpolicy", "rules.1.ip_acl", testConfigExportPolicyVarsMax["second_rule_ip_acl"]),
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "rules.1.read_only", testutil.ConvertConfigVariable(testConfigExportPolicyVarsMax["second_rule_read_only"])),
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "rules.1.set_uuid", "false"), // default value
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "rules.1.super_user", testutil.ConvertConfigVariable(testConfigExportPolicyVarsMax["second_rule_super_user"])),
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "labels.%", "1"),
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "labels.label", testutil.ConvertConfigVariable(testConfigExportPolicyVarsMax["label"])),
				),
			},
			// Data source
			{
				ConfigVariables: testConfigExportPolicyVarsMax,
				Config: fmt.Sprintf(`
					%s
					%s

					data "stackit_sfs_export_policy" "policy_data_test" {
					  project_id = stackit_sfs_export_policy.exportpolicy.project_id
					  policy_id  = stackit_sfs_export_policy.exportpolicy.policy_id
					}
					`,
					testutil.NewConfigBuilder().BuildProviderConfig(), resourceExportPolicyMaxConfig,
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.stackit_sfs_export_policy.policy_data_test", "project_id", testutil.ProjectId),
					resource.TestCheckResourceAttr("data.stackit_sfs_export_policy.policy_data_test", "region", testutil.Region),
					resource.TestCheckResourceAttrPair(
						"data.stackit_sfs_export_policy.policy_data_test", "id",
						"stackit_sfs_export_policy.exportpolicy", "id",
					),
					resource.TestCheckResourceAttrPair(
						"data.stackit_sfs_export_policy.policy_data_test", "policy_id",
						"stackit_sfs_export_policy.exportpolicy", "policy_id",
					),
					resource.TestCheckResourceAttr("data.stackit_sfs_export_policy.policy_data_test", "name", testutil.ConvertConfigVariable(testConfigExportPolicyVarsMax["name"])),

					resource.TestCheckResourceAttr("data.stackit_sfs_export_policy.policy_data_test", "rules.#", "2"),
					resource.TestCheckResourceAttr("data.stackit_sfs_export_policy.policy_data_test", "rules.0.description", testutil.ConvertConfigVariable(testConfigExportPolicyVarsMax["first_rule_description"])),
					resource.TestCheckResourceAttr("data.stackit_sfs_export_policy.policy_data_test", "rules.0.order", "1"),
					testutil.CheckListAttr("data.stackit_sfs_export_policy.policy_data_test", "rules.0.ip_acl", testConfigExportPolicyVarsMax["first_rule_ip_acl"]),
					resource.TestCheckResourceAttr("data.stackit_sfs_export_policy.policy_data_test", "rules.0.read_only", "false"), // default value
					resource.TestCheckResourceAttr("data.stackit_sfs_export_policy.policy_data_test", "rules.0.set_uuid", testutil.ConvertConfigVariable(testConfigExportPolicyVarsMax["first_rule_set_uuid"])),
					resource.TestCheckResourceAttr("data.stackit_sfs_export_policy.policy_data_test", "rules.0.super_user", "true"), // default value

					resource.TestCheckNoResourceAttr("data.stackit_sfs_export_policy.policy_data_test", "rules.1.description"),
					resource.TestCheckResourceAttr("data.stackit_sfs_export_policy.policy_data_test", "rules.1.order", "2"),
					testutil.CheckListAttr("data.stackit_sfs_export_policy.policy_data_test", "rules.1.ip_acl", testConfigExportPolicyVarsMax["second_rule_ip_acl"]),
					resource.TestCheckResourceAttr("data.stackit_sfs_export_policy.policy_data_test", "rules.1.read_only", testutil.ConvertConfigVariable(testConfigExportPolicyVarsMax["second_rule_read_only"])),
					resource.TestCheckResourceAttr("data.stackit_sfs_export_policy.policy_data_test", "rules.1.set_uuid", "false"), // default value
					resource.TestCheckResourceAttr("data.stackit_sfs_export_policy.policy_data_test", "rules.1.super_user", testutil.ConvertConfigVariable(testConfigExportPolicyVarsMax["second_rule_super_user"])),
					resource.TestCheckResourceAttr("data.stackit_sfs_export_policy.policy_data_test", "labels.%", "1"),
					resource.TestCheckResourceAttr("data.stackit_sfs_export_policy.policy_data_test", "labels.label", testutil.ConvertConfigVariable(testConfigExportPolicyVarsMax["label"])),
				),
			},
			// Import
			{
				ConfigVariables: testConfigExportPolicyVarsMax,
				ResourceName:    "stackit_sfs_export_policy.exportpolicy",
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					r, ok := s.RootModule().Resources["stackit_sfs_export_policy.exportpolicy"]
					if !ok {
						return "", fmt.Errorf("couldn't find resource stackit_sfs_export_policy.exportpolicy")
					}

					policyId, ok := r.Primary.Attributes["policy_id"]
					if !ok {
						return "", fmt.Errorf("couldn't find attribute policy_id")
					}

					return fmt.Sprintf("%s,%s,%s", testutil.ProjectId, testutil.Region, policyId), nil
				},
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update
			{
				ConfigVariables: testConfigExportPolicyVarsMaxUpdated(),
				Config:          fmt.Sprintf("%s\n%s", testutil.NewConfigBuilder().BuildProviderConfig(), resourceExportPolicyMaxConfig),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("stackit_sfs_export_policy.exportpolicy", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "project_id", testutil.ProjectId),
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "region", testutil.Region),
					resource.TestCheckResourceAttrSet("stackit_sfs_export_policy.exportpolicy", "id"),
					resource.TestCheckResourceAttrSet("stackit_sfs_export_policy.exportpolicy", "policy_id"),
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "name", testutil.ConvertConfigVariable(testConfigExportPolicyVarsMaxUpdated()["name"])),

					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "rules.#", "2"),
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "rules.0.description", testutil.ConvertConfigVariable(testConfigExportPolicyVarsMaxUpdated()["first_rule_description"])),
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "rules.0.order", "1"),
					testutil.CheckListAttr("stackit_sfs_export_policy.exportpolicy", "rules.0.ip_acl", testConfigExportPolicyVarsMaxUpdated()["first_rule_ip_acl"]),
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "rules.0.read_only", "false"), // default value
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "rules.0.set_uuid", testutil.ConvertConfigVariable(testConfigExportPolicyVarsMaxUpdated()["first_rule_set_uuid"])),
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "rules.0.super_user", "true"), // default value

					resource.TestCheckNoResourceAttr("stackit_sfs_export_policy.exportpolicy", "rules.1.description"),
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "rules.1.order", "2"),
					testutil.CheckListAttr("stackit_sfs_export_policy.exportpolicy", "rules.1.ip_acl", testConfigExportPolicyVarsMaxUpdated()["second_rule_ip_acl"]),
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "rules.1.read_only", testutil.ConvertConfigVariable(testConfigExportPolicyVarsMaxUpdated()["second_rule_read_only"])),
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "rules.1.set_uuid", "false"), // default value
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "rules.1.super_user", testutil.ConvertConfigVariable(testConfigExportPolicyVarsMaxUpdated()["second_rule_super_user"])),
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "labels.%", "1"),
					resource.TestCheckResourceAttr("stackit_sfs_export_policy.exportpolicy", "labels.label", testutil.ConvertConfigVariable(testConfigExportPolicyVarsMaxUpdated()["label"])),
				),
			},
			// Deletion is done by the framework implicitly
		},
	})
}

func TestAccResourcePoolResourceMin(t *testing.T) {
	testutil.PrintMetadata(t, testutil.AccTestMetadata{
		ProductId: productId,
	})

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testutil.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckDestroy,
		Steps: []resource.TestStep{
			// Creation
			{
				ConfigVariables: testConfigResourcePoolVarsMin,
				Config:          fmt.Sprintf("%s\n%s", testutil.NewConfigBuilder().BuildProviderConfig(), resourceResourcePoolMinConfig),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "project_id", testutil.ProjectId),
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "region", testutil.Region),
					resource.TestCheckResourceAttrSet("stackit_sfs_resource_pool.resourcepool", "id"),
					resource.TestCheckResourceAttrSet("stackit_sfs_resource_pool.resourcepool", "resource_pool_id"),
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "name", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMin["name"])),
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "availability_zone", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMin["availability_zone"])),
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "performance_class", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMin["performance_class"])),
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "size_gigabytes", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMin["size_gigabytes"])),
					testutil.CheckListAttr("stackit_sfs_resource_pool.resourcepool", "ip_acl", testConfigResourcePoolVarsMin["ip_acl"]),
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "snapshots_are_visible", "false"),
					resource.TestCheckNoResourceAttr("stackit_sfs_resource_pool.resourcepool", "snapshot_policy"),
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "labels.%", "0"),
				),
			},
			// Data source
			{
				ConfigVariables: testConfigResourcePoolVarsMin,
				Config: fmt.Sprintf(`
					%s
					%s

					data "stackit_sfs_resource_pool" "resource_pool_ds" {
					  project_id       = stackit_sfs_resource_pool.resourcepool.project_id
					  resource_pool_id = stackit_sfs_resource_pool.resourcepool.resource_pool_id
					}
					`,
					testutil.NewConfigBuilder().BuildProviderConfig(), resourceResourcePoolMinConfig,
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.stackit_sfs_resource_pool.resource_pool_ds", "project_id", testutil.ProjectId),
					resource.TestCheckResourceAttr("data.stackit_sfs_resource_pool.resource_pool_ds", "region", testutil.Region),
					resource.TestCheckResourceAttrPair(
						"data.stackit_sfs_resource_pool.resource_pool_ds", "id",
						"stackit_sfs_resource_pool.resourcepool", "id",
					),
					resource.TestCheckResourceAttrPair(
						"data.stackit_sfs_resource_pool.resource_pool_ds", "resource_pool_id",
						"stackit_sfs_resource_pool.resourcepool", "resource_pool_id",
					),
					resource.TestCheckResourceAttr("data.stackit_sfs_resource_pool.resource_pool_ds", "name", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMin["name"])),
					resource.TestCheckResourceAttr("data.stackit_sfs_resource_pool.resource_pool_ds", "availability_zone", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMin["availability_zone"])),
					resource.TestCheckResourceAttr("data.stackit_sfs_resource_pool.resource_pool_ds", "performance_class", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMin["performance_class"])),
					resource.TestCheckResourceAttr("data.stackit_sfs_resource_pool.resource_pool_ds", "size_gigabytes", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMin["size_gigabytes"])),
					testutil.CheckListAttr("data.stackit_sfs_resource_pool.resource_pool_ds", "ip_acl", testConfigResourcePoolVarsMin["ip_acl"]),
					resource.TestCheckResourceAttr("data.stackit_sfs_resource_pool.resource_pool_ds", "snapshots_are_visible", "false"),
					resource.TestCheckNoResourceAttr("data.stackit_sfs_resource_pool.resource_pool_ds", "snapshot_policy"),
					resource.TestCheckResourceAttr("data.stackit_sfs_resource_pool.resource_pool_ds", "labels.%", "0"),
				),
			},
			// Import
			{
				ConfigVariables: testConfigResourcePoolVarsMin,
				ResourceName:    "stackit_sfs_resource_pool.resourcepool",
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					res, found := s.RootModule().Resources["stackit_sfs_resource_pool.resourcepool"]
					if !found {
						return "", fmt.Errorf("could not find resource stackit_sfs_resource_pool.resourcepool")
					}

					resourcepoolId, ok := res.Primary.Attributes["resource_pool_id"]
					if !ok {
						return "", fmt.Errorf("resource pool id attribute not found")
					}

					return testutil.ProjectId + "," + testutil.Region + "," + resourcepoolId, nil
				},
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update
			{
				ConfigVariables: testConfigResourcePoolVarsMinUpdated(),
				Config:          fmt.Sprintf("%s\n%s", testutil.NewConfigBuilder().BuildProviderConfig(), resourceResourcePoolMinConfig),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("stackit_sfs_resource_pool.resourcepool", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "project_id", testutil.ProjectId),
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "region", testutil.Region),
					resource.TestCheckResourceAttrSet("stackit_sfs_resource_pool.resourcepool", "id"),
					resource.TestCheckResourceAttrSet("stackit_sfs_resource_pool.resourcepool", "resource_pool_id"),
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "name", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMinUpdated()["name"])),
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "availability_zone", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMinUpdated()["availability_zone"])),
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "performance_class", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMinUpdated()["performance_class"])),
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "size_gigabytes", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMinUpdated()["size_gigabytes"])),
					testutil.CheckListAttr("stackit_sfs_resource_pool.resourcepool", "ip_acl", testConfigResourcePoolVarsMinUpdated()["ip_acl"]),
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "snapshots_are_visible", "false"),
					resource.TestCheckNoResourceAttr("stackit_sfs_resource_pool.resourcepool", "snapshot_policy"),
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "labels.%", "0"),
				),
			},
			// Deletion is done by the framework implicitly
		},
	})
}

func TestAccResourcePoolResourceMax(t *testing.T) {
	testutil.PrintMetadata(t, testutil.AccTestMetadata{
		ProductId: productId,
	})

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testutil.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckDestroy,
		Steps: []resource.TestStep{
			// Creation
			{
				ConfigVariables: testConfigResourcePoolVarsMax,
				Config:          fmt.Sprintf("%s\n%s", testutil.NewConfigBuilder().BuildProviderConfig(), resourceResourcePoolMaxConfig),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "project_id", testutil.ProjectId),
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "region", testutil.Region),
					resource.TestCheckResourceAttrSet("stackit_sfs_resource_pool.resourcepool", "id"),
					resource.TestCheckResourceAttrSet("stackit_sfs_resource_pool.resourcepool", "resource_pool_id"),
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "name", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMax["name"])),
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "availability_zone", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMax["availability_zone"])),
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "performance_class", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMax["performance_class"])),
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "size_gigabytes", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMax["size_gigabytes"])),
					testutil.CheckListAttr("stackit_sfs_resource_pool.resourcepool", "ip_acl", testConfigResourcePoolVarsMax["ip_acl"]),
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "snapshots_are_visible", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMax["snapshots_are_visible"])),
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "snapshot_policy.id", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMax["snapshot_policy_id"])),
					resource.TestCheckResourceAttrSet("stackit_sfs_resource_pool.resourcepool", "snapshot_policy.name"),
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "labels.%", "1"),
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "labels.label", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMax["label"])),
				),
			},
			// Data source
			{
				ConfigVariables: testConfigResourcePoolVarsMax,
				Config: fmt.Sprintf(`
					%s
					%s

					data "stackit_sfs_resource_pool" "resource_pool_ds" {
					  project_id       = stackit_sfs_resource_pool.resourcepool.project_id
					  resource_pool_id = stackit_sfs_resource_pool.resourcepool.resource_pool_id

					  timeouts = {
					    read = "20m"
					  }
					}
					`,
					testutil.NewConfigBuilder().BuildProviderConfig(), resourceResourcePoolMaxConfig,
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.stackit_sfs_resource_pool.resource_pool_ds", "project_id", testutil.ProjectId),
					resource.TestCheckResourceAttr("data.stackit_sfs_resource_pool.resource_pool_ds", "region", testutil.Region),
					resource.TestCheckResourceAttrPair(
						"data.stackit_sfs_resource_pool.resource_pool_ds", "id",
						"stackit_sfs_resource_pool.resourcepool", "id",
					),
					resource.TestCheckResourceAttrPair(
						"data.stackit_sfs_resource_pool.resource_pool_ds", "resource_pool_id",
						"stackit_sfs_resource_pool.resourcepool", "resource_pool_id",
					),
					resource.TestCheckResourceAttr("data.stackit_sfs_resource_pool.resource_pool_ds", "name", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMax["name"])),
					resource.TestCheckResourceAttr("data.stackit_sfs_resource_pool.resource_pool_ds", "availability_zone", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMax["availability_zone"])),
					resource.TestCheckResourceAttr("data.stackit_sfs_resource_pool.resource_pool_ds", "performance_class", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMax["performance_class"])),
					resource.TestCheckResourceAttr("data.stackit_sfs_resource_pool.resource_pool_ds", "size_gigabytes", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMax["size_gigabytes"])),
					testutil.CheckListAttr("data.stackit_sfs_resource_pool.resource_pool_ds", "ip_acl", testConfigResourcePoolVarsMax["ip_acl"]),
					resource.TestCheckResourceAttr("data.stackit_sfs_resource_pool.resource_pool_ds", "snapshots_are_visible", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMax["snapshots_are_visible"])),
					resource.TestCheckResourceAttr("data.stackit_sfs_resource_pool.resource_pool_ds", "snapshot_policy.id", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMax["snapshot_policy_id"])),
					resource.TestCheckResourceAttrPair(
						"data.stackit_sfs_resource_pool.resource_pool_ds", "snapshot_policy.name",
						"stackit_sfs_resource_pool.resourcepool", "snapshot_policy.name",
					),
					resource.TestCheckResourceAttr("data.stackit_sfs_resource_pool.resource_pool_ds", "labels.%", "1"),
					resource.TestCheckResourceAttr("data.stackit_sfs_resource_pool.resource_pool_ds", "labels.label", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMax["label"])),
				),
			},
			// Import
			{
				ConfigVariables: testConfigResourcePoolVarsMax,
				ResourceName:    "stackit_sfs_resource_pool.resourcepool",
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					res, found := s.RootModule().Resources["stackit_sfs_resource_pool.resourcepool"]
					if !found {
						return "", fmt.Errorf("could not find resource stackit_sfs_resource_pool.resourcepool")
					}

					resourcepoolId, ok := res.Primary.Attributes["resource_pool_id"]
					if !ok {
						return "", fmt.Errorf("resource pool id attribute not found")
					}

					return testutil.ProjectId + "," + testutil.Region + "," + resourcepoolId, nil
				},
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update
			{
				ConfigVariables: testConfigResourcePoolVarsMaxUpdated(),
				Config:          fmt.Sprintf("%s\n%s", testutil.NewConfigBuilder().BuildProviderConfig(), resourceResourcePoolMaxConfig),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("stackit_sfs_resource_pool.resourcepool", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "project_id", testutil.ProjectId),
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "region", testutil.Region),
					resource.TestCheckResourceAttrSet("stackit_sfs_resource_pool.resourcepool", "id"),
					resource.TestCheckResourceAttrSet("stackit_sfs_resource_pool.resourcepool", "resource_pool_id"),
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "name", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMaxUpdated()["name"])),
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "availability_zone", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMaxUpdated()["availability_zone"])),
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "performance_class", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMaxUpdated()["performance_class"])),
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "size_gigabytes", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMaxUpdated()["size_gigabytes"])),
					testutil.CheckListAttr("stackit_sfs_resource_pool.resourcepool", "ip_acl", testConfigResourcePoolVarsMaxUpdated()["ip_acl"]),
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "snapshots_are_visible", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMaxUpdated()["snapshots_are_visible"])),
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "snapshot_policy.id", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMax["snapshot_policy_id"])),
					resource.TestCheckResourceAttrSet("stackit_sfs_resource_pool.resourcepool", "snapshot_policy.name"),
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "labels.%", "1"),
					resource.TestCheckResourceAttr("stackit_sfs_resource_pool.resourcepool", "labels.label", testutil.ConvertConfigVariable(testConfigResourcePoolVarsMaxUpdated()["label"])),
				),
			},
			// Deletion is done by the framework implicitly
		},
	})
}

func TestAccShareResourceMin(t *testing.T) {
	testutil.PrintMetadata(t, testutil.AccTestMetadata{
		ProductId: productId,
	})

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testutil.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckDestroy,
		Steps: []resource.TestStep{
			// Creation
			{
				ConfigVariables: testConfigShareVarsMin,
				Config:          fmt.Sprintf("%s\n%s", testutil.NewConfigBuilder().BuildProviderConfig(), resourceShareMinConfig),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("stackit_sfs_share.share", "project_id", testutil.ProjectId),
					resource.TestCheckResourceAttr("stackit_sfs_share.share", "region", testutil.Region),
					resource.TestCheckResourceAttrSet("stackit_sfs_share.share", "id"),
					resource.TestCheckResourceAttrSet("stackit_sfs_share.share", "share_id"),
					resource.TestCheckResourceAttrPair(
						"stackit_sfs_share.share", "resource_pool_id",
						"stackit_sfs_resource_pool.resourcepool", "resource_pool_id",
					),
					resource.TestCheckResourceAttr("stackit_sfs_share.share", "name", testutil.ConvertConfigVariable(testConfigShareVarsMin["name"])),
					resource.TestCheckResourceAttr("stackit_sfs_share.share", "space_hard_limit_gigabytes", testutil.ConvertConfigVariable(testConfigShareVarsMin["space_hard_limit_gigabytes"])),
					resource.TestCheckNoResourceAttr("stackit_sfs_share.share", "export_policy"),
					resource.TestCheckResourceAttrSet("stackit_sfs_share.share", "mount_path"),
					resource.TestCheckResourceAttr("stackit_sfs_share.share", "labels.%", "0"),
				),
			},
			// Data source
			{
				ConfigVariables: testConfigShareVarsMin,
				Config: fmt.Sprintf(`
					%s
					%s

					data "stackit_sfs_share" "share_ds" {
					  project_id       = stackit_sfs_resource_pool.resourcepool.project_id
					  resource_pool_id = stackit_sfs_resource_pool.resourcepool.resource_pool_id
					  share_id         = stackit_sfs_share.share.share_id
					}
					`,
					testutil.NewConfigBuilder().BuildProviderConfig(), resourceShareMinConfig,
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.stackit_sfs_share.share_ds", "project_id", testutil.ProjectId),
					resource.TestCheckResourceAttr("data.stackit_sfs_share.share_ds", "region", testutil.Region),
					resource.TestCheckResourceAttrPair(
						"data.stackit_sfs_share.share_ds", "id",
						"stackit_sfs_share.share", "id",
					),
					resource.TestCheckResourceAttrPair(
						"data.stackit_sfs_share.share_ds", "share_id",
						"stackit_sfs_share.share", "share_id",
					),
					resource.TestCheckResourceAttrPair(
						"data.stackit_sfs_share.share_ds", "resource_pool_id",
						"stackit_sfs_resource_pool.resourcepool", "resource_pool_id",
					),
					resource.TestCheckResourceAttr("data.stackit_sfs_share.share_ds", "name", testutil.ConvertConfigVariable(testConfigShareVarsMin["name"])),
					resource.TestCheckResourceAttr("data.stackit_sfs_share.share_ds", "space_hard_limit_gigabytes", testutil.ConvertConfigVariable(testConfigShareVarsMin["space_hard_limit_gigabytes"])),
					resource.TestCheckNoResourceAttr("data.stackit_sfs_share.share_ds", "export_policy"),
					resource.TestCheckResourceAttrSet("data.stackit_sfs_share.share_ds", "mount_path"),
					resource.TestCheckResourceAttr("data.stackit_sfs_share.share_ds", "labels.%", "0"),
				),
			},
			// Import
			{
				ConfigVariables: testConfigShareVarsMin,
				ResourceName:    "stackit_sfs_share.share",
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					res, found := s.RootModule().Resources["stackit_sfs_share.share"]
					if !found {
						return "", fmt.Errorf("could not find resource stackit_sfs_share.share")
					}

					resourcepoolId, ok := res.Primary.Attributes["resource_pool_id"]
					if !ok {
						return "", fmt.Errorf("resource pool id attribute not found")
					}

					shareId, ok := res.Primary.Attributes["share_id"]
					if !ok {
						return "", fmt.Errorf("share id attribute not found")
					}

					return testutil.ProjectId + "," + testutil.Region + "," + resourcepoolId + "," + shareId, nil
				},
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update
			{
				ConfigVariables: testConfigShareVarsMinUpdated(),
				Config:          fmt.Sprintf("%s\n%s", testutil.NewConfigBuilder().BuildProviderConfig(), resourceShareMinConfig),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("stackit_sfs_share.share", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("stackit_sfs_share.share", "project_id", testutil.ProjectId),
					resource.TestCheckResourceAttr("stackit_sfs_share.share", "region", testutil.Region),
					resource.TestCheckResourceAttrSet("stackit_sfs_share.share", "id"),
					resource.TestCheckResourceAttrSet("stackit_sfs_share.share", "share_id"),
					resource.TestCheckResourceAttrPair(
						"stackit_sfs_share.share", "resource_pool_id",
						"stackit_sfs_resource_pool.resourcepool", "resource_pool_id",
					),
					resource.TestCheckResourceAttr("stackit_sfs_share.share", "name", testutil.ConvertConfigVariable(testConfigShareVarsMinUpdated()["name"])),
					resource.TestCheckResourceAttr("stackit_sfs_share.share", "space_hard_limit_gigabytes", testutil.ConvertConfigVariable(testConfigShareVarsMinUpdated()["space_hard_limit_gigabytes"])),
					resource.TestCheckNoResourceAttr("stackit_sfs_share.share", "export_policy"),
					resource.TestCheckResourceAttrSet("stackit_sfs_share.share", "mount_path"),
					resource.TestCheckResourceAttr("stackit_sfs_share.share", "labels.%", "0"),
				),
			},
			// Deletion is done by the framework implicitly
		},
	})
}

func TestAccShareResourceMax(t *testing.T) {
	testutil.PrintMetadata(t, testutil.AccTestMetadata{
		ProductId: productId,
	})

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testutil.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckDestroy,
		Steps: []resource.TestStep{
			// Creation
			{
				ConfigVariables: testConfigShareVarsMax,
				Config:          fmt.Sprintf("%s\n%s", testutil.NewConfigBuilder().BuildProviderConfig(), resourceShareMaxConfig),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("stackit_sfs_share.share", "project_id", testutil.ProjectId),
					resource.TestCheckResourceAttr("stackit_sfs_share.share", "region", testutil.Region),
					resource.TestCheckResourceAttrSet("stackit_sfs_share.share", "id"),
					resource.TestCheckResourceAttrSet("stackit_sfs_share.share", "share_id"),
					resource.TestCheckResourceAttrPair(
						"stackit_sfs_share.share", "resource_pool_id",
						"stackit_sfs_resource_pool.resourcepool", "resource_pool_id",
					),
					resource.TestCheckResourceAttr("stackit_sfs_share.share", "name", testutil.ConvertConfigVariable(testConfigShareVarsMax["name"])),
					resource.TestCheckResourceAttr("stackit_sfs_share.share", "space_hard_limit_gigabytes", testutil.ConvertConfigVariable(testConfigShareVarsMax["space_hard_limit_gigabytes"])),
					resource.TestCheckResourceAttrPair(
						"stackit_sfs_share.share", "export_policy",
						"stackit_sfs_export_policy.exportpolicy", "name",
					),
					resource.TestCheckResourceAttrSet("stackit_sfs_share.share", "mount_path"),
					resource.TestCheckResourceAttr("stackit_sfs_share.share", "labels.%", "1"),
					resource.TestCheckResourceAttr("stackit_sfs_share.share", "labels.label", testutil.ConvertConfigVariable(testConfigShareVarsMax["label"])),
				),
			},
			// Data source
			{
				ConfigVariables: testConfigShareVarsMax,
				Config: fmt.Sprintf(`
					%s
					%s

					data "stackit_sfs_share" "share_ds" {
					  project_id       = stackit_sfs_resource_pool.resourcepool.project_id
					  resource_pool_id = stackit_sfs_resource_pool.resourcepool.resource_pool_id
					  share_id         = stackit_sfs_share.share.share_id
					}
					`,
					testutil.NewConfigBuilder().BuildProviderConfig(), resourceShareMaxConfig,
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.stackit_sfs_share.share_ds", "project_id", testutil.ProjectId),
					resource.TestCheckResourceAttr("data.stackit_sfs_share.share_ds", "region", testutil.Region),
					resource.TestCheckResourceAttrPair(
						"data.stackit_sfs_share.share_ds", "id",
						"stackit_sfs_share.share", "id",
					),
					resource.TestCheckResourceAttrPair(
						"data.stackit_sfs_share.share_ds", "share_id",
						"stackit_sfs_share.share", "share_id",
					),
					resource.TestCheckResourceAttrPair(
						"data.stackit_sfs_share.share_ds", "resource_pool_id",
						"stackit_sfs_resource_pool.resourcepool", "resource_pool_id",
					),
					resource.TestCheckResourceAttr("data.stackit_sfs_share.share_ds", "name", testutil.ConvertConfigVariable(testConfigShareVarsMax["name"])),
					resource.TestCheckResourceAttr("data.stackit_sfs_share.share_ds", "space_hard_limit_gigabytes", testutil.ConvertConfigVariable(testConfigShareVarsMax["space_hard_limit_gigabytes"])),
					resource.TestCheckResourceAttrPair(
						"data.stackit_sfs_share.share_ds", "export_policy",
						"stackit_sfs_export_policy.exportpolicy", "name",
					),
					resource.TestCheckResourceAttrSet("data.stackit_sfs_share.share_ds", "mount_path"),
					resource.TestCheckResourceAttr("data.stackit_sfs_share.share_ds", "labels.%", "1"),
					resource.TestCheckResourceAttr("data.stackit_sfs_share.share_ds", "labels.label", testutil.ConvertConfigVariable(testConfigShareVarsMax["label"])),
				),
			},
			// Import
			{
				ConfigVariables: testConfigShareVarsMax,
				ResourceName:    "stackit_sfs_share.share",
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					res, found := s.RootModule().Resources["stackit_sfs_share.share"]
					if !found {
						return "", fmt.Errorf("could not find resource stackit_sfs_share.share")
					}

					resourcepoolId, ok := res.Primary.Attributes["resource_pool_id"]
					if !ok {
						return "", fmt.Errorf("resource pool id attribute not found")
					}

					shareId, ok := res.Primary.Attributes["share_id"]
					if !ok {
						return "", fmt.Errorf("share id attribute not found")
					}

					return testutil.ProjectId + "," + testutil.Region + "," + resourcepoolId + "," + shareId, nil
				},
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update
			{
				ConfigVariables: testConfigShareVarsMaxUpdated(),
				Config:          fmt.Sprintf("%s\n%s", testutil.NewConfigBuilder().BuildProviderConfig(), resourceShareMaxConfig),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("stackit_sfs_share.share", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("stackit_sfs_share.share", "project_id", testutil.ProjectId),
					resource.TestCheckResourceAttr("stackit_sfs_share.share", "region", testutil.Region),
					resource.TestCheckResourceAttrSet("stackit_sfs_share.share", "id"),
					resource.TestCheckResourceAttrSet("stackit_sfs_share.share", "share_id"),
					resource.TestCheckResourceAttrPair(
						"stackit_sfs_share.share", "resource_pool_id",
						"stackit_sfs_resource_pool.resourcepool", "resource_pool_id",
					),
					resource.TestCheckResourceAttr("stackit_sfs_share.share", "name", testutil.ConvertConfigVariable(testConfigShareVarsMaxUpdated()["name"])),
					resource.TestCheckResourceAttr("stackit_sfs_share.share", "space_hard_limit_gigabytes", testutil.ConvertConfigVariable(testConfigShareVarsMaxUpdated()["space_hard_limit_gigabytes"])),
					resource.TestCheckResourceAttrPair(
						"stackit_sfs_share.share", "export_policy",
						"stackit_sfs_export_policy.exportpolicy", "name",
					),
					resource.TestCheckResourceAttrSet("stackit_sfs_share.share", "mount_path"),
					resource.TestCheckResourceAttr("stackit_sfs_share.share", "labels.%", "1"),
					resource.TestCheckResourceAttr("stackit_sfs_share.share", "labels.label", testutil.ConvertConfigVariable(testConfigShareVarsMaxUpdated()["label"])),
				),
			},
			// Deletion is done by the framework implicitly
		},
	})
}

func TestAccProjectLockMin(t *testing.T) {
	testutil.PrintMetadata(t, testutil.AccTestMetadata{
		ProductId: productId,
	})

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testutil.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccProjectLockDestroyed,
		Steps: []resource.TestStep{
			// Creation
			{
				ConfigVariables: testConfigProjectLockVarsMin,
				Config:          fmt.Sprintf("%s\n%s", testutil.NewConfigBuilder().BuildProviderConfig(), resourceProjectLockConfig),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("stackit_sfs_project_lock.project_lock", "project_id", testutil.ProjectId),
					resource.TestCheckResourceAttr("stackit_sfs_project_lock.project_lock", "region", testutil.Region),
					resource.TestCheckResourceAttrSet("stackit_sfs_project_lock.project_lock", "id"),
					resource.TestCheckResourceAttrSet("stackit_sfs_project_lock.project_lock", "lock_id"),
				),
			},
			// Data source
			{
				ConfigVariables: testConfigProjectLockVarsMin,
				Config: fmt.Sprintf(`
					%s
					%s

					data "stackit_sfs_project_lock" "project_lock" {
					  project_id = stackit_sfs_project_lock.project_lock.project_id
					}
					`,
					testutil.NewConfigBuilder().BuildProviderConfig(), resourceProjectLockConfig,
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.stackit_sfs_project_lock.project_lock", "project_id", testutil.ProjectId),
					resource.TestCheckResourceAttr("data.stackit_sfs_project_lock.project_lock", "region", testutil.Region),
					resource.TestCheckResourceAttrSet("data.stackit_sfs_project_lock.project_lock", "id"),
					resource.TestCheckResourceAttrPair(
						"data.stackit_sfs_project_lock.project_lock", "lock_id",
						"stackit_sfs_project_lock.project_lock", "lock_id",
					),
				),
			},
			// Import
			{
				ConfigVariables: testConfigProjectLockVarsMin,
				ResourceName:    "stackit_sfs_project_lock.project_lock",
				ImportStateIdFunc: func(_ *terraform.State) (string, error) {
					return testutil.ProjectId + "," + testutil.Region, nil
				},
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Deletion is done by the framework implicitly
		},
	})
}

func TestAccSnapshotPolicies(t *testing.T) {
	testutil.PrintMetadata(t, testutil.AccTestMetadata{
		ProductId: productId,
	})

	projectId := config.StringVariable(testutil.ProjectId)
	cfg := fmt.Sprintf(`
%s

%s`, testutil.NewConfigBuilder().BuildProviderConfig(), snapshotPoliciesDataSourceConfig)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testutil.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// all / default
			{
				Config: cfg,
				ConfigVariables: config.Variables{
					"project_id": projectId,
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.stackit_sfs_snapshot_policies.snapshot_policies", "project_id", testutil.ProjectId),
					resource.TestCheckResourceAttr("data.stackit_sfs_snapshot_policies.snapshot_policies", "immutable", snapshot_policy.ImmutableFilterAll),
				),
			},
			// immutable
			{
				Config: cfg,
				ConfigVariables: config.Variables{
					"project_id": projectId,
					"immutable":  config.StringVariable(snapshot_policy.ImmutableFilterImmutableOnly),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.stackit_sfs_snapshot_policies.snapshot_policies", "project_id", testutil.ProjectId),
					resource.TestCheckResourceAttr("data.stackit_sfs_snapshot_policies.snapshot_policies", "immutable", snapshot_policy.ImmutableFilterImmutableOnly),
				),
			},
			// mutable
			{
				Config: cfg,
				ConfigVariables: config.Variables{
					"project_id": projectId,
					"immutable":  config.StringVariable(snapshot_policy.ImmutableFilterMutableOnly),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.stackit_sfs_snapshot_policies.snapshot_policies", "project_id", testutil.ProjectId),
					resource.TestCheckResourceAttr("data.stackit_sfs_snapshot_policies.snapshot_policies", "immutable", snapshot_policy.ImmutableFilterMutableOnly),
				),
			},
		},
	})
}

func TestAccNFSServerResourceMin(t *testing.T) {
	testutil.PrintMetadata(t, testutil.AccTestMetadata{
		ProductId: productId,
	})

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testutil.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckNFSServerDestroy,
		Steps: []resource.TestStep{
			// Creation
			{
				ConfigVariables: testConfigNFSServerVarsMin,
				Config:          fmt.Sprintf("%s\n%s", testutil.NewConfigBuilder().BuildProviderConfig(), resourceNFSServerMinConfig),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(
						"stackit_sfs_nfs_server.nfs_server", "project_id",
						"stackit_resourcemanager_project.project", "project_id",
					),
					resource.TestCheckResourceAttr("stackit_sfs_nfs_server.nfs_server", "region", testutil.Region),
					resource.TestCheckResourceAttrSet("stackit_sfs_nfs_server.nfs_server", "id"),
					resource.TestCheckResourceAttrSet("stackit_sfs_nfs_server.nfs_server", "nfs_server_id"),
					resource.TestCheckResourceAttr("stackit_sfs_nfs_server.nfs_server", "name", testutil.ConvertConfigVariable(testConfigNFSServerVarsMin["name"])),
					resource.TestCheckResourceAttr("stackit_sfs_nfs_server.nfs_server", "availability_zone", testutil.ConvertConfigVariable(testConfigNFSServerVarsMin["availability_zone"])),
					resource.TestCheckNoResourceAttr("stackit_sfs_nfs_server.nfs_server", "description"),
					resource.TestCheckResourceAttr("stackit_sfs_nfs_server.nfs_server", "labels.%", "0"),
					resource.TestCheckResourceAttrPair(
						"stackit_sfs_nfs_server.nfs_server", "network.sna.id",
						"stackit_network_area.network_area", "network_area_id",
					),
					resource.TestCheckNoResourceAttr("stackit_sfs_nfs_server.nfs_server", "network.vpc.id"),
					resource.TestCheckNoResourceAttr("stackit_sfs_nfs_server.nfs_server", "resource_pool_encryption.platform_managed.%"),
					resource.TestCheckNoResourceAttr("stackit_sfs_nfs_server.nfs_server", "resource_pool_encryption.kmip.primary_key_servers.#"),
				),
			},
			// Data source
			{
				ConfigVariables: testConfigNFSServerVarsMin,
				Config: fmt.Sprintf(`
					%s
					%s

					data "stackit_sfs_nfs_server" "nfs_server_ds" {
					  project_id    = stackit_sfs_nfs_server.nfs_server.project_id
					  nfs_server_id = stackit_sfs_nfs_server.nfs_server.nfs_server_id
					}
					`,
					testutil.NewConfigBuilder().BuildProviderConfig(), resourceNFSServerMinConfig,
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(
						"data.stackit_sfs_nfs_server.nfs_server_ds", "project_id",
						"stackit_sfs_nfs_server.nfs_server", "project_id",
					),
					resource.TestCheckResourceAttr("data.stackit_sfs_nfs_server.nfs_server_ds", "region", testutil.Region),
					resource.TestCheckResourceAttrPair(
						"data.stackit_sfs_nfs_server.nfs_server_ds", "id",
						"stackit_sfs_nfs_server.nfs_server", "id",
					),
					resource.TestCheckResourceAttrPair(
						"data.stackit_sfs_nfs_server.nfs_server_ds", "nfs_server_id",
						"stackit_sfs_nfs_server.nfs_server", "nfs_server_id",
					),
					resource.TestCheckResourceAttr("data.stackit_sfs_nfs_server.nfs_server_ds", "name", testutil.ConvertConfigVariable(testConfigNFSServerVarsMin["name"])),
					resource.TestCheckResourceAttr("data.stackit_sfs_nfs_server.nfs_server_ds", "availability_zone", testutil.ConvertConfigVariable(testConfigNFSServerVarsMin["availability_zone"])),
					resource.TestCheckNoResourceAttr("data.stackit_sfs_nfs_server.nfs_server_ds", "description"),
					resource.TestCheckResourceAttr("data.stackit_sfs_nfs_server.nfs_server_ds", "labels.%", "0"),
					resource.TestCheckResourceAttrPair(
						"data.stackit_sfs_nfs_server.nfs_server_ds", "network.sna.id",
						"stackit_sfs_nfs_server.nfs_server", "network.sna.id",
					),
					resource.TestCheckNoResourceAttr("data.stackit_sfs_nfs_server.nfs_server_ds", "network.vpc.id"),
					resource.TestCheckResourceAttr("data.stackit_sfs_nfs_server.nfs_server_ds", "resource_pool_encryption.platform_managed.%", "0"),
				),
			},
			// Import
			{
				ConfigVariables: testConfigNFSServerVarsMin,
				ResourceName:    "stackit_sfs_nfs_server.nfs_server",
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					res, found := s.RootModule().Resources["stackit_sfs_nfs_server.nfs_server"]
					if !found {
						return "", fmt.Errorf("could not find resource stackit_sfs_nfs_server.nfs_server")
					}

					projectId, ok := res.Primary.Attributes["project_id"]
					if !ok {
						return "", fmt.Errorf("project id attribute not found")
					}

					nfsServerId, ok := res.Primary.Attributes["nfs_server_id"]
					if !ok {
						return "", fmt.Errorf("nfs server id attribute not found")
					}

					return projectId + "," + testutil.Region + "," + nfsServerId, nil
				},
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update
			{
				ConfigVariables: testConfigNFSServerVarsMinUpdated(),
				Config:          fmt.Sprintf("%s\n%s", testutil.NewConfigBuilder().BuildProviderConfig(), resourceNFSServerMinConfig),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("stackit_sfs_nfs_server.nfs_server", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(
						"stackit_sfs_nfs_server.nfs_server", "project_id",
						"stackit_resourcemanager_project.project", "project_id",
					),
					resource.TestCheckResourceAttr("stackit_sfs_nfs_server.nfs_server", "region", testutil.Region),
					resource.TestCheckResourceAttrSet("stackit_sfs_nfs_server.nfs_server", "id"),
					resource.TestCheckResourceAttrSet("stackit_sfs_nfs_server.nfs_server", "nfs_server_id"),
					resource.TestCheckResourceAttr("stackit_sfs_nfs_server.nfs_server", "name", testutil.ConvertConfigVariable(testConfigNFSServerVarsMinUpdated()["name"])),
					resource.TestCheckResourceAttr("stackit_sfs_nfs_server.nfs_server", "availability_zone", testutil.ConvertConfigVariable(testConfigNFSServerVarsMinUpdated()["availability_zone"])),
					resource.TestCheckNoResourceAttr("stackit_sfs_nfs_server.nfs_server", "description"),
					resource.TestCheckResourceAttr("stackit_sfs_nfs_server.nfs_server", "labels.%", "0"),
					resource.TestCheckResourceAttrPair(
						"stackit_sfs_nfs_server.nfs_server", "network.sna.id",
						"stackit_network_area.network_area", "network_area_id",
					),
				),
			},
			// Deletion is done by the framework implicitly
		},
	})
}

func TestAccNFSServerResourceMax(t *testing.T) {
	testutil.PrintMetadata(t, testutil.AccTestMetadata{
		ProductId: productId,
	})

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testutil.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckNFSServerDestroy,
		Steps: []resource.TestStep{
			// Creation
			{
				ConfigVariables: testConfigNFSServerVarsMax,
				Config:          fmt.Sprintf("%s\n%s", testutil.NewConfigBuilder().BuildProviderConfig(), resourceNFSServerMaxConfig),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(
						"stackit_sfs_nfs_server.nfs_server", "project_id",
						"stackit_resourcemanager_project.project", "project_id",
					),
					resource.TestCheckResourceAttr("stackit_sfs_nfs_server.nfs_server", "region", testutil.Region),
					resource.TestCheckResourceAttrSet("stackit_sfs_nfs_server.nfs_server", "id"),
					resource.TestCheckResourceAttrSet("stackit_sfs_nfs_server.nfs_server", "nfs_server_id"),
					resource.TestCheckResourceAttr("stackit_sfs_nfs_server.nfs_server", "name", testutil.ConvertConfigVariable(testConfigNFSServerVarsMax["name"])),
					resource.TestCheckResourceAttr("stackit_sfs_nfs_server.nfs_server", "availability_zone", testutil.ConvertConfigVariable(testConfigNFSServerVarsMax["availability_zone"])),
					resource.TestCheckResourceAttr("stackit_sfs_nfs_server.nfs_server", "description", testutil.ConvertConfigVariable(testConfigNFSServerVarsMax["description"])),
					resource.TestCheckResourceAttr("stackit_sfs_nfs_server.nfs_server", "labels.%", "1"),
					resource.TestCheckResourceAttr("stackit_sfs_nfs_server.nfs_server", "labels.label", testutil.ConvertConfigVariable(testConfigNFSServerVarsMax["label"])),
					resource.TestCheckResourceAttrPair(
						"stackit_sfs_nfs_server.nfs_server", "network.sna.id",
						"stackit_network_area.network_area", "network_area_id",
					),
					resource.TestCheckNoResourceAttr("stackit_sfs_nfs_server.nfs_server", "network.vpc.id"),
					resource.TestCheckResourceAttr("stackit_sfs_nfs_server.nfs_server", "resource_pool_encryption.platform_managed.%", "0"),
				),
			},
			// Data source
			{
				ConfigVariables: testConfigNFSServerVarsMax,
				Config: fmt.Sprintf(`
					%s
					%s

					data "stackit_sfs_nfs_server" "nfs_server_ds" {
					  project_id    = stackit_sfs_nfs_server.nfs_server.project_id
					  region        = stackit_sfs_nfs_server.nfs_server.region
					  nfs_server_id = stackit_sfs_nfs_server.nfs_server.nfs_server_id

					  timeouts = {
					    read = "20m"
					  }
					}
					`,
					testutil.NewConfigBuilder().BuildProviderConfig(), resourceNFSServerMaxConfig,
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(
						"data.stackit_sfs_nfs_server.nfs_server_ds", "project_id",
						"stackit_sfs_nfs_server.nfs_server", "project_id",
					),
					resource.TestCheckResourceAttr("data.stackit_sfs_nfs_server.nfs_server_ds", "region", testutil.Region),
					resource.TestCheckResourceAttrPair(
						"data.stackit_sfs_nfs_server.nfs_server_ds", "id",
						"stackit_sfs_nfs_server.nfs_server", "id",
					),
					resource.TestCheckResourceAttrPair(
						"data.stackit_sfs_nfs_server.nfs_server_ds", "nfs_server_id",
						"stackit_sfs_nfs_server.nfs_server", "nfs_server_id",
					),
					resource.TestCheckResourceAttr("data.stackit_sfs_nfs_server.nfs_server_ds", "name", testutil.ConvertConfigVariable(testConfigNFSServerVarsMax["name"])),
					resource.TestCheckResourceAttr("data.stackit_sfs_nfs_server.nfs_server_ds", "availability_zone", testutil.ConvertConfigVariable(testConfigNFSServerVarsMax["availability_zone"])),
					resource.TestCheckResourceAttr("data.stackit_sfs_nfs_server.nfs_server_ds", "description", testutil.ConvertConfigVariable(testConfigNFSServerVarsMax["description"])),
					resource.TestCheckResourceAttr("data.stackit_sfs_nfs_server.nfs_server_ds", "labels.%", "1"),
					resource.TestCheckResourceAttr("data.stackit_sfs_nfs_server.nfs_server_ds", "labels.label", testutil.ConvertConfigVariable(testConfigNFSServerVarsMax["label"])),
					resource.TestCheckResourceAttrPair(
						"data.stackit_sfs_nfs_server.nfs_server_ds", "network.sna.id",
						"stackit_sfs_nfs_server.nfs_server", "network.sna.id",
					),
					resource.TestCheckNoResourceAttr("data.stackit_sfs_nfs_server.nfs_server_ds", "network.vpc.id"),
					resource.TestCheckResourceAttr("data.stackit_sfs_nfs_server.nfs_server_ds", "resource_pool_encryption.platform_managed.%", "0"),
				),
			},
			// Import
			{
				ConfigVariables: testConfigNFSServerVarsMax,
				ResourceName:    "stackit_sfs_nfs_server.nfs_server",
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					res, found := s.RootModule().Resources["stackit_sfs_nfs_server.nfs_server"]
					if !found {
						return "", fmt.Errorf("could not find resource stackit_sfs_nfs_server.nfs_server")
					}

					projectId, ok := res.Primary.Attributes["project_id"]
					if !ok {
						return "", fmt.Errorf("project id attribute not found")
					}

					nfsServerId, ok := res.Primary.Attributes["nfs_server_id"]
					if !ok {
						return "", fmt.Errorf("nfs server id attribute not found")
					}

					return projectId + "," + testutil.Region + "," + nfsServerId, nil
				},
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"resource_pool_encryption"},
			},
			// Update
			{
				ConfigVariables: testConfigNFSServerVarsMaxUpdated(),
				Config:          fmt.Sprintf("%s\n%s", testutil.NewConfigBuilder().BuildProviderConfig(), resourceNFSServerMaxConfig),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("stackit_sfs_nfs_server.nfs_server", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(
						"stackit_sfs_nfs_server.nfs_server", "project_id",
						"stackit_resourcemanager_project.project", "project_id",
					),
					resource.TestCheckResourceAttr("stackit_sfs_nfs_server.nfs_server", "region", testutil.Region),
					resource.TestCheckResourceAttrSet("stackit_sfs_nfs_server.nfs_server", "id"),
					resource.TestCheckResourceAttrSet("stackit_sfs_nfs_server.nfs_server", "nfs_server_id"),
					resource.TestCheckResourceAttr("stackit_sfs_nfs_server.nfs_server", "name", testutil.ConvertConfigVariable(testConfigNFSServerVarsMaxUpdated()["name"])),
					resource.TestCheckResourceAttr("stackit_sfs_nfs_server.nfs_server", "availability_zone", testutil.ConvertConfigVariable(testConfigNFSServerVarsMaxUpdated()["availability_zone"])),
					resource.TestCheckResourceAttr("stackit_sfs_nfs_server.nfs_server", "description", testutil.ConvertConfigVariable(testConfigNFSServerVarsMaxUpdated()["description"])),
					resource.TestCheckResourceAttr("stackit_sfs_nfs_server.nfs_server", "labels.%", "1"),
					resource.TestCheckResourceAttr("stackit_sfs_nfs_server.nfs_server", "labels.label", testutil.ConvertConfigVariable(testConfigNFSServerVarsMaxUpdated()["label"])),
					resource.TestCheckResourceAttrPair(
						"stackit_sfs_nfs_server.nfs_server", "network.sna.id",
						"stackit_network_area.network_area", "network_area_id",
					),
					resource.TestCheckResourceAttr("stackit_sfs_nfs_server.nfs_server", "resource_pool_encryption.platform_managed.%", "0"),
				),
			},
			// Deletion is done by the framework implicitly
		},
	})
}

func createClient() (*sfs.APIClient, error) {
	client, err := sfs.NewAPIClient(testutil.NewConfigBuilder().BuildClientOptions(testutil.SFSCustomEndpoint, false)...)
	if err != nil {
		return nil, fmt.Errorf("creating client: %w", err)
	}

	return client, nil
}

func testAccCheckDestroy(s *terraform.State) error {
	checkFunctions := []func(s *terraform.State) error{
		testAccExportPolicyDestroy,
		testAccResourcePoolDestroyed,
	}

	var errs []error

	for _, f := range checkFunctions {
		func() {
			err := f(s)
			if err != nil {
				errs = append(errs, err)
			}
		}()
	}

	return errors.Join(errs...)
}

func testAccExportPolicyDestroy(s *terraform.State) error {
	ctx := context.Background()

	client, err := createClient()
	if err != nil {
		return err
	}

	policyToDestroy := []string{}
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "stackit_sfs_export_policy" {
			continue
		}
		// export policy transform id: "[projectId],[region],[policyId]"
		policyId := strings.Split(rs.Primary.ID, core.Separator)[2]
		policyToDestroy = append(policyToDestroy, policyId)
	}

	policiesResp, err := client.DefaultAPI.ListShareExportPolicies(ctx, testutil.ProjectId, testutil.Region).Execute()
	if err != nil {
		return fmt.Errorf("getting policiesResp: %w", err)
	}

	// iterate over policiesResp
	policies := policiesResp.ShareExportPolicies
	for i := range policies {
		id := *policies[i].Id
		if utils.Contains(policyToDestroy, id) {
			_, err := client.DefaultAPI.DeleteShareExportPolicy(ctx, testutil.ProjectId, testutil.Region, id).Execute()
			if err != nil {
				return fmt.Errorf("deleting policy %s during CheckDestroy: %w", *policies[i].Id, err)
			}
		}
	}

	return nil
}

func testAccResourcePoolDestroyed(s *terraform.State) error {
	ctx := context.Background()

	client, err := createClient()
	if err != nil {
		return err
	}

	resourcePoolsToDestroy := []string{}
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "stackit_sfs_resource_pool" {
			continue
		}
		// export policy transform id: "[project_id],[region],[resource_pool_id]"
		resourcePoolId := strings.Split(rs.Primary.ID, core.Separator)[2]
		resourcePoolsToDestroy = append(resourcePoolsToDestroy, resourcePoolId)
	}

	resourcePoolsResp, err := client.DefaultAPI.ListResourcePools(ctx, testutil.ProjectId, testutil.Region).Execute()
	if err != nil {
		return fmt.Errorf("getting resource pools: %w", err)
	}

	// iterate over policiesResp
	for _, pool := range resourcePoolsResp.GetResourcePools() {
		id := pool.Id

		if utils.Contains(resourcePoolsToDestroy, *id) {
			shares, err := client.DefaultAPI.ListShares(ctx, testutil.ProjectId, testutil.Region, *id).Execute()
			if err != nil {
				return fmt.Errorf("cannot list shares: %w", err)
			}

			if shares.Shares != nil {
				for _, share := range shares.Shares {
					_, err := client.DefaultAPI.DeleteShare(ctx, testutil.ProjectId, testutil.Region, *id, *share.Id).Execute()
					if err != nil {
						return fmt.Errorf("cannot delete share %q in pool %q: %w", *share.Id, *id, err)
					}
				}
			}

			_, err = client.DefaultAPI.DeleteResourcePool(ctx, testutil.ProjectId, testutil.Region, *id).
				Execute()
			if err != nil {
				return fmt.Errorf("deleting resourcepool %s during CheckDestroy: %w", *pool.Id, err)
			}
		}
	}

	return nil
}

func testAccProjectLockDestroyed(s *terraform.State) error {
	ctx := context.Background()

	client, err := createClient()
	if err != nil {
		return err
	}

	var errs []error

	type projectLock struct {
		ProjectId string
		Region    string
	}

	var projectLocksToDestroy []projectLock
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "stackit_sfs_project_lock" {
			continue
		}
		// transform id: "[projectId],[region]"
		projectId := rs.Primary.Attributes["project_id"]
		region := rs.Primary.Attributes["region"]
		projectLocksToDestroy = append(projectLocksToDestroy,
			projectLock{
				ProjectId: projectId,
				Region:    region,
			},
		)
	}

	for _, lock := range projectLocksToDestroy {
		_, err := client.DefaultAPI.GetLock(ctx, lock.Region, lock.ProjectId).Execute()
		if err != nil {
			var oapiErr *oapierror.GenericOpenAPIError

			ok := errors.As(err, &oapiErr)
			if !(ok && oapiErr.StatusCode == http.StatusNotFound) {
				errs = append(errs, err)
			}

			continue
		}

		_, err = client.DefaultAPI.DisableLock(ctx, lock.Region, lock.ProjectId).Execute()
		if err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

func isIgnorableDestroyError(err error) bool {
	if oapiErr, ok := errors.AsType[*oapierror.GenericOpenAPIError](err); ok {
		return oapiErr.StatusCode == http.StatusForbidden ||
			oapiErr.StatusCode == http.StatusNotFound ||
			oapiErr.StatusCode == http.StatusGone
	}

	return false
}

func testAccCheckNFSServerDestroy(s *terraform.State) error {
	checkFunctions := []func(s *terraform.State) error{
		testAccNFSServerDestroyed,
		testAccCheckResourceManagerProjectsDestroy,
		testAccCheckNetworkAreaRegionDestroy,
		testAccCheckNetworkAreaDestroy,
	}

	var errs []error

	for _, f := range checkFunctions {
		if err := f(s); err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

func testAccNFSServerDestroyed(s *terraform.State) error {
	type nfsServerRef struct {
		projectId   string
		region      string
		nfsServerId string
	}

	var serversToDestroy []nfsServerRef

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "stackit_sfs_nfs_server" {
			continue
		}
		// nfs server id format: "[project_id],[region],[nfs_server_id]"
		parts := strings.Split(rs.Primary.ID, core.Separator)
		if len(parts) != 3 {
			return fmt.Errorf("unexpected nfs server resource ID format %q", rs.Primary.ID)
		}

		serversToDestroy = append(serversToDestroy, nfsServerRef{
			projectId:   parts[0],
			region:      parts[1],
			nfsServerId: parts[2],
		})
	}

	if len(serversToDestroy) == 0 {
		return nil
	}

	ctx := context.Background()

	client, err := createClient()
	if err != nil {
		return err
	}

	var errs []error

	for _, srv := range serversToDestroy {
		resp, err := client.DefaultAPI.GetNFSServer(ctx, srv.projectId, srv.region, srv.nfsServerId).Execute()
		if err != nil {
			if isIgnorableDestroyError(err) {
				continue
			}

			errs = append(errs, fmt.Errorf("getting nfs server %s during CheckDestroy: %w", srv.nfsServerId, err))

			continue
		}

		if resp.NfsServer.State != sfs.NFSSERVERSTATE_DELETING {
			_, err = client.DefaultAPI.DeleteNFSServer(ctx, srv.projectId, srv.region, srv.nfsServerId).Execute()
			if err != nil {
				errs = append(errs, fmt.Errorf("deleting nfs server %s during CheckDestroy: %w", srv.nfsServerId, err))
				continue
			}
		}

		_, err = sfs_wait.DeleteNFSServerWaitHandler(ctx, client.DefaultAPI, srv.projectId, srv.region, srv.nfsServerId).WaitWithContext(ctx)
		if err != nil {
			errs = append(errs, fmt.Errorf("waiting for nfs server %s deletion during CheckDestroy: %w", srv.nfsServerId, err))
		}
	}

	return errors.Join(errs...)
}

func testAccCheckResourceManagerProjectsDestroy(s *terraform.State) error {
	projectsToDestroy := []string{}

	var errs []error

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "stackit_resourcemanager_project" {
			continue
		}

		containerId, ok := rs.Primary.Attributes["container_id"]
		if !ok {
			errs = append(errs, fmt.Errorf("no container_id found in %s", rs.Primary))
			continue
		}

		projectsToDestroy = append(projectsToDestroy, containerId)
	}

	if len(projectsToDestroy) == 0 {
		return errors.Join(errs...)
	}

	ctx := context.Background()

	client, err := resourcemanager.NewAPIClient(testutil.NewConfigBuilder().BuildClientOptions(testutil.ResourceManagerCustomEndpoint, false)...)
	if err != nil {
		return fmt.Errorf("creating resourcemanager client: %w", err)
	}

	for _, containerId := range projectsToDestroy {
		projectsResp, err := client.DefaultAPI.GetProject(ctx, containerId).Execute()
		if err != nil {
			if isIgnorableDestroyError(err) {
				continue
			}

			errs = append(errs, fmt.Errorf("getting project %s during CheckDestroy: %w", containerId, err))

			continue
		}

		if projectsResp.LifecycleState == resourcemanager.LIFECYCLESTATE_DELETING {
			continue
		}

		err = client.DefaultAPI.DeleteProject(ctx, projectsResp.ContainerId).Execute()
		if err != nil {
			errs = append(errs, fmt.Errorf("destroying project %s during CheckDestroy: %w", projectsResp.ContainerId, err))
			continue
		}

		_, err = resourcemanager_wait.DeleteProjectWaitHandler(ctx, client.DefaultAPI, projectsResp.ContainerId).WaitWithContext(ctx)
		if err != nil {
			errs = append(errs, fmt.Errorf("waiting for project %s deletion during CheckDestroy: %w", projectsResp.ContainerId, err))
		}
	}

	return errors.Join(errs...)
}

func testAccCheckNetworkAreaRegionDestroy(s *terraform.State) error {
	type areaRegionRef struct {
		organizationId string
		networkAreaId  string
		region         string
	}

	var regionsToDestroy []areaRegionRef

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "stackit_network_area_region" {
			continue
		}
		// terraform ID: "[organization_id],[network_area_id],[region]"
		parts := strings.Split(rs.Primary.ID, core.Separator)
		if len(parts) != 3 {
			return fmt.Errorf("unexpected network area region resource ID format %q", rs.Primary.ID)
		}

		regionsToDestroy = append(regionsToDestroy, areaRegionRef{
			organizationId: parts[0],
			networkAreaId:  parts[1],
			region:         parts[2],
		})
	}

	if len(regionsToDestroy) == 0 {
		return nil
	}

	ctx := context.Background()

	client, err := iaas.NewAPIClient(testutil.NewConfigBuilder().BuildClientOptions(testutil.IaaSCustomEndpoint, false)...)
	if err != nil {
		return fmt.Errorf("creating iaas client: %w", err)
	}

	var errs []error

	for _, ref := range regionsToDestroy {
		_, err := client.DefaultAPI.GetNetworkAreaRegion(ctx, ref.organizationId, ref.networkAreaId, ref.region).Execute()
		if err != nil {
			if isIgnorableDestroyError(err) {
				continue
			}

			errs = append(errs, fmt.Errorf("getting network area region %s/%s during CheckDestroy: %w", ref.networkAreaId, ref.region, err))

			continue
		}

		err = client.DefaultAPI.DeleteNetworkAreaRegion(ctx, ref.organizationId, ref.networkAreaId, ref.region).Execute()
		if err != nil {
			errs = append(errs, fmt.Errorf("destroying network area region %s/%s during CheckDestroy: %w", ref.networkAreaId, ref.region, err))
			continue
		}

		_, err = iaas_wait.DeleteNetworkAreaRegionWaitHandler(ctx, client.DefaultAPI, ref.organizationId, ref.networkAreaId, ref.region).WaitWithContext(ctx)
		if err != nil {
			errs = append(errs, fmt.Errorf("waiting for network area region %s/%s deletion during CheckDestroy: %w", ref.networkAreaId, ref.region, err))
		}
	}

	return errors.Join(errs...)
}

func testAccCheckNetworkAreaDestroy(s *terraform.State) error {
	type areaRef struct {
		organizationId string
		networkAreaId  string
	}

	var areasToDestroy []areaRef

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "stackit_network_area" {
			continue
		}
		// terraform ID: "[organization_id],[network_area_id]"
		parts := strings.Split(rs.Primary.ID, core.Separator)
		if len(parts) != 2 {
			return fmt.Errorf("unexpected network area resource ID format %q", rs.Primary.ID)
		}

		areasToDestroy = append(areasToDestroy, areaRef{
			organizationId: parts[0],
			networkAreaId:  parts[1],
		})
	}

	if len(areasToDestroy) == 0 {
		return nil
	}

	ctx := context.Background()

	client, err := iaas.NewAPIClient(testutil.NewConfigBuilder().BuildClientOptions(testutil.IaaSCustomEndpoint, false)...)
	if err != nil {
		return fmt.Errorf("creating iaas client: %w", err)
	}

	var errs []error

	for _, ref := range areasToDestroy {
		_, err := client.DefaultAPI.GetNetworkArea(ctx, ref.organizationId, ref.networkAreaId).Execute()
		if err != nil {
			if isIgnorableDestroyError(err) {
				continue
			}

			errs = append(errs, fmt.Errorf("getting network area %s during CheckDestroy: %w", ref.networkAreaId, err))

			continue
		}

		err = client.DefaultAPI.DeleteNetworkArea(ctx, ref.organizationId, ref.networkAreaId).Execute()
		if err != nil {
			errs = append(errs, fmt.Errorf("destroying network area %s during CheckDestroy: %w", ref.networkAreaId, err))
		}
	}

	return errors.Join(errs...)
}
