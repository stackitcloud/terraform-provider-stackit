package serverbackup_test

import (
	"context"
	_ "embed"
	"fmt"
	"maps"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stackitcloud/stackit-sdk-go/core/utils"
	iaas "github.com/stackitcloud/stackit-sdk-go/services/iaas/v2api"
	serverbackup "github.com/stackitcloud/stackit-sdk-go/services/serverbackup/v2api"

	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/core"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/testutil"
)

const (
	// API identifier for RRWG
	productId = "server-backup"
)

var (
	//go:embed testdata/resource-min.tf
	resourceMinConfig string

	//go:embed testdata/resource-max.tf
	resourceMaxConfig string

	//go:embed testdata/datasource.tf
	datasourceConfig string
)

var testConfigVarsMin = config.Variables{
	"project_id":       config.StringVariable(testutil.ProjectId),
	"schedule_name":    config.StringVariable("tf-acc-" + acctest.RandStringFromCharSet(8, acctest.CharSetAlpha)),
	"rrule":            config.StringVariable("DTSTART;TZID=Europe/Berlin:20240101T010000 RRULE:FREQ=WEEKLY;INTERVAL=1;BYDAY=MO,TU,WE,TH,FR,SA"),
	"enabled":          config.BoolVariable(true),
	"backup_name":      config.StringVariable("tf-acc-" + acctest.RandStringFromCharSet(8, acctest.CharSetAlpha)),
	"retention_period": config.IntegerVariable(14),
	"server_name":      config.StringVariable(fmt.Sprintf("tf-acc-%s", acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum))),
	"network_name":     config.StringVariable(fmt.Sprintf("tf-acc-%s", acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum))),
	"machine_type":     config.StringVariable("t1.1"),
	// image needs to contain the STACKIT Server Agent
	"image_id": config.StringVariable("fb5b3fa8-5e20-478a-929a-2b7da1676b18"),
}

var testConfigVarsMax = config.Variables{
	"project_id":       config.StringVariable(testutil.ProjectId),
	"schedule_name":    config.StringVariable("tf-acc-" + acctest.RandStringFromCharSet(8, acctest.CharSetAlpha)),
	"rrule":            config.StringVariable("DTSTART;TZID=Europe/Berlin:20240107T010000 RRULE:FREQ=WEEKLY;INTERVAL=1;BYDAY=SU"),
	"enabled":          config.BoolVariable(true),
	"backup_name":      config.StringVariable("tf-acc-" + acctest.RandStringFromCharSet(8, acctest.CharSetAlpha)),
	"retention_period": config.IntegerVariable(14),
	"region":           config.StringVariable("eu01"),
	"server_name":      config.StringVariable(fmt.Sprintf("tf-acc-%s", acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum))),
	"network_name":     config.StringVariable(fmt.Sprintf("tf-acc-%s", acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum))),
	"machine_type":     config.StringVariable("t1.1"),
	// image needs to contain the STACKIT Server Agent
	"image_id": config.StringVariable("fb5b3fa8-5e20-478a-929a-2b7da1676b18"),
}

func configVarsInvalid(vars config.Variables) config.Variables {
	tempConfig := maps.Clone(vars)
	tempConfig["retention_period"] = config.IntegerVariable(0)
	return tempConfig
}

func configVarsMinUpdated() config.Variables {
	tempConfig := maps.Clone(testConfigVarsMin)
	tempConfig["retention_period"] = config.IntegerVariable(12)

	return tempConfig
}

func configVarsMaxUpdated() config.Variables {
	tempConfig := maps.Clone(testConfigVarsMax)
	tempConfig["retention_period"] = config.IntegerVariable(12)
	return tempConfig
}

