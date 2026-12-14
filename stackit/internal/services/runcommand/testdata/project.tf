variable "parent_container_id" {}
variable "project_name" {}
variable "owner_email" {}
variable "server_name" {}
variable "network_name" {}
variable "machine_type" {}
variable "region" {}
variable "availability_zone" {}
variable "script" {}

# no test candidate, just needed for the testing setup
resource "stackit_resourcemanager_project" "project" {
  parent_container_id = var.parent_container_id
  name                = var.project_name
  owner_email         = var.owner_email
}

# no test candidate, just needed for the testing setup
resource "stackit_network" "network" {
  project_id = stackit_resourcemanager_project.project.project_id
  name       = var.network_name
}

# no test candidate, just needed for the testing setup
resource "stackit_network_interface" "nic" {
  project_id = stackit_resourcemanager_project.project.project_id
  network_id = stackit_network.network.network_id
  security   = false
}
