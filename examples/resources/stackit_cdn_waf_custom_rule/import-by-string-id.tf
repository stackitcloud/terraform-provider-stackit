# Only use the import statement, if you want to import an existing CDN WAF custom rule
import {
  to = stackit_cdn_waf_custom_rule.import-example
  id = "${var.project_id},${var.rule_id}"
}
