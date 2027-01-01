variable "project_id" {
  type = string
}

variable "rule_name" {
  type = string
}

variable "rule_description" {
  type    = string
  default = null
}

variable "rule_conditions" {
  type = list(object({
    variable = object({
      simple = optional(string)
      request_header = optional(object({
        predefined = optional(string)
        custom     = optional(string)
      }))
    })
    operator = string
    value    = string
  }))
}

variable "rule_transformations" {
  type    = list(string)
  default = []
}

resource "stackit_cdn_waf_custom_rule" "custom_rule" {
  project_id      = var.project_id
  name            = var.rule_name
  description     = var.rule_description
  conditions      = var.rule_conditions
  transformations = var.rule_transformations
}

data "stackit_cdn_waf_custom_rule" "custom_rule" {
  project_id = var.project_id
  rule_id    = stackit_cdn_waf_custom_rule.custom_rule.rule_id
}
