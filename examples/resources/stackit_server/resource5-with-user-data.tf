# Server with user data (cloud-init)
resource "stackit_network" "network" {
  project_id         = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
  name               = "example-network"
  ipv4_nameservers   = ["192.0.2.0", "198.51.100.0", "203.0.113.0"]
  ipv4_prefix_length = 24
}

resource "stackit_network_interface" "nic_user_data" {
  project_id = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
  network_id = stackit_network.network.network_id
}

resource "stackit_network_interface" "nic_user_data_from_file" {
  project_id = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
  network_id = stackit_network.network.network_id
}

resource "stackit_server" "user-data" {
  project_id = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
  boot_volume = {
    size        = 64
    source_type = "image"
    source_id   = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
  }
  name         = "example-server"
  machine_type = "g2i.1"
  user_data    = "#!/bin/bash\n/bin/su"
  network_interfaces = [
    stackit_network_interface.nic_user_data.network_interface_id
  ]
}

resource "stackit_server" "user-data-from-file" {
  project_id = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
  boot_volume = {
    size        = 64
    source_type = "image"
    source_id   = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
  }
  name         = "example-server"
  machine_type = "g2i.1"
  user_data    = file("${path.module}/cloud-init.yaml")
  network_interfaces = [
    stackit_network_interface.nic_user_data_from_file.network_interface_id
  ]
}
