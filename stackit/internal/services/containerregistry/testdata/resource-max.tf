variable "project_id" {}
variable "name" {}
variable "description" {}

resource "stackit_containerregistry_artifactory" "this" {
  project_id = var.project_id
  name       = var.name
  proxy = {
    registry_type = "harbor"
    url           = "https://registry.onstackit.cloud"
    description   = var.description != "" ? var.description : null
  }
}
