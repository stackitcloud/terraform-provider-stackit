package runcommand_test

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stackitcloud/stackit-sdk-go/core/oapierror"
	iaas "github.com/stackitcloud/stackit-sdk-go/services/iaas/v2api"
	runcommand "github.com/stackitcloud/stackit-sdk-go/services/runcommand/v2api"
	serviceenablement "github.com/stackitcloud/stackit-sdk-go/services/serviceenablement/v2api"
	serviceenablementWait "github.com/stackitcloud/stackit-sdk-go/services/serviceenablement/v2api/wait"

	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/core"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/testutil"
)

const (
	productId = "run-command"
	// runCommandServiceId is the service which has to be enabled in a project to use the run command API
	runCommandServiceId = "cloud.stackit.run-command"
)

var (
	//go:embed testdata/project.tf
	projectConfig string

	//go:embed testdata/action.tf
	actionConfig string
)

func TestAccRunCommandAction(t *testing.T) {
	testutil.PrintMetadata(t, testutil.AccTestMetadata{
		ProductId: productId,
	})

	randSuffix := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

	testConfigVars := config.Variables{
		"parent_container_id": config.StringVariable(testutil.TestProjectParentContainerID),
		"project_name":        config.StringVariable(fmt.Sprintf("tf-acc-run-cmd-%s", randSuffix)),
		"owner_email":         config.StringVariable(testutil.TestProjectServiceAccountEmail),
		"server_name":         config.StringVariable(fmt.Sprintf("tf-acc-srv-%s", randSuffix)),
		"network_name":        config.StringVariable(fmt.Sprintf("tf-acc-net-%s", randSuffix)),
		"machine_type":        config.StringVariable("s3i.2"),
		"region":              config.StringVariable(testutil.Region),
		"availability_zone":   config.StringVariable("eu01-1"),
		"script":              config.StringVariable("echo 'acceptance test' > /root/acc-test.txt"),
	}

	providerConfig := testutil.NewConfigBuilder().EnableBetaResources(true).BuildProviderConfig()

	// projectId is the id of the project created in the first step
	var projectId string

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testutil.TestAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckServerDestroy,
			testAccCheckNicDestroy,
			testAccCheckNetworkDestroy,
		),
		Steps: []resource.TestStep{
			// Step 1: create a dedicated project for this test (incl. network setup)
			{
				Config:          providerConfig + "\n" + projectConfig,
				ConfigVariables: testConfigVars,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("stackit_resourcemanager_project.project", "project_id"),
					resource.TestCheckResourceAttr("stackit_network_interface.nic", "security", "false"),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources["stackit_resourcemanager_project.project"]
						if !ok {
							return fmt.Errorf("stackit_resourcemanager_project.project not found in state")
						}

						projectId = rs.Primary.Attributes["project_id"]

						return nil
					},
				),
			},
			// Step 2: enable the run command service in the project, create the server and trigger the action
			{
				PreConfig: func() {
					if err := enableRunCommandService(context.Background(), projectId, testutil.Region); err != nil {
						t.Fatalf("enabling run command service: %v", err)
					}
				},
				Config:          providerConfig + "\n" + projectConfig + "\n" + actionConfig,
				ConfigVariables: testConfigVars,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("stackit_server.server", "server_id"),
					resource.TestCheckResourceAttrPair("stackit_server.server", "project_id", "stackit_resourcemanager_project.project", "project_id"),
					resource.TestCheckResourceAttr("stackit_server.server", "availability_zone", "eu01-1"),
					testAccCheckRunCommandExecuted,
				),
			},
		},
	})
}

// enableRunCommandService enables the run command service for the given project via the service enablement API
// and waits until it's enabled. The provider can't enable this service, so the test calls the SDK directly.
func enableRunCommandService(ctx context.Context, projectId, region string) error {
	if projectId == "" {
		return fmt.Errorf("project id is empty")
	}

	client, err := serviceenablement.NewAPIClient(
		testutil.NewConfigBuilder().BuildClientOptions(testutil.ServiceEnablementCustomEndpoint, false)...,
	)
	if err != nil {
		return fmt.Errorf("creating service enablement client: %w", err)
	}

	if err := client.DefaultAPI.EnableServiceRegional(ctx, region, projectId, runCommandServiceId).Execute(); err != nil {
		return fmt.Errorf("calling API: %w", err)
	}

	if _, err := serviceenablementWait.EnableServiceWaitHandler(ctx, client.DefaultAPI, region, projectId, runCommandServiceId).WaitWithContext(ctx); err != nil {
		return fmt.Errorf("waiting for service enablement: %w", err)
	}

	return nil
}

