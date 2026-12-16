package telemetrylink_test

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stackitcloud/stackit-sdk-go/core/oapierror"
	telemetrylink "github.com/stackitcloud/stackit-sdk-go/services/telemetrylink/v1api"
	telemetrylinkWait "github.com/stackitcloud/stackit-sdk-go/services/telemetrylink/v1api/wait"

	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/core"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/testutil"
)

const (
	// API identifier for RRWG
	productId = "telemetry-router"
)

var (
	//go:embed testdata/resource-min.tf
	resourceMin string

	//go:embed testdata/resource-max.tf
	resourceMax string
)

const (
	labelValueMax     = "tf-acc-label"
	labelValueUpdated = "tf-acc-label-updated"
	labelValueMax2    = "tf-acc-label-2"
)

var testConfigVarsMin = config.Variables{
	"project_id":    config.StringVariable(testutil.ProjectId),
	"resource_type": config.StringVariable("project"),
	"resource_id":   config.StringVariable(testutil.ProjectId),
	"region":        config.StringVariable(testutil.Region),
	"display_name":  config.StringVariable("tf-acc-test-link-min"),
}

func testConfigVarsMinUpdated() config.Variables {
	newVars := make(config.Variables, len(testConfigVarsMin))
	maps.Copy(newVars, testConfigVarsMin)
	newVars["display_name"] = config.StringVariable("tf-acc-test-link-updated")
	return newVars
}

var testConfigVarsMax = config.Variables{
	"project_id":              config.StringVariable(testutil.ProjectId),
	"resource_type":           config.StringVariable("project"),
	"resource_id":             config.StringVariable(testutil.ProjectId),
	"region":                  config.StringVariable(testutil.Region),
	"display_name":            config.StringVariable("tf-acc-test-link-max"),
	"description":             config.StringVariable("tf-acc-test-link-description"),
	"access_token_wo_version": config.IntegerVariable(1),
	"enabled":                 config.BoolVariable(false),
	"labels": config.MapVariable(map[string]config.Variable{
		"acc-test":   config.StringVariable(labelValueMax),
		"acc-test-2": config.StringVariable(labelValueMax2),
	}),
}

func testConfigVarsMaxUpdated() config.Variables {
	newVars := make(config.Variables, len(testConfigVarsMin))
	maps.Copy(newVars, testConfigVarsMin)
	newVars["display_name"] = config.StringVariable("tf-acc-test-link-updated")
	newVars["description"] = config.StringVariable("Terraform Acceptance Test TelemetryLink Updated")
	newVars["enabled"] = config.BoolVariable(true)
	newVars["labels"] = config.MapVariable(map[string]config.Variable{"acc-test": config.StringVariable(labelValueUpdated)})
	newVars["access_token_wo_version"] = config.IntegerVariable(1)

	return newVars
}

// testConfigVarsMaxRotated exercises the write-only access_token_wo rotation workflow: bumping
// access_token_wo_version signals the provider to re-send the write-only token value to the API,
// instead of leaving the previously stored token untouched.
func testConfigVarsMaxRotated() config.Variables {
	newVars := make(config.Variables, len(testConfigVarsMin))
	maps.Copy(newVars, testConfigVarsMaxUpdated())
	newVars["access_token_wo_version"] = config.IntegerVariable(2)
	return newVars
}

// testConfigVarsMaxLabelsRemoved sets an empty labels map so that the previously set label gets removed.
func testConfigVarsMaxLabelsRemoved() config.Variables {
	newVars := make(config.Variables, len(testConfigVarsMax))
	maps.Copy(newVars, testConfigVarsMaxRotated())
	newVars["labels"] = config.MapVariable(map[string]config.Variable{})

	return newVars
}

