resource "stackit_cdn_distribution" "example_distribution" {
  project_id = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
  config = {
    backend = {
      type       = "http"
      origin_url = "https://mybackend.onstackit.cloud"
      geofencing = {
        "https://mybackend.onstackit.cloud" = ["DE"]
      }
    }
    regions           = ["EU", "US", "ASIA", "AF", "SA"]
    blocked_countries = ["DE", "AT", "CH"]
    blocked_ips       = ["1.1.1.1"]

    default_cache_duration = "P1DT2H30M"
    monthly_limit_bytes    = 1048576

    optimizer = {
      enabled = true
    }

    cache_config = {
      cache_key_headers            = ["Accept-Language"]
      query_string_vary_enabled    = true
      query_string_vary_parameters = ["page", "sort"]
    }
  }
}

# Logs instance used as the OTLP destination for the CDN distribution below.
# See https://docs.stackit.cloud/stackit/en/logs-service for setup details.
resource "stackit_logs_instance" "logs" {
  project_id     = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
  region         = "eu01"
  display_name   = "cdn-logs-example"
  retention_days = 30
}

# Access token the CDN uses to authenticate when pushing logs to the instance.
resource "stackit_logs_access_token" "logs_token" {
  project_id   = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
  instance_id  = stackit_logs_instance.logs.instance_id
  region       = "eu01"
  display_name = "cdn-logs-token-example"
  permissions  = ["read", "write"]
}

# Custom WAF rule attached to the PREMIUM distribution below.
resource "stackit_cdn_waf_custom_rule" "block_admin" {
  project_id  = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
  name        = "BlockAdminAccess"
  description = "Block requests targeting admin endpoints"

  conditions = [
    {
      variable = {
        simple = "REQUEST_URI"
      }
      operator = "BEGINS_WITH"
      value    = "/admin"
    },
  ]

  transformations = ["URL_DECODE", "LOWERCASE"]
}

resource "stackit_cdn_distribution" "example_bucket_distribution" {
  project_id = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
  config = {
    backend = {
      type       = "bucket"
      bucket_url = "https://my-test.object.storage.eu01.onstackit.cloud"
      region     = "eu01"

      # Credentials are required for bucket backends
      # It is strongly recommended to use variables for secrets
      credentials = {
        access_key_id     = var.bucket_access_key
        secret_access_key = var.bucket_secret_key
      }
    }
    regions           = ["EU", "US"]
    blocked_countries = ["CN", "RU"]
    blocked_ips       = ["1.1.1.1"]

    default_cache_duration = "P1DT2H30M"
    monthly_limit_bytes    = 1048576

    optimizer = {
      enabled = false
    }

    redirects = {
      rules = [
        {
          description          = "test redirect"
          enabled              = true
          rule_match_condition = "ANY"
          status_code          = 302
          target_url           = "https://stackit.de/"
          matchers = [
            {
              values                = ["*/otherPath/"]
              value_match_condition = "ANY"
            }
          ]
        }
      ]
    }

    tls = {
      enable_tls_10 = true
      enable_tls_11 = true
    }
    strip_response_cookies = true
    forward_host_header    = true

    # WAF Configuration
    # 
    # Precedence Hierarchy: Specific Rules > Groups > Collections
    # In this example, the entire "@builtin/crs/request" collection is ENABLED.
    # However, because specific Rule IDs have a higher precedence, the rule 
    # "@builtin/crs/request/942151" is explicitly DISABLED, overriding the collection setting.
    # 
    # To view all available collections, groups, and rules, consult the API documentation:
    # https://docs.api.eu01.stackit.cloud/documentation/cdn/version/v1#tag/WAF/operation/ListWafCollections
    waf = {
      mode                          = "ENABLED"
      type                          = "PREMIUM"
      paranoia_level                = "L1"
      allowed_http_versions         = ["HTTP/1.0", "HTTP/1.1"]
      allowed_http_methods          = ["GET"]
      allowed_request_content_types = ["text/plain"]

      # Collections
      enabled_rule_collection_ids  = ["@builtin/crs/request"]
      disabled_rule_collection_ids = []
      log_only_rule_collection_ids = ["@builtin/crs/response"]

      # Groups
      enabled_rule_group_ids  = []
      disabled_rule_group_ids = []
      log_only_rule_group_ids = []

      # Specific Rules (Highest Precedence)
      # Custom WAF rules require type = "PREMIUM" and are attached via enabled_rule_ids
      # (block) or log_only_rule_ids (log). To detach a custom rule, remove its rule_id
      # from enabled_rule_ids or log_only_rule_ids instead of adding it to disabled_rule_ids.
      enabled_rule_ids = [
        "@builtin/crs/request/913100",
        stackit_cdn_waf_custom_rule.block_admin.rule_id,
      ]
      disabled_rule_ids = ["@builtin/crs/request/942151"]
      log_only_rule_ids = ["@builtin/crs/response/954120"]
    }

    log_sink = {
      # ingest_otlp_url is returned without the protocol prefix, so prepend "https://".
      push_url = "https://${stackit_logs_instance.logs.ingest_otlp_url}"
      type     = "otlp"
      credentials = {
        type             = "bearer"
        token_wo         = stackit_logs_access_token.logs_token.access_token
        token_wo_version = 1
      }
    }
  }
}

