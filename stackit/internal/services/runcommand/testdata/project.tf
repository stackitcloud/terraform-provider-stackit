variable "parent_container_id" {}
variable "project_name" {}
variable "owner_email" {}
variable "server_name" {}
variable "network_name" {}
variable "security_group_name" {}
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
resource "stackit_security_group" "sg" {
  project_id = stackit_resourcemanager_project.project.project_id
  name       = var.security_group_name
}

# no test candidate, just needed for the testing setup
# The run command agent doesn't listen on any port (no ingress needed). It needs DHCP (egress UDP 67)
# to get an IP at boot and polls the metadata service (egress TCP 80 to 169.254.169.254).
# New security groups come with default "allow all" egress rules; these rules document the minimum.
resource "stackit_security_group_rule" "dhcp_egress" {
  project_id        = stackit_resourcemanager_project.project.project_id
  security_group_id = stackit_security_group.sg.security_group_id
  direction         = "egress"
  ether_type        = "IPv4"
  protocol = {
    name = "udp"
  }
  port_range = {
    min = 67
    max = 67
  }
}

# no test candidate, just needed for the testing setup
resource "stackit_security_group_rule" "agent_metadata_egress" {
  project_id        = stackit_resourcemanager_project.project.project_id
  security_group_id = stackit_security_group.sg.security_group_id
  direction         = "egress"
  ether_type        = "IPv4"
  ip_range          = "169.254.169.254/32"
  protocol = {
    name = "tcp"
  }
  port_range = {
    min = 80
    max = 80
  }
}

# no test candidate, just needed for the testing setup
resource "stackit_network_interface" "nic" {
  project_id         = stackit_resourcemanager_project.project.project_id
  network_id         = stackit_network.network.network_id
  security_group_ids = [stackit_security_group.sg.security_group_id]
}