func TestAccTelemetryLinkMin(t *testing.T) {
	testutil.PrintMetadata(t, testutil.AccTestMetadata{
		ProductId: productId,
	})

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testutil.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckDestroy,
		Steps: []resource.TestStep{
			// Create
			{
				ConfigVariables: testConfigVarsMin,
				Config:          testutil.NewConfigBuilder().EnableBetaResources(true).BuildProviderConfig() + resourceMin,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("stackit_telemetrylink.link", "resource_type", testutil.ConvertConfigVariable(testConfigVarsMin["resource_type"])),
					resource.TestCheckResourceAttr("stackit_telemetrylink.link", "resource_id", testutil.ConvertConfigVariable(testConfigVarsMin["resource_id"])),
					resource.TestCheckResourceAttr("stackit_telemetrylink.link", "region", testutil.ConvertConfigVariable(testConfigVarsMin["region"])),
					resource.TestCheckResourceAttr("stackit_telemetrylink.link", "display_name", testutil.ConvertConfigVariable(testConfigVarsMin["display_name"])),
					resource.TestCheckResourceAttrSet("stackit_telemetrylink.link", "access_token"),
					resource.TestCheckResourceAttrSet("stackit_telemetrylink.link", "telemetry_router_id"),
					resource.TestCheckResourceAttrSet("stackit_telemetrylink.link", "id"),
					resource.TestCheckResourceAttrSet("stackit_telemetrylink.link", "create_time"),
					resource.TestCheckResourceAttrSet("stackit_telemetrylink.link", "status"),
				),
			},
			// Datasource
			{
				ConfigVariables: testConfigVarsMin,
				Config: testutil.NewConfigBuilder().EnableBetaResources(true).BuildProviderConfig() + resourceMin + `
			data "stackit_telemetrylink" "link" {
			 resource_type = stackit_telemetrylink.link.resource_type
			 resource_id   = stackit_telemetrylink.link.resource_id
			 region        = stackit_telemetrylink.link.region
			}
			`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.stackit_telemetrylink.link", "resource_type", testutil.ConvertConfigVariable(testConfigVarsMin["resource_type"])),
					resource.TestCheckResourceAttr("data.stackit_telemetrylink.link", "resource_id", testutil.ConvertConfigVariable(testConfigVarsMin["resource_id"])),
					resource.TestCheckResourceAttrPair(
						"stackit_telemetrylink.link", "region",
						"data.stackit_telemetrylink.link", "region",
					),
					resource.TestCheckResourceAttrPair(
						"stackit_telemetrylink.link", "id",
						"data.stackit_telemetrylink.link", "id",
					),
					resource.TestCheckResourceAttrPair(
						"stackit_telemetrylink.link", "display_name",
						"data.stackit_telemetrylink.link", "display_name",
					),
					resource.TestCheckResourceAttrPair(
						"stackit_telemetrylink.link", "create_time",
						"data.stackit_telemetrylink.link", "create_time",
					),
					resource.TestCheckResourceAttrPair(
						"stackit_telemetrylink.link", "telemetry_router_id",
						"data.stackit_telemetrylink.link", "telemetry_router_id",
					),
					resource.TestCheckResourceAttrPair(
						"stackit_telemetrylink.link", "status",
						"data.stackit_telemetrylink.link", "status",
					),
				),
			},
			// Import
			{
				ConfigVariables: testConfigVarsMin,
				ResourceName:    "stackit_telemetrylink.link",
				ImportStateIdFunc: func(state *terraform.State) (string, error) {
					rs, ok := state.RootModule().Resources["stackit_telemetrylink.link"]
					if !ok {
						return "", fmt.Errorf("not found: %s", "stackit_telemetrylink.link")
					}

					resourceType, ok := rs.Primary.Attributes["resource_type"]
					if !ok {
						return "", fmt.Errorf("resource_type not set")
					}

					return fmt.Sprintf("%s,%s,%s", resourceType, testutil.ProjectId, testutil.Region), nil
				},
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"access_token"},
			},
			// Update
			{
				ConfigVariables: testConfigVarsMinUpdated(),
				Config:          testutil.NewConfigBuilder().EnableBetaResources(true).BuildProviderConfig() + resourceMin,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("stackit_telemetrylink.link", "resource_type", testutil.ConvertConfigVariable(testConfigVarsMinUpdated()["resource_type"])),
					resource.TestCheckResourceAttr("stackit_telemetrylink.link", "resource_id", testutil.ConvertConfigVariable(testConfigVarsMinUpdated()["resource_id"])),
					resource.TestCheckResourceAttr("stackit_telemetrylink.link", "region", testutil.ConvertConfigVariable(testConfigVarsMinUpdated()["region"])),
					resource.TestCheckResourceAttr("stackit_telemetrylink.link", "display_name", testutil.ConvertConfigVariable(testConfigVarsMinUpdated()["display_name"])),
					resource.TestCheckResourceAttrSet("stackit_telemetrylink.link", "access_token"),
					resource.TestCheckResourceAttrSet("stackit_telemetrylink.link", "telemetry_router_id"),
					resource.TestCheckResourceAttrSet("stackit_telemetrylink.link", "id"),
					resource.TestCheckResourceAttrSet("stackit_telemetrylink.link", "create_time"),
					resource.TestCheckResourceAttrSet("stackit_telemetrylink.link", "status"),
				),
			},
			// Deletion handled by framework
		},
	})
}

