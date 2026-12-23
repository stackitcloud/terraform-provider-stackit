variable "organization_id" {}
variable "service_account_mail" {}
variable "setup_name" {}
variable "region" {}
variable "name" {}
variable "availability_zone" {}
variable "description" {}
variable "label" {}

# no test candidate, just needed for the testing setup
resource "stackit_network_area" "network_area" {
  organization_id = var.organization_id
  name            = var.setup_name
}

# no test candidate, just needed for the testing setup
resource "stackit_network_area_region" "network_area_region" {
  organization_id = var.organization_id
  network_area_id = stackit_network_area.network_area.network_area_id
  region          = var.region
  ipv4 = {
    network_ranges = [
      {
        prefix = "10.0.0.0/16"
      },
      {
        prefix = "10.2.2.0/24"
      }
    ]
    transfer_network = "10.1.2.0/24"
  }
}

# no test candidate, just needed for the testing setup
resource "stackit_resourcemanager_project" "project" {
  parent_container_id = stackit_network_area.network_area.organization_id
  name                = var.setup_name
  labels = {
    "networkArea" = stackit_network_area.network_area.network_area_id
  }
  owner_email = var.service_account_mail

  depends_on = [stackit_network_area_region.network_area_region]
}

resource "stackit_sfs_nfs_server" "nfs_server" {
  project_id        = stackit_resourcemanager_project.project.project_id
  region            = var.region
  name              = var.name
  availability_zone = var.availability_zone
  description       = var.description
  labels = {
    label = var.label
  }
  network = {
    sna = {
      id = stackit_network_area.network_area.network_area_id
    }
  }
  resource_pool_encryption = {
    platform_managed = {}
  }

  timeouts = {
    create = "33m"
    read   = "30m"
    update = "33m"
    delete = "33m"
  }
}
