package sfs

import (
	"fmt"
	"net/http"
	"regexp"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	sfs "github.com/stackitcloud/stackit-sdk-go/services/sfs/v1api"

	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/testutil"
)

func TestSfsResourcePoolSavesIDsOnError(t *testing.T) {
	projectId := uuid.NewString()
	instanceId := uuid.NewString()

	const (
		region = "eu01"
	)

	s := testutil.NewMockServer(t)
	defer s.Server.Close()

	tfConfig := fmt.Sprintf(`
provider "stackit" {
	default_region = "%s"
	sfs_custom_endpoint = "%s"
	service_account_token = "mock-server-needs-no-auth"
	enable_beta_resources = true
}
resource "stackit_sfs_resource_pool" "resourcepool" {
  project_id        = "%s"
  name              = "sfs-instance"
  availability_zone = "eu01-m"
  performance_class = "Standard"
  size_gigabytes    = 512
  ip_acl            = ["192.168.2.0/24"]
}
`, region, s.Server.URL, projectId)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testutil.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				PreConfig: func() {
					s.Reset(
						testutil.MockResponse{
							Description: "create instance",
							ToJsonBody: sfs.CreateResourcePoolResponse{
								ResourcePool: &sfs.ResourcePool{
									Id: new(instanceId),
								},
							},
						},
						testutil.MockResponse{
							Description: "failing waiter",
							StatusCode:  http.StatusInternalServerError,
						},
					)
				},
				Config:      tfConfig,
				ExpectError: regexp.MustCompile("Error creating resource pool.*"),
			},
			{
				PreConfig: func() {
					s.Reset(
						testutil.MockResponse{
							Description: "refresh",
							Handler: func(w http.ResponseWriter, req *http.Request) {
								expected := fmt.Sprintf("/v1/projects/%s/regions/%s/resourcePools/%s", projectId, region, instanceId)
								if req.URL.Path != expected {
									t.Errorf("expected request to %s, got %s", expected, req.URL.Path)
								}

								w.WriteHeader(http.StatusInternalServerError)
							},
						},
						testutil.MockResponse{Description: "delete", StatusCode: http.StatusAccepted},
						testutil.MockResponse{
							Description: "delete waiter",
							StatusCode:  http.StatusNotFound,
						},
					)
				},
				RefreshState: true,
				ExpectError:  regexp.MustCompile("Error reading resource pool*"),
			},
		},
	})
}

func TestSfsShareSavesIDsOnError(t *testing.T) {
	projectId := uuid.NewString()
	instanceId := uuid.NewString()
	resourcePoolId := uuid.NewString()

	const (
		region = "eu01"
	)

	s := testutil.NewMockServer(t)
	defer s.Server.Close()

	tfConfig := fmt.Sprintf(`
provider "stackit" {
	default_region = "%s"
	sfs_custom_endpoint = "%s"
	service_account_token = "mock-server-needs-no-auth"
	enable_beta_resources = true
}
resource "stackit_sfs_share" "example" {
  project_id                 = "%s"
  resource_pool_id           = "%s"
  name                       = "my-nfs-share"
  export_policy              = "high-performance-class"
  space_hard_limit_gigabytes = 32
}
`, region, s.Server.URL, projectId, resourcePoolId)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testutil.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				PreConfig: func() {
					s.Reset(
						testutil.MockResponse{
							Description: "create instance",
							ToJsonBody: sfs.CreateShareResponse{
								Share: &sfs.Share{
									Id: new(instanceId),
								},
							},
						},
						testutil.MockResponse{
							Description: "failing waiter",
							StatusCode:  http.StatusInternalServerError,
						},
					)
				},
				Config:      tfConfig,
				ExpectError: regexp.MustCompile("Error creating share.*"),
			},
			{
				PreConfig: func() {
					s.Reset(
						testutil.MockResponse{
							Description: "refresh",
							Handler: func(w http.ResponseWriter, req *http.Request) {
								expected := fmt.Sprintf("/v1/projects/%s/regions/%s/resourcePools/%s/shares/%s", projectId, region, resourcePoolId, instanceId)
								if req.URL.Path != expected {
									t.Errorf("expected request to %s, got %s", expected, req.URL.Path)
								}

								w.WriteHeader(http.StatusInternalServerError)
							},
						},
						testutil.MockResponse{Description: "delete", StatusCode: http.StatusAccepted},
						testutil.MockResponse{
							Description: "delete waiter",
							StatusCode:  http.StatusNotFound,
						},
					)
				},
				RefreshState: true,
				ExpectError:  regexp.MustCompile("Error reading share*"),
			},
		},
	})
}