func TestAccTelemetryLinkMax(t *testing.T) {
	testutil.PrintMetadata(t, testutil.AccTestMetadata{
		ProductId: productId,
	})

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testutil.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckDestroy,
		Steps: []resource.TestStep{
			// Create
			{
				ConfigVariables: testConfigVarsMax,
				Config:          testutil.NewConfigBuilder().EnableBetaResources(true).BuildProviderConfig() + resourceMax,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("stackit_telemetrylink.link", "resource_type", testutil.ConvertConfigVariable(testConfigVarsMax["resource_type"])),
					resource.TestCheckResourceAttr("stackit_telemetrylink.link", "resource_id", testutil.ConvertConfigVariable(testConfigVarsMax["resource_id"])),
					resource.TestCheckResourceAttr("stackit_telemetrylink.link", "region", testutil.ConvertConfigVariable(testConfigVarsMax["region"])),
					resource.TestCheckResourceAttr("stackit_telemetrylink.link", "display_name", testutil.ConvertConfigVariable(testConfigVarsMax["display_name"])),
					resource.TestCheckResourceAttr("stackit_telemetrylink.link", "description", testutil.ConvertConfigVariable(testConfigVarsMax["description"])),
					resource.TestCheckResourceAttr("stackit_telemetrylink.link", "enabled", testutil.ConvertConfigVariable(testConfigVarsMax["enabled"])),
					resource.TestCheckResourceAttr("stackit_telemetrylink.link", "labels.%", "2"),
					resource.TestCheckResourceAttr("stackit_telemetrylink.link", "labels.acc-test", labelValueMax),
					resource.TestCheckResourceAttr("stackit_telemetrylink.link", "labels.acc-test-2", labelValueMax2),
					resource.TestCheckResourceAttr("stackit_telemetrylink.link", "access_token_wo_version", testutil.ConvertConfigVariable(testConfigVarsMax["access_token_wo_version"])),
					// access_token_wo is write-only and must never be persisted to state
					resource.TestCheckNoResourceAttr("stackit_telemetrylink.link", "access_token_wo"),
					resource.TestCheckResourceAttrSet("stackit_telemetrylink.link", "telemetry_router_id"),
					resource.TestCheckResourceAttrSet("stackit_telemetrylink.link", "id"),
					resource.TestCheckResourceAttrSet("stackit_telemetrylink.link", "create_time"),
					resource.TestCheckResourceAttrSet("stackit_telemetrylink.link", "status"),
				),
			},
			// Datasource
			{
				ConfigVariables: testConfigVarsMax,
				Config: testutil.NewConfigBuilder().EnableBetaResources(true).BuildProviderConfig() + resourceMax + `
			data "stackit_telemetrylink" "link" {
			 resource_type = stackit_telemetrylink.link.resource_type
			 resource_id   = stackit_telemetrylink.link.resource_id
			 region        = stackit_telemetrylink.link.region
			}
			`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.stackit_telemetrylink.link", "resource_type", testutil.ConvertConfigVariable(testConfigVarsMax["resource_type"])),
					resource.TestCheckResourceAttr("data.stackit_telemetrylink.link", "resource_id", testutil.ConvertConfigVariable(testConfigVarsMax["resource_id"])),
					resource.TestCheckResourceAttrPair(
						"stackit_telemetrylink.link", "region",
						"data.stackit_telemetrylink.link", "region",
					),
					resource.TestCheckResourceAttrPair(
						"stackit_telemetrylink.link", "id",
						"data.stackit_telemetrylink.link", "id",
					),
					resource.TestCheckResourceAttrPair(
						"stackit_telemetrylink.link", "display_name",
						"data.stackit_telemetrylink.link", "display_name",
					),
					resource.TestCheckResourceAttrPair(
						"stackit_telemetrylink.link", "description",
						"data.stackit_telemetrylink.link", "description",
					),
					resource.TestCheckResourceAttrPair(
						"stackit_telemetrylink.link", "enabled",
						"data.stackit_telemetrylink.link", "enabled",
					),
					resource.TestCheckResourceAttr("data.stackit_telemetrylink.link", "labels.%", "2"),
					resource.TestCheckResourceAttrPair(
						"stackit_telemetrylink.link", "labels.acc-test",
						"data.stackit_telemetrylink.link", "labels.acc-test",
					),
					resource.TestCheckResourceAttrPair(
						"stackit_telemetrylink.link", "labels.acc-test-2",
						"data.stackit_telemetrylink.link", "labels.acc-test-2",
					),
					resource.TestCheckResourceAttrPair(
						"stackit_telemetrylink.link", "create_time",
						"data.stackit_telemetrylink.link", "create_time",
					),
					resource.TestCheckResourceAttrPair(
						"stackit_telemetrylink.link", "telemetry_router_id",
						"data.stackit_telemetrylink.link", "telemetry_router_id",
					),
					resource.TestCheckResourceAttrPair(
						"stackit_telemetrylink.link", "status",
						"data.stackit_telemetrylink.link", "status",
					),
				),
			},
			// Import
			{
				ConfigVariables: testConfigVarsMax,
				ResourceName:    "stackit_telemetrylink.link",
				ImportStateIdFunc: func(state *terraform.State) (string, error) {
					rs, ok := state.RootModule().Resources["stackit_telemetrylink.link"]
					if !ok {
						return "", fmt.Errorf("not found: %s", "stackit_telemetrylink.link")
					}

					resourceType, ok := rs.Primary.Attributes["resource_type"]
					if !ok {
						return "", fmt.Errorf("resource_type not set")
					}

					return fmt.Sprintf("%s,%s,%s", resourceType, testutil.ProjectId, testutil.Region), nil
				},
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"access_token_wo", "access_token_wo_version"},
			},
			// Update - change display name and description; access_token_wo_version is unchanged,
			// so the provider must NOT re-send the write-only token to the API.
			{
				ConfigVariables: testConfigVarsMaxUpdated(),
				Config:          testutil.NewConfigBuilder().EnableBetaResources(true).BuildProviderConfig() + resourceMax,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("stackit_telemetrylink.link", "resource_type", testutil.ConvertConfigVariable(testConfigVarsMaxUpdated()["resource_type"])),
					resource.TestCheckResourceAttr("stackit_telemetrylink.link", "resource_id", testutil.ConvertConfigVariable(testConfigVarsMaxUpdated()["resource_id"])),
					resource.TestCheckResourceAttr("stackit_telemetrylink.link", "region", testutil.ConvertConfigVariable(testConfigVarsMaxUpdated()["region"])),
					resource.TestCheckResourceAttr("stackit_telemetrylink.link", "display_name", testutil.ConvertConfigVariable(testConfigVarsMaxUpdated()["display_name"])),
					resource.TestCheckResourceAttr("stackit_telemetrylink.link", "description", testutil.ConvertConfigVariable(testConfigVarsMaxUpdated()["description"])),
					resource.TestCheckResourceAttr("stackit_telemetrylink.link", "enabled", testutil.ConvertConfigVariable(testConfigVarsMaxUpdated()["enabled"])),
					resource.TestCheckResourceAttr("stackit_telemetrylink.link", "labels.%", "1"),
					resource.TestCheckResourceAttr("stackit_telemetrylink.link", "labels.acc-test", labelValueUpdated),
					resource.TestCheckNoResourceAttr("stackit_telemetrylink.link", "labels.acc-test-2"),
					resource.TestCheckResourceAttr("stackit_telemetrylink.link", "access_token_wo_version", testutil.ConvertConfigVariable(testConfigVarsMaxUpdated()["access_token_wo_version"])),
					// access_token_wo is write-only and must never be persisted to state
					resource.TestCheckNoResourceAttr("stackit_telemetrylink.link", "access_token_wo"),
					resource.TestCheckResourceAttrSet("stackit_telemetrylink.link", "telemetry_router_id"),
					resource.TestCheckResourceAttrSet("stackit_telemetrylink.link", "id"),
					resource.TestCheckResourceAttrSet("stackit_telemetrylink.link", "create_time"),
					resource.TestCheckResourceAttrSet("stackit_telemetrylink.link", "status"),
				),
			},
			// Token rotation - increment access_token_wo_version 1 -> 2. The write-only
			// access_token_wo value is re-sent to the API; all other fields must be unchanged.
			{
				ConfigVariables: testConfigVarsMaxRotated(),
				Config:          testutil.NewConfigBuilder().EnableBetaResources(true).BuildProviderConfig() + resourceMax,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("stackit_telemetrylink.link", "access_token_wo_version", testutil.ConvertConfigVariable(testConfigVarsMaxRotated()["access_token_wo_version"])),
					resource.TestCheckResourceAttr("stackit_telemetrylink.link", "display_name", testutil.ConvertConfigVariable(testConfigVarsMaxRotated()["display_name"])),
					resource.TestCheckResourceAttr("stackit_telemetrylink.link", "description", testutil.ConvertConfigVariable(testConfigVarsMaxRotated()["description"])),
					// access_token_wo is write-only and must never be persisted to state
					resource.TestCheckNoResourceAttr("stackit_telemetrylink.link", "access_token_wo"),
					resource.TestCheckResourceAttrSet("stackit_telemetrylink.link", "telemetry_router_id"),
					resource.TestCheckResourceAttrSet("stackit_telemetrylink.link", "id"),
					resource.TestCheckResourceAttrSet("stackit_telemetrylink.link", "create_time"),
					resource.TestCheckResourceAttrSet("stackit_telemetrylink.link", "status"),
				),
			},
			// Remove labels - an empty labels map must delete the existing
			// labels via null values in the partial update payload.
			{
				ConfigVariables: testConfigVarsMaxLabelsRemoved(),
				Config:          testutil.NewConfigBuilder().EnableBetaResources(true).BuildProviderConfig() + resourceMax,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("stackit_telemetrylink.link", "labels.%", "0"),
					resource.TestCheckResourceAttr("stackit_telemetrylink.link", "display_name", testutil.ConvertConfigVariable(testConfigVarsMaxLabelsRemoved()["display_name"])),
				),
			},
			// Deletion handled by framework
		},
	})
}

