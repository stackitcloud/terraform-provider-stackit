resource "stackit_cdn_waf_custom_rule" "block_admin" {
  project_id  = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
  name        = "BlockAdminAccess"
  description = "Block requests to admin paths from untrusted clients"

  conditions = [
    {
      variable = {
        simple = "REQUEST_URI"
      }
      operator = "BEGINS_WITH"
      value    = "/admin"
    },
    {
      variable = {
        request_header = {
          predefined = "USER_AGENT"
        }
      }
      operator = "CONTAINS"
      value    = "bot"
    },
    {
      variable = {
        request_header = {
          custom = "X-Internal-Bypass"
        }
      }
      operator = "EQUALS"
      value    = "false"
    },
  ]

  transformations = ["URL_DECODE", "LOWERCASE"]
}