// TestSfsResourcePoolCreateTimeout asserts that the configured `timeouts.create` bounds the create wait. Only the
// create timeout is covered: read, update and delete would each need a successful create beforehand, which makes
// those tests slow and flaky.
func TestSfsResourcePoolCreateTimeout(t *testing.T) {
	projectId := uuid.NewString()

	s := testutil.NewMockServer(t)
	defer s.Server.Close()

	tfConfig := fmt.Sprintf(`
provider "stackit" {
	default_region = "eu01"
	sfs_custom_endpoint = "%s"
	service_account_token = "mock-server-needs-no-auth"
	enable_beta_resources = true
}
resource "stackit_sfs_resource_pool" "resourcepool" {
  project_id        = "%s"
  name              = "sfs-instance"
  availability_zone = "eu01-m"
  performance_class = "Standard"
  size_gigabytes    = 512
  ip_acl            = ["192.168.2.0/24"]

  timeouts = {
    create = "10ms"
    read   = "10ms"
    update = "10ms"
    delete = "10ms"
  }
}
`, s.Server.URL, projectId)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testutil.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				PreConfig: func() {
					s.Reset(testutil.MockResponse{
						Description: "answers later than the configured timeout allows",
						Handler: func(_ http.ResponseWriter, r *http.Request) {
							select {
							case <-r.Context().Done():
							case <-time.After(20 * time.Millisecond):
							}
						},
					})
				},
				Config:      tfConfig,
				ExpectError: regexp.MustCompile("deadline exceeded"),
			},
		},
	})
}

func TestSfsNFSServerXORValidation(t *testing.T) {
	projectId := uuid.NewString()
	vpcId := uuid.NewString()
	snaId := uuid.NewString()

	providerCfg := `
provider "stackit" {
	default_region = "eu01"
	service_account_token = "mock-server-needs-no-auth"
}
`

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testutil.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerCfg + fmt.Sprintf(`
resource "stackit_sfs_nfs_server" "example" {
  project_id        = "%s"
  name              = "my-nfs-server"
  availability_zone = "eu01-m"
  network = {
    vpc = { id = "%s" }
    sna = { id = "%s" }
  }
}
`, projectId, vpcId, snaId),
				ExpectError: regexp.MustCompile("Invalid Attribute Combination"),
			},
			{
				Config: providerCfg + fmt.Sprintf(`
resource "stackit_sfs_nfs_server" "example" {
  project_id        = "%s"
  name              = "my-nfs-server"
  availability_zone = "eu01-m"
  network = {}
}
`, projectId),
				ExpectError: regexp.MustCompile("Invalid Attribute Combination"),
			},
			{
				Config: providerCfg + fmt.Sprintf(`
resource "stackit_sfs_nfs_server" "example" {
  project_id        = "%s"
  name              = "my-nfs-server"
  availability_zone = "eu01-m"
  network = {
    vpc = { id = "%s" }
  }
  resource_pool_encryption = {
    platform_managed = {}
    kmip = {
      primary_key_servers = ["kmip.example.com:5696"]
      server_ca_certs     = ["ca-pem"]
      client_identity = {
        cert                   = "cert-pem"
        private_key_wo         = "key-pem"
        private_key_wo_version = 1
      }
    }
  }
}
`, projectId, vpcId),
				ExpectError: regexp.MustCompile("Invalid Attribute Combination"),
			},
			{
				Config: providerCfg + fmt.Sprintf(`
resource "stackit_sfs_nfs_server" "example" {
  project_id        = "%s"
  name              = "my-nfs-server"
  availability_zone = "eu01-m"
  network = {
    vpc = { id = "%s" }
  }
  resource_pool_encryption = {}
}
`, projectId, vpcId),
				ExpectError: regexp.MustCompile("Invalid Attribute Combination"),
			},
		},
	})
}
