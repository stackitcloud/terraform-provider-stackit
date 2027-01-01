variable "backend_origin_url" {
  type = string
}

variable "attach_mode" {
  type = string
}

resource "stackit_cdn_distribution" "waf_distribution" {
  project_id = var.project_id

  config = {
    regions = ["EU"]
    backend = {
      type       = "http"
      origin_url = var.backend_origin_url
    }
    waf = {
      mode              = "ENABLED"
      type              = "PREMIUM"
      enabled_rule_ids  = var.attach_mode == "enabled" ? [stackit_cdn_waf_custom_rule.custom_rule.rule_id] : []
      log_only_rule_ids = var.attach_mode == "log_only" ? [stackit_cdn_waf_custom_rule.custom_rule.rule_id] : []
    }
  }
}