func TestAccServerBackupScheduleMinResource(t *testing.T) {
	testutil.PrintMetadata(t, testutil.AccTestMetadata{
		ProductId: productId,
	})

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testutil.TestAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeTestCheckFunc(
			testAccCheckServerBackupScheduleDestroy,
			testAccCheckServerDestroy,
		),
		Steps: []resource.TestStep{
			// Creation fail
			{
				Config:          testutil.NewConfigBuilder().EnableBetaResources(true).BuildProviderConfig() + "\n" + resourceMinConfig,
				ConfigVariables: configVarsInvalid(testConfigVarsMin),
				ExpectError:     regexp.MustCompile(`.*backup_properties.retention_period value must be at least 1*`),
			},
			// Creation
			{
				Config:          testutil.NewConfigBuilder().EnableBetaResources(true).BuildProviderConfig() + "\n" + resourceMinConfig,
				ConfigVariables: testConfigVarsMin,
				Check: resource.ComposeAggregateTestCheckFunc(
					// Backup schedule data
					resource.TestCheckResourceAttr("stackit_server_backup_schedule.test_schedule", "project_id", testutil.ConvertConfigVariable(testConfigVarsMin["project_id"])),
					resource.TestCheckResourceAttrSet("stackit_server_backup_schedule.test_schedule", "backup_schedule_id"),
					resource.TestCheckResourceAttrSet("stackit_server_backup_schedule.test_schedule", "id"),
					resource.TestCheckResourceAttr("stackit_server_backup_schedule.test_schedule", "name", testutil.ConvertConfigVariable(testConfigVarsMin["schedule_name"])),
					resource.TestCheckResourceAttr("stackit_server_backup_schedule.test_schedule", "rrule", testutil.ConvertConfigVariable(testConfigVarsMin["rrule"])),
					resource.TestCheckResourceAttr("stackit_server_backup_schedule.test_schedule", "enabled", strconv.FormatBool(true)),
					resource.TestCheckResourceAttr("stackit_server_backup_schedule.test_schedule", "backup_properties.name", testutil.ConvertConfigVariable(testConfigVarsMin["backup_name"])),

					// server
					resource.TestCheckResourceAttrSet("stackit_server_backup_schedule.test_schedule", "server_id"),

					// enable
					resource.TestCheckResourceAttrSet("stackit_server_backup_enable.enable", "server_id"),
					resource.TestCheckResourceAttr("stackit_server_backup_enable.enable", "enabled", "true"),
				),
			},
			// data source
			{
				Config:          testutil.NewConfigBuilder().EnableBetaResources(true).BuildProviderConfig() + "\n" + resourceMinConfig + "\n" + datasourceConfig,
				ConfigVariables: testConfigVarsMin,
				Check: resource.ComposeAggregateTestCheckFunc(
					// Server backup schedule data
					resource.TestCheckResourceAttr("data.stackit_server_backup_schedule.schedule_data_test", "project_id", testutil.ConvertConfigVariable(testConfigVarsMin["project_id"])),
					resource.TestCheckResourceAttrSet("data.stackit_server_backup_schedule.schedule_data_test", "backup_schedule_id"),
					resource.TestCheckResourceAttrSet("data.stackit_server_backup_schedule.schedule_data_test", "id"),
					resource.TestCheckResourceAttr("data.stackit_server_backup_schedule.schedule_data_test", "name", testutil.ConvertConfigVariable(testConfigVarsMin["schedule_name"])),
					resource.TestCheckResourceAttr("data.stackit_server_backup_schedule.schedule_data_test", "rrule", testutil.ConvertConfigVariable(testConfigVarsMin["rrule"])),
					resource.TestCheckResourceAttr("data.stackit_server_backup_schedule.schedule_data_test", "enabled", strconv.FormatBool(true)),
					resource.TestCheckResourceAttr("data.stackit_server_backup_schedule.schedule_data_test", "backup_properties.name", testutil.ConvertConfigVariable(testConfigVarsMin["backup_name"])),

					// Server backup schedules data
					resource.TestCheckResourceAttr("data.stackit_server_backup_schedules.schedules_data_test", "project_id", testutil.ConvertConfigVariable(testConfigVarsMin["project_id"])),
					resource.TestCheckResourceAttrSet("data.stackit_server_backup_schedules.schedules_data_test", "id"),
					resource.TestCheckResourceAttrSet("data.stackit_server_backup_schedules.schedules_data_test", "server_id"),

					// enable
					resource.TestCheckResourceAttrSet("data.stackit_server_backup_enable.enable_test", "server_id"),
					resource.TestCheckResourceAttr("data.stackit_server_backup_enable.enable_test", "enabled", "true"),
				),
			},
			// Import
			{
				ResourceName:    "stackit_server_backup_schedule.test_schedule",
				ConfigVariables: testConfigVarsMin,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					r, ok := s.RootModule().Resources["stackit_server_backup_schedule.test_schedule"]
					if !ok {
						return "", fmt.Errorf("couldn't find resource stackit_server_backup_schedule.test_schedule")
					}

					scheduleId, ok := r.Primary.Attributes["backup_schedule_id"]
					if !ok {
						return "", fmt.Errorf("couldn't find attribute backup_schedule_id")
					}

					serverId, ok := r.Primary.Attributes["server_id"]
					if !ok {
						return "", fmt.Errorf("couldn't find attribute server_id")
					}

					return fmt.Sprintf("%s,%s,%s,%s", testutil.ProjectId, testutil.Region, serverId, scheduleId), nil
				},
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update
			{
				Config:          testutil.NewConfigBuilder().EnableBetaResources(true).BuildProviderConfig() + "\n" + resourceMinConfig,
				ConfigVariables: configVarsMinUpdated(),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("stackit_server_backup_schedule.test_schedule", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					// Backup schedule data
					resource.TestCheckResourceAttr("stackit_server_backup_schedule.test_schedule", "project_id", testutil.ConvertConfigVariable(configVarsMinUpdated()["project_id"])),
					resource.TestCheckResourceAttrSet("stackit_server_backup_schedule.test_schedule", "backup_schedule_id"),
					resource.TestCheckResourceAttrSet("stackit_server_backup_schedule.test_schedule", "id"),
					resource.TestCheckResourceAttr("stackit_server_backup_schedule.test_schedule", "name", testutil.ConvertConfigVariable(configVarsMinUpdated()["schedule_name"])),
					resource.TestCheckResourceAttr("stackit_server_backup_schedule.test_schedule", "rrule", testutil.ConvertConfigVariable(configVarsMinUpdated()["rrule"])),
					resource.TestCheckResourceAttr("stackit_server_backup_schedule.test_schedule", "enabled", testutil.ConvertConfigVariable(configVarsMinUpdated()["enabled"])),
					resource.TestCheckResourceAttr("stackit_server_backup_schedule.test_schedule", "backup_properties.retention_period", testutil.ConvertConfigVariable(configVarsMinUpdated()["retention_period"])),
					resource.TestCheckResourceAttr("stackit_server_backup_schedule.test_schedule", "backup_properties.name", testutil.ConvertConfigVariable(configVarsMinUpdated()["backup_name"])),

					// server
					resource.TestCheckResourceAttrSet("stackit_server_backup_schedule.test_schedule", "server_id"),

					// enable
					resource.TestCheckResourceAttrSet("stackit_server_backup_enable.enable", "server_id"),
					resource.TestCheckResourceAttr("stackit_server_backup_enable.enable", "enabled", "true"),
				),
			},
			// Deletion is done by the framework implicitly
		},
	})
}

