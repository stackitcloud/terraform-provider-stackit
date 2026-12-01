variable "project_id" {}
variable "name" {}
variable "description" {}
variable "username" {}
variable "password" {}
variable "password_version" {}

resource "stackit_containerregistry_artifactory" "this" {
  project_id = var.project_id
  name       = var.name
  proxy = {
    registry_type = "harbor"
    url           = "https://registry.onstackit.cloud"
    description   = var.description != "" ? var.description : null
    credentials = var.username != "" ? {
      access_key               = var.username
      access_secret_wo         = var.password
      access_secret_wo_version = var.password_version
    } : null
  }
}
