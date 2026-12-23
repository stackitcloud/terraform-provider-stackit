variable "project_id" {}
variable "name" {}
variable "availability_zone" {}

data "stackit_iaas_project" "current" {
  project_id = var.project_id
}

resource "stackit_sfs_nfs_server" "nfs_server" {
  project_id        = var.project_id
  name              = var.name
  availability_zone = var.availability_zone
  network = {
    sna = {
      id = data.stackit_iaas_project.current.area_id
    }
  }
}