func TestAccServerBackupScheduleMaxResource(t *testing.T) {
	testutil.PrintMetadata(t, testutil.AccTestMetadata{
		ProductId: productId,
	})

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testutil.TestAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeTestCheckFunc(
			testAccCheckServerBackupScheduleDestroy,
			testAccCheckServerDestroy,
		),
		Steps: []resource.TestStep{
			// Creation fail
			{
				Config:          testutil.NewConfigBuilder().EnableBetaResources(true).BuildProviderConfig() + "\n" + resourceMaxConfig,
				ConfigVariables: configVarsInvalid(testConfigVarsMax),
				ExpectError:     regexp.MustCompile(`.*backup_properties.retention_period value must be at least 1*`),
			},
			// Creation
			{
				Config:          testutil.NewConfigBuilder().EnableBetaResources(true).BuildProviderConfig() + "\n" + resourceMaxConfig,
				ConfigVariables: testConfigVarsMax,
				Check: resource.ComposeAggregateTestCheckFunc(
					// Backup schedule data
					resource.TestCheckResourceAttr("stackit_server_backup_schedule.test_schedule", "project_id", testutil.ConvertConfigVariable(testConfigVarsMax["project_id"])),
					resource.TestCheckResourceAttrSet("stackit_server_backup_schedule.test_schedule", "backup_schedule_id"),
					resource.TestCheckResourceAttrSet("stackit_server_backup_schedule.test_schedule", "id"),
					resource.TestCheckResourceAttr("stackit_server_backup_schedule.test_schedule", "name", testutil.ConvertConfigVariable(testConfigVarsMax["schedule_name"])),
					resource.TestCheckResourceAttr("stackit_server_backup_schedule.test_schedule", "rrule", testutil.ConvertConfigVariable(testConfigVarsMax["rrule"])),
					resource.TestCheckResourceAttr("stackit_server_backup_schedule.test_schedule", "enabled", strconv.FormatBool(true)),
					resource.TestCheckResourceAttr("stackit_server_backup_schedule.test_schedule", "backup_properties.name", testutil.ConvertConfigVariable(testConfigVarsMax["backup_name"])),

					// server
					resource.TestCheckResourceAttrSet("stackit_server_backup_schedule.test_schedule", "server_id"),

					// enable
					resource.TestCheckResourceAttrSet("stackit_server_backup_enable.enable", "server_id"),
					resource.TestCheckResourceAttr("stackit_server_backup_enable.enable", "enabled", "true"),
				),
			},
			// data source
			{
				Config:          testutil.NewConfigBuilder().EnableBetaResources(true).BuildProviderConfig() + "\n" + resourceMaxConfig + "\n" + datasourceConfig,
				ConfigVariables: testConfigVarsMax,
				Check: resource.ComposeAggregateTestCheckFunc(
					// Server backup schedule data
					resource.TestCheckResourceAttr("data.stackit_server_backup_schedule.schedule_data_test", "project_id", testutil.ConvertConfigVariable(testConfigVarsMax["project_id"])),
					resource.TestCheckResourceAttrSet("data.stackit_server_backup_schedule.schedule_data_test", "backup_schedule_id"),
					resource.TestCheckResourceAttrSet("data.stackit_server_backup_schedule.schedule_data_test", "id"),
					resource.TestCheckResourceAttr("data.stackit_server_backup_schedule.schedule_data_test", "name", testutil.ConvertConfigVariable(testConfigVarsMax["schedule_name"])),
					resource.TestCheckResourceAttr("data.stackit_server_backup_schedule.schedule_data_test", "rrule", testutil.ConvertConfigVariable(testConfigVarsMax["rrule"])),
					resource.TestCheckResourceAttr("data.stackit_server_backup_schedule.schedule_data_test", "enabled", strconv.FormatBool(true)),
					resource.TestCheckResourceAttr("data.stackit_server_backup_schedule.schedule_data_test", "backup_properties.name", testutil.ConvertConfigVariable(testConfigVarsMax["backup_name"])),

					// Server backup schedules data
					resource.TestCheckResourceAttr("data.stackit_server_backup_schedules.schedules_data_test", "project_id", testutil.ConvertConfigVariable(testConfigVarsMax["project_id"])),
					resource.TestCheckResourceAttrSet("data.stackit_server_backup_schedules.schedules_data_test", "id"),
					resource.TestCheckResourceAttrSet("data.stackit_server_backup_schedules.schedules_data_test", "server_id"),

					// enable
					resource.TestCheckResourceAttrSet("data.stackit_server_backup_enable.enable_test", "server_id"),
					resource.TestCheckResourceAttr("data.stackit_server_backup_enable.enable_test", "enabled", "true"),
				),
			},
			// Import
			{
				ResourceName:    "stackit_server_backup_schedule.test_schedule",
				ConfigVariables: testConfigVarsMax,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					r, ok := s.RootModule().Resources["stackit_server_backup_schedule.test_schedule"]
					if !ok {
						return "", fmt.Errorf("couldn't find resource stackit_server_backup_schedule.test_schedule")
					}

					scheduleId, ok := r.Primary.Attributes["backup_schedule_id"]
					if !ok {
						return "", fmt.Errorf("couldn't find attribute backup_schedule_id")
					}

					serverId, ok := r.Primary.Attributes["server_id"]
					if !ok {
						return "", fmt.Errorf("couldn't find attribute server_id")
					}

					return fmt.Sprintf("%s,%s,%s,%s", testutil.ProjectId, testutil.Region, serverId, scheduleId), nil
				},
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update
			{
				Config:          testutil.NewConfigBuilder().EnableBetaResources(true).BuildProviderConfig() + "\n" + resourceMaxConfig,
				ConfigVariables: configVarsMaxUpdated(),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("stackit_server_backup_schedule.test_schedule", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					// Backup schedule data
					resource.TestCheckResourceAttr("stackit_server_backup_schedule.test_schedule", "project_id", testutil.ConvertConfigVariable(configVarsMaxUpdated()["project_id"])),
					resource.TestCheckResourceAttrSet("stackit_server_backup_schedule.test_schedule", "backup_schedule_id"),
					resource.TestCheckResourceAttrSet("stackit_server_backup_schedule.test_schedule", "id"),
					resource.TestCheckResourceAttr("stackit_server_backup_schedule.test_schedule", "name", testutil.ConvertConfigVariable(configVarsMaxUpdated()["schedule_name"])),
					resource.TestCheckResourceAttr("stackit_server_backup_schedule.test_schedule", "rrule", testutil.ConvertConfigVariable(configVarsMaxUpdated()["rrule"])),
					resource.TestCheckResourceAttr("stackit_server_backup_schedule.test_schedule", "enabled", testutil.ConvertConfigVariable(configVarsMaxUpdated()["enabled"])),
					resource.TestCheckResourceAttr("stackit_server_backup_schedule.test_schedule", "backup_properties.retention_period", testutil.ConvertConfigVariable(configVarsMaxUpdated()["retention_period"])),
					resource.TestCheckResourceAttr("stackit_server_backup_schedule.test_schedule", "backup_properties.name", testutil.ConvertConfigVariable(configVarsMaxUpdated()["backup_name"])),

					// server
					resource.TestCheckResourceAttrSet("stackit_server_backup_schedule.test_schedule", "server_id"),

					// enable
					resource.TestCheckResourceAttrSet("stackit_server_backup_enable.enable", "server_id"),
					resource.TestCheckResourceAttr("stackit_server_backup_enable.enable", "enabled", "true"),
				),
			},
			// Deletion is done by the framework implicitly
		},
	})
}

