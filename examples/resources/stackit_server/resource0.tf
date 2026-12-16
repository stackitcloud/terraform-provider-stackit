resource "stackit_network" "example" {
  project_id         = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
  name               = "example-network"
  ipv4_nameservers   = ["192.0.2.0", "198.51.100.0", "203.0.113.0"]
  ipv4_prefix_length = 24
}

resource "stackit_network_interface" "example" {
  project_id = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
  network_id = stackit_network.example.network_id
}

resource "stackit_server" "example" {
  project_id = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
  name       = "example-server"
  boot_volume = {
    size        = 64
    source_type = "image"
    source_id   = "7b10e105-295b-4369-b6e0-567ec940a02b" // Ubuntu 24.04
  }
  availability_zone = "eu01-1"
  machine_type      = "g2i.1"
  config_drive      = true
  network_interfaces = [
    stackit_network_interface.example.network_interface_id
  ]
}