// testAccCheckRunCommandExecuted verifies that at least one command was recorded
// for the server after the action_trigger fired.
func testAccCheckRunCommandExecuted(s *terraform.State) error {
	ctx := context.Background()

	client, err := runcommand.NewAPIClient(
		testutil.NewConfigBuilder().BuildClientOptions(testutil.RunCommandCustomEndpoint, false)...,
	)
	if err != nil {
		return fmt.Errorf("creating run command client: %w", err)
	}

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "stackit_server" {
			continue
		}
		// Terraform ID format: "[project_id],[region],[server_id]"
		parts := strings.Split(rs.Primary.ID, core.Separator)
		if len(parts) < 3 {
			return fmt.Errorf("unexpected server ID format: %s", rs.Primary.ID)
		}

		projectId, region, serverId := parts[0], parts[1], parts[2]

		cmdsResp, err := client.DefaultAPI.ListCommands(ctx, projectId, serverId, region).Execute()
		if err != nil {
			return fmt.Errorf("listing commands for server %s: %w", serverId, err)
		}

		if cmdsResp == nil || len(cmdsResp.GetItems()) == 0 {
			return fmt.Errorf("expected at least one command for server %s, got none", serverId)
		}

		return nil
	}

	return fmt.Errorf("no stackit_server resource found in state")
}

func testAccCheckNicDestroy(s *terraform.State) error {
	ctx := context.Background()

	client, err := iaas.NewAPIClient(
		testutil.NewConfigBuilder().BuildClientOptions(testutil.IaaSCustomEndpoint, false)...,
	)
	if err != nil {
		return fmt.Errorf("creating iaas client: %w", err)
	}

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "stackit_network_interface" {
			continue
		}

		parts := strings.Split(rs.Primary.ID, core.Separator)
		if len(parts) < 4 {
			return fmt.Errorf("unexpected network interface ID format: %s", rs.Primary.ID)
		}

		projectId, region, networkId, nicId := parts[0], parts[1], parts[2], parts[3]

		_, err := client.DefaultAPI.GetNic(ctx, projectId, region, networkId, nicId).Execute()
		if checkErr := checkNotFound(err, "network interface", nicId); checkErr != nil {
			return checkErr
		}
	}

	return nil
}

func testAccCheckNetworkDestroy(s *terraform.State) error {
	ctx := context.Background()

	client, err := iaas.NewAPIClient(
		testutil.NewConfigBuilder().BuildClientOptions(testutil.IaaSCustomEndpoint, false)...,
	)
	if err != nil {
		return fmt.Errorf("creating iaas client: %w", err)
	}

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "stackit_network" {
			continue
		}

		parts := strings.Split(rs.Primary.ID, core.Separator)
		if len(parts) < 3 {
			return fmt.Errorf("unexpected network ID format: %s", rs.Primary.ID)
		}

		projectId, region, networkId := parts[0], parts[1], parts[2]

		_, err := client.DefaultAPI.GetNetwork(ctx, projectId, region, networkId).Execute()
		if checkErr := checkNotFound(err, "network", networkId); checkErr != nil {
			return checkErr
		}
	}

	return nil
}

func testAccCheckServerDestroy(s *terraform.State) error {
	ctx := context.Background()

	client, err := iaas.NewAPIClient(
		testutil.NewConfigBuilder().BuildClientOptions(testutil.IaaSCustomEndpoint, false)...,
	)
	if err != nil {
		return fmt.Errorf("creating iaas client: %w", err)
	}

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "stackit_server" {
			continue
		}

		parts := strings.Split(rs.Primary.ID, core.Separator)
		if len(parts) < 3 {
			return fmt.Errorf("unexpected server ID format: %s", rs.Primary.ID)
		}

		projectId, region, serverId := parts[0], parts[1], parts[2]

		_, err := client.DefaultAPI.GetServer(ctx, projectId, region, serverId).Execute()
		if checkErr := checkNotFound(err, "server", serverId); checkErr != nil {
			return checkErr
		}
	}

	return nil
}

// checkNotFound returns nil only if err is an API error with status 404, which is the evidence that the
// resource was actually deleted. Any other outcome (no error, other status codes, transport errors) fails the check.
func checkNotFound(err error, resourceKind, id string) error {
	if err == nil {
		return fmt.Errorf("%s %s still exists after destroy", resourceKind, id)
	}

	oapiErr, ok := errors.AsType[*oapierror.GenericOpenAPIError](err)
	if ok && oapiErr.StatusCode == http.StatusNotFound {
		return nil
	}

	return fmt.Errorf("checking deletion of %s %s: %w", resourceKind, id, err)
}