func testAccCheckServerBackupScheduleDestroy(s *terraform.State) error {
	ctx := context.Background()

	client, err := serverbackup.NewAPIClient(testutil.NewConfigBuilder().BuildClientOptions(testutil.ServerBackupCustomEndpoint, false)...)
	if err != nil {
		return fmt.Errorf("creating serverbackup client: %w", err)
	}

	var serverId string
	for _, rs := range s.RootModule().Resources {
		if rs.Type == "stackit_server" {
			// server terraform ID: "[project_id],[region],[server_id]"
			serverId = strings.Split(rs.Primary.ID, core.Separator)[2]
			break
		}
	}

	if serverId == "" {
		return fmt.Errorf("could not find server ID in state")
	}

	schedulesToDestroy := []string{}
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "stackit_server_backup_schedule" {
			continue
		}
		// server backup schedule terraform ID: "[project_id],[server_id],[backup_schedule_id]"
		scheduleId := strings.Split(rs.Primary.ID, core.Separator)[3]
		schedulesToDestroy = append(schedulesToDestroy, scheduleId)
	}

	schedulesResp, err := client.DefaultAPI.ListBackupSchedules(ctx, testutil.ProjectId, serverId, testutil.Region).Execute()
	// The destroy functions are called after all resources are cleaned up.
	// If the server was successfully destroyed we should see a 404 here.
	if err != nil {
		if strings.Contains(err.Error(), "404") || strings.Contains(err.Error(), "Server not found") {
			return nil
		}
		return fmt.Errorf("getting schedulesResp: %w", err)
	}

	schedules := schedulesResp.Items
	for i := range schedules {
		if schedules[i].Id == 0 {
			continue
		}

		scheduleId := strconv.FormatInt(int64(schedules[i].Id), 10)
		if utils.Contains(schedulesToDestroy, scheduleId) {
			err := client.DefaultAPI.DeleteBackupSchedule(ctx, testutil.ProjectId, serverId, scheduleId, testutil.Region).Execute()
			if err != nil {
				return fmt.Errorf("destroying server backup schedule %s during CheckDestroy: %w", scheduleId, err)
			}
		}
	}

	return nil
}

