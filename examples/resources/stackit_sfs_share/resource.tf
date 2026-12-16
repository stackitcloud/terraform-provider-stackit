resource "stackit_sfs_share" "example" {
  project_id                 = "XXXXXXXX-XXXX-XXXX-XXXX-XXXXXXXXXXXX"
  resource_pool_id           = "YYYYYYYY-YYYY-YYYY-YYYY-YYYYYYYYYYYY"
  name                       = "my-nfs-share"
  export_policy              = "my-created-export-policy"
  space_hard_limit_gigabytes = 32
  labels = {
    "foo" = "bar"
  }
}
