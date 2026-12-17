data "stackit_vpc_routing_table_static_route" "example" {
  project_id       = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
  vpc_id           = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
  routing_table_id = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
  route_id         = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
}