// Additional function to check if the server was deleted if something went wrong in the first case.
func testAccCheckServerDestroy(s *terraform.State) error {
	ctx := context.Background()

	client, err := iaas.NewAPIClient(testutil.NewConfigBuilder().BuildClientOptions(testutil.IaaSCustomEndpoint, false)...)
	if err != nil {
		return fmt.Errorf("creating client: %w", err)
	}

	serversToDestroy := []string{}
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "stackit_server" {
			continue
		}
		// server terraform ID: "[project_id],[region],[server_id]"
		serverId := strings.Split(rs.Primary.ID, core.Separator)[2]
		serversToDestroy = append(serversToDestroy, serverId)
	}

	serversResp, err := client.DefaultAPI.ListServers(ctx, testutil.ProjectId, testutil.Region).Execute()
	if err != nil {
		return fmt.Errorf("getting serversResp: %w", err)
	}

	servers := serversResp.Items
	for i := range servers {
		if servers[i].Id == nil {
			continue
		}

		if utils.Contains(serversToDestroy, *servers[i].Id) {
			err := client.DefaultAPI.DeleteServer(ctx, testutil.ProjectId, testutil.Region, *servers[i].Id).Execute()
			if err != nil {
				return fmt.Errorf("destroying server %s during CheckDestroy: %w", *servers[i].Id, err)
			}
		}
	}

	return nil
}
