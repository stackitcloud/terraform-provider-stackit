variable "project_id" {}
variable "regions" {}
variable "backend_http_type" {}
variable "backend_origin_url" {}
variable "geofencing_list" {}
variable "blocked_countries" {}
variable "blocked_ips" {}
variable "optimizer" {}
variable "origin_request_headers_name" {}
variable "origin_request_headers_value" {}
variable "certificate" {}
variable "private_key" {}
variable "redirect_target_url" {}
variable "redirect_status_code" {}
variable "redirect_rule_description" {}
variable "redirect_rule_enabled" {}
variable "redirect_rule_match_condition" {}
variable "redirect_matcher_values" {}
variable "redirect_matcher_condition" {}
variable "waf" {}
variable "tls_enable_tls_10" {}
variable "tls_enable_tls_11" {}
variable "strip_response_cookies" {}
variable "forward_host_header" {}
variable "monthly_limit_bytes" {}
variable "default_cache_duration" {}
variable "cache_key_headers" {
  type    = list(string)
  default = null
}
variable "query_string_vary_enabled" {
  type    = bool
  default = null
}
variable "query_string_vary_parameters" {
  type    = list(string)
  default = null
}
variable "log_sink_type" {}
variable "logs_display_name" {}
variable "default_root_object" {
  type    = string
  default = null
}
variable "custom_404_error_response" {
  type    = string
  default = null
}

# dns
variable "dns_zone_name" {}
variable "dns_name" {}
variable "dns_record_name" {}

resource "stackit_logs_instance" "logs" {
  project_id     = var.project_id
  region         = "eu01"
  display_name   = var.logs_display_name
  retention_days = 1
}

resource "stackit_logs_access_token" "logs_token" {
  project_id   = var.project_id
  instance_id  = stackit_logs_instance.logs.instance_id
  display_name = var.logs_display_name

  permissions = [
    "read", "write"
  ]
}

resource "stackit_dns_zone" "dns_zone" {
  project_id    = var.project_id
  name          = var.dns_zone_name
  dns_name      = var.dns_name
  contact_email = "aa@bb.cc"
  type          = "primary"
  default_ttl   = 3600
}

resource "stackit_dns_record_set" "dns_record" {
  project_id = var.project_id
  zone_id    = stackit_dns_zone.dns_zone.zone_id
  name       = var.dns_record_name
  type       = "CNAME"
  records    = ["${stackit_cdn_distribution.distribution.domains[0].name}."]
}

resource "stackit_cdn_distribution" "distribution" {
  project_id = var.project_id
  config = {
    regions = var.regions
    optimizer = {
      enabled = var.optimizer
    }
    redirects = {
      rules = [
        {
          description          = var.redirect_rule_description
          enabled              = var.redirect_rule_enabled
          target_url           = var.redirect_target_url
          status_code          = var.redirect_status_code
          rule_match_condition = var.redirect_rule_match_condition
          matchers = [
            {
              values                = var.redirect_matcher_values
              value_match_condition = var.redirect_matcher_condition
            }
          ]
        }
      ]
    }
    tls = {
      enable_tls_10 = var.tls_enable_tls_10
      enable_tls_11 = var.tls_enable_tls_11
    }
    strip_response_cookies    = var.strip_response_cookies
    forward_host_header       = var.forward_host_header
    monthly_limit_bytes       = var.monthly_limit_bytes
    default_cache_duration    = var.default_cache_duration
    default_root_object       = var.default_root_object
    custom_404_error_response = var.custom_404_error_response
    cache_config = {
      cache_key_headers            = var.cache_key_headers
      query_string_vary_enabled    = var.query_string_vary_enabled
      query_string_vary_parameters = var.query_string_vary_parameters
    }
    waf = var.waf
    backend = {
      type       = var.backend_http_type
      origin_url = var.backend_origin_url
      origin_request_headers = {
        (var.origin_request_headers_name) = var.origin_request_headers_value
      }
      geofencing = {
        (var.backend_origin_url) = var.geofencing_list
      }
    }
    blocked_countries = var.blocked_countries
    blocked_ips       = var.blocked_ips

    log_sink = {
      push_url = "https://${stackit_logs_instance.logs.ingest_otlp_url}"
      type     = "otlp"
      credentials = {
        type  = "bearer"
        token = stackit_logs_access_token.logs_token.access_token
      }
    }
  }
}

data "stackit_cdn_distribution" "distribution" {
  project_id      = var.project_id
  distribution_id = stackit_cdn_distribution.distribution.distribution_id
}

