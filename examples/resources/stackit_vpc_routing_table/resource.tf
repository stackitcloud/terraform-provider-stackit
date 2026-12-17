resource "stackit_vpc_region" "example-region" {
  project_id = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
  vpc_id     = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
}

resource "stackit_vpc_routing_table" "example" {
  # VPC Routing table can only be created after the VPC is enabled for the region
  depends_on = [stackit_vpc_region.example-region]

  project_id = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
  vpc_id     = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
  name       = "example"
  labels = {
    "key" = "value"
  }
}