func testAccCheckDestroy(s *terraform.State) error {
	checkFunctions := []func(s *terraform.State) error{
		testAccCheckTelemetryLinkDestroy,
	}

	var errs []error

	wg := sync.WaitGroup{}
	wg.Add(len(checkFunctions))

	for _, f := range checkFunctions {
		go func() {
			err := f(s)
			if err != nil {
				errs = append(errs, err)
			}

			wg.Done()
		}()
	}

	wg.Wait()

	return errors.Join(errs...)
}

func testAccCheckTelemetryLinkDestroy(s *terraform.State) error {
	ctx := context.Background()

	client, err := telemetrylink.NewAPIClient(testutil.NewConfigBuilder().BuildClientOptions(testutil.TelemetryLinkCustomEndpoint, false)...)
	if err != nil {
		return fmt.Errorf("creating client: %w", err)
	}

	type link struct {
		resourceType string
		resourceId   string
		region       string
	}

	var linksToDestroy []link
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "stackit_telemetrylink" {
			continue
		}

		parts := strings.Split(rs.Primary.ID, core.Separator)
		linksToDestroy = append(linksToDestroy, link{
			resourceType: parts[0],
			resourceId:   parts[1],
			region:       parts[2],
		})
	}

	var errs []error
	for _, l := range linksToDestroy {
		var err error
		switch l.resourceType {
		case "organization":
			err = client.DefaultAPI.DeleteOrganizationTelemetryLink(ctx, l.resourceId, l.region).Execute()
			if err != nil {
				var oapiErr *oapierror.GenericOpenAPIError
				if errors.As(err, &oapiErr) {
					if oapiErr.StatusCode == http.StatusNotFound {
						continue
					}
				}

				errs = append(errs, fmt.Errorf("deleting link %s %s: %w", l.resourceType, l.resourceId, err))

				continue
			}

			_, err = telemetrylinkWait.DeleteOrganizationTelemetryLinkWaitHandler(ctx, client.DefaultAPI, l.resourceId, l.region).WaitWithContext(ctx)
		case "folder":
			err = client.DefaultAPI.DeleteFolderTelemetryLink(ctx, l.resourceId, l.region).Execute()
			if err != nil {
				var oapiErr *oapierror.GenericOpenAPIError
				if errors.As(err, &oapiErr) {
					if oapiErr.StatusCode == http.StatusNotFound {
						continue
					}
				}

				errs = append(errs, fmt.Errorf("deleting link %s %s: %w", l.resourceType, l.resourceId, err))

				continue
			}

			_, err = telemetrylinkWait.DeleteFolderTelemetryLinkWaitHandler(ctx, client.DefaultAPI, l.resourceId, l.region).WaitWithContext(ctx)
		case "project":
			err = client.DefaultAPI.DeleteProjectTelemetryLink(ctx, l.resourceId, l.region).Execute()
			if err != nil {
				var oapiErr *oapierror.GenericOpenAPIError
				if errors.As(err, &oapiErr) {
					if oapiErr.StatusCode == http.StatusNotFound {
						continue
					}
				}

				errs = append(errs, fmt.Errorf("deleting link %s %s: %w", l.resourceType, l.resourceId, err))

				continue
			}

			_, err = telemetrylinkWait.DeleteProjectTelemetryLinkWaitHandler(ctx, client.DefaultAPI, l.resourceId, l.region).WaitWithContext(ctx)
		}

		if err != nil {
			errs = append(errs, fmt.Errorf("deleting link %s %s: %w", l.resourceType, l.resourceId, err))
		}
	}

	return errors.Join(errs...)
}
