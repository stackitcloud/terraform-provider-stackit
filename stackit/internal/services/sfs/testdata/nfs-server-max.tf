variable "project_id" {}
variable "region" {}
variable "name" {}
variable "availability_zone" {}
variable "description" {}
variable "label" {}

data "stackit_iaas_project" "current" {
  project_id = var.project_id
}

resource "stackit_sfs_nfs_server" "nfs_server" {
  project_id        = var.project_id
  region            = var.region
  name              = var.name
  availability_zone = var.availability_zone
  description       = var.description
  labels = {
    label = var.label
  }
  network = {
    sna = {
      id = data.stackit_iaas_project.current.area_id
    }
  }
  resource_pool_encryption = {
    platform_managed = {}
  }
}
