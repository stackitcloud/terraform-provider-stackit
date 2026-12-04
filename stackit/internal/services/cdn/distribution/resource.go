package cdn

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework-validators/int32validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/stackitcloud/stackit-sdk-go/core/oapierror"
	sdkUtils "github.com/stackitcloud/stackit-sdk-go/core/utils"
	cdnSdk "github.com/stackitcloud/stackit-sdk-go/services/cdn/v1api"
	"github.com/stackitcloud/stackit-sdk-go/services/cdn/v1api/wait"

	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/conversion"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/core"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/features"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/utils"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/validate"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ resource.Resource                = &distributionResource{}
	_ resource.ResourceWithConfigure   = &distributionResource{}
	_ resource.ResourceWithImportState = &distributionResource{}
)

var schemaDescriptions = map[string]string{
	"id":                                           "Terraform's internal resource identifier. It is structured as \"`project_id`,`distribution_id`\".",
	"distribution_id":                              "CDN distribution ID",
	"project_id":                                   "STACKIT project ID associated with the distribution",
	"status":                                       "Status of the distribution",
	"created_at":                                   "Time when the distribution was created",
	"updated_at":                                   "Time when the distribution was last updated",
	"errors":                                       "List of distribution errors",
	"domains":                                      "List of configured domains for the distribution",
	"config":                                       "The distribution configuration",
	"config_backend":                               "The configured backend for the distribution",
	"config_regions":                               "The configured regions where content will be hosted",
	"config_backend_type":                          "The configured backend type. ",
	"config_optimizer":                             "Configuration for the Image Optimizer. This is a paid feature that automatically optimizes images to reduce their file size for faster delivery, leading to improved website performance and a better user experience.",
	"config_backend_origin_url":                    "The configured backend type http for the distribution",
	"config_backend_origin_request_headers":        "The configured type http origin request headers for the backend",
	"config_backend_geofencing":                    "The configured type http to configure countries where content is allowed. A map of URLs to a list of countries",
	"config_blocked_countries":                     "The configured countries where distribution of content is blocked",
	"config_blocked_ips":                           "Restricts access to your content by specifying a list of blocked IPv4 addresses. This feature enhances security and privacy by preventing these addresses from accessing your distribution. Note: once a value is set, removing the attribute from your configuration will retain the last known value in state; to clear it explicitly, set it to an empty list.",
	"config_default_cache_duration":                "Sets the default cache duration for the distribution. The default cache duration is applied when a 'Cache-Control' header is not presented in the origin's response. We use ISO8601 duration format for cache duration (e.g. P1DT2H30M). Note: once a value is set, removing the attribute from your configuration will retain the last known value in state.",
	"config_monthly_limit_bytes":                   "Sets the monthly limit of bandwidth in bytes that the pullzone is allowed to use. Note: once a value is set, removing the attribute from your configuration will retain the last known value in state.",
	"config_redirects":                             "A wrapper for a list of redirect rules that allows for redirect settings on a distribution. Currently, this feature is only available for distributions of backend type HTTP.",
	"config_redirects_rules":                       "A list of redirect rules. The order of rules matters for evaluation",
	"config_redirects_rule_description":            "An optional description for the redirect rule",
	"config_redirects_rule_enabled":                "A toggle to enable or disable the redirect rule. Default to true",
	"config_redirects_rule_target_url":             "The target URL to redirect to. Must be a valid URI",
	"config_redirects_rule_status_code":            "The HTTP status code for the redirect. Must be one of 301, 302, 303, 307, or 308.",
	"config_redirects_rule_matchers":               "A list of matchers that define when this rule should apply. At least one matcher is required",
	"config_redirects_rule_matcher_values":         "A list of glob patterns to match against the request path. At least one value is required. Examples: \"/shop/*\" or \"*/img/*\"",
	"config_redirects_rule_match_condition":        "Defines how multiple matchers within this rule are combined (ALL, ANY, NONE). Defaults to ANY.",
	"domain_name":                                  "The name of the domain",
	"domain_status":                                "The status of the domain",
	"domain_type":                                  "The type of the domain. Each distribution has one domain of type \"managed\", and domains of type \"custom\" may be additionally created by the user",
	"domain_errors":                                "List of domain errors",
	"config_backend_bucket_url":                    "The URL of the bucket (e.g. https://s3.example.com). Required if type is 'bucket'.",
	"config_backend_region":                        "The region where the bucket is hosted. Required if type is 'bucket'.",
	"config_backend_credentials_access_key_id":     "The access key for the bucket. Required if type is 'bucket'.",
	"config_backend_credentials_secret_access_key": "The secret key for the bucket. Required if type is 'bucket'.",
	"config_backend_credentials":                   "The credentials for the bucket. Required if type is 'bucket'.",
	"config_waf":                                   "Configures the Web Application Firewall (WAF) for the distribution. If this block is undefined or removed from your configuration, the WAF mode will default to DISABLED and the type to FREE. All other WAF properties will retain their last known state in the API; if they were never defined, the API will apply its default settings.",
	"waf_mode":                                     "The operating mode of the WAF. 'ENABLED' actively blocks threats, 'LOG_ONLY' logs matches without blocking, and 'DISABLED' completely turns off inspection. Defaults to 'DISABLED'.",
	"waf_type":                                     "The tier of the WAF. Valid values are 'FREE' or 'PREMIUM'. Defaults to 'FREE'.",
	"waf_paranoia_level":                           "Defines how aggressively the WAF should act on requests. Valid values are 'L1' to 'L4'. Case you removed waf will retain the last known state and if omitted, The API applies the following default 'L1'.",
	"waf_allowed_http_versions":                    "Restricts which HTTP protocol versions are accepted. If provided, the set must contain at least one item. If omitted, the API applies the following defaults: `HTTP/1.0`, `HTTP/1.1`, `HTTP/2`, `HTTP/2.0`.",
	"waf_allowed_request_content_types":            "Restricts which Content-Type headers are accepted in request bodies. If provided, the set must contain at least one item. Case you removed waf will retain the last known state and if omitted, the API applies the following defaults: `application/x-www-form-urlencoded`, `multipart/form-data`, `multipart/related`, `text/xml`, `application/xml`, `application/soap+xml`, `application/x-amf`, `application/json`, `application/octet-stream`, `application/csp-report`, `application/xss-auditor-report`, `text/plain`.",
	"waf_allowed_http_methods":                     "Restricts which HTTP methods the distribution accepts. If provided, the set must contain at least one item. Case you removed waf will retain the last known state and if omitted, the API applies the following defaults: `GET`, `HEAD`, `POST`, `PUT`, `DELETE`, `CONNECT`, `OPTIONS`, `TRACE`, `PATCH`.",
	"waf_enabled_rule_ids":                         "Set of WAF rule IDs explicitly enabled. Can be set to an empty set to clear previously set rules. Case you removed waf will retain the last known state. Precedence hierarchy: Specific Rules override Groups. For example, an explicitly enabled Rule ID takes precedence over a disabled Group ID. To view available rules, please consult the API documentation: https://docs.api.eu01.stackit.cloud/documentation/cdn/version/v1#tag/WAF/operation/ListWafCollections",
	"waf_disabled_rule_ids":                        "Set of WAF rule IDs explicitly disabled. Can be set to an empty set to clear previously set rules. Case you removed waf will retain the last known state. Precedence hierarchy: Specific Rules override Groups. For example, an explicitly disabled Rule ID takes precedence over an enabled Group ID. To view available rules, please consult the API documentation: https://docs.api.eu01.stackit.cloud/documentation/cdn/version/v1#tag/WAF/operation/ListWafCollections",
	"waf_log_only_rule_ids":                        "Set of WAF rule IDs explicitly marked as Log Only. Can be set to an empty set to clear previously set rules. Case you removed waf will retain the last known state. Precedence hierarchy: Specific Rules override Groups. To view available rules, please consult the API documentation: https://docs.api.eu01.stackit.cloud/documentation/cdn/version/v1#tag/WAF/operation/ListWafCollections",
	"waf_enabled_rule_group_ids":                   "Set of WAF Rule Group IDs explicitly enabled. Can be set to an empty set to clear previously set rules. Case you removed waf will retain the last known state. Precedence hierarchy: Groups override Collections. To view available rule groups, please consult the API documentation: https://docs.api.eu01.stackit.cloud/documentation/cdn/version/v1#tag/WAF/operation/ListWafCollections",
	"waf_disabled_rule_group_ids":                  "Set of WAF Rule Group IDs explicitly disabled. Can be set to an empty set to clear previously set rules. Case you removed waf will retain the last known state. Precedence hierarchy: Groups override Collections. To view available rule groups, please consult the API documentation: https://docs.api.eu01.stackit.cloud/documentation/cdn/version/v1#tag/WAF/operation/ListWafCollections",
	"waf_log_only_rule_group_ids":                  "Set of WAF Rule Group IDs explicitly marked as Log Only. Can be set to an empty set to clear previously set rules. Case you removed waf will retain the last known state. Precedence hierarchy: Groups override Collections. To view available rule groups, please consult the API documentation: https://docs.api.eu01.stackit.cloud/documentation/cdn/version/v1#tag/WAF/operation/ListWafCollections",
	"waf_enabled_rule_collection_ids":              "Set of WAF Collection IDs explicitly enabled. Can be set to an empty set to clear previously set rules. Case you removed waf will retain the last known state. To view available rule collections, please consult the API documentation: https://docs.api.eu01.stackit.cloud/documentation/cdn/version/v1#tag/WAF/operation/ListWafCollections",
	"waf_disabled_rule_collection_ids":             "Set of WAF Collection IDs explicitly disabled. Can be set to an empty set to clear previously set rules. Case you removed waf will retain the last known state. To view available rule collections, please consult the API documentation: https://docs.api.eu01.stackit.cloud/documentation/cdn/version/v1#tag/WAF/operation/ListWafCollections",
	"waf_log_only_rule_collection_ids":             "Set of WAF Collection IDs explicitly marked as Log Only. Can be set to an empty set to clear previously set rules. Case you removed waf will retain the last known state. To view available rule collections, please consult the API documentation: https://docs.api.eu01.stackit.cloud/documentation/cdn/version/v1#tag/WAF/operation/ListWafCollections",
	"config_tls_config":                            "Configuration for TLS protocol versions. Note: Enabling older TLS versions (1.0, 1.1) is generally discouraged for security reasons.",
	"config_tls_enable_tls_10":                     "If set to true, the distribution will accept connections using TLS 1.0.",
	"config_tls_enable_tls_11":                     "If set to true, the distribution will accept connections using TLS 1.1.",
	"config_strip_response_cookies":                "Enable this to prevent origin-level cookies from being forwarded to the end user.",
	"config_forward_host_header":                   "Enable this allows the 'Host' header to be passed through to the origin.",

	"config_cache_config":                              "Groups the cache options that influence how the CDN builds its cache key. Warning: enabling query-string vary produces one cache entry per unique query-string combination (unbounded when query_string_vary_parameters is empty). Each entry in cache_key_headers multiplies the number of cache variants by the number of distinct values observed for that header. Use these settings sparingly.",
	"config_cache_config_query_string_vary_enabled":    "When true, the CDN varies its cache by the request query string. If query_string_vary_parameters is empty, every unique query-string combination produces its own cache entry; if non-empty, only the listed parameters influence the cache key.",
	"config_cache_config_query_string_vary_parameters": "Allowlist of query-string parameter names that participate in the cache key when query_string_vary_enabled is true. Ignored while query_string_vary_enabled is false, but still stored so it can be re-activated without losing the list.",
	"config_cache_config_cache_key_headers":            "HTTP request header names whose values participate in the cache key. Each entry multiplies the number of cache variants by the number of distinct values observed for that header.",

	"config_log_sink":                                 "Configures a log sink to export the distribution's access logs. Only one of Loki or OTLP can be configured at a time; the sink is selected via the `type` attribute. Note: because the API never returns raw credentials, `username`, `password`, and `token` are preserved from state during Read operations. If the sink type is changed outside of Terraform, previously stored credentials are cleared on refresh and must be re-applied via `terraform apply`.",
	"data_source_config_log_sink":                     "The configured log sink used to export the distribution's access logs.",
	"config_log_sink_type":                            "The log sink protocol",
	"config_log_sink_push_url":                        "The fully qualified URL where the CDN should push access logs (for example, `https://loki.example.com/loki/api/v1/push` for Loki or `https://otlp.example.com/otlp/v1/logs` for OTLP).",
	"config_log_sink_credentials":                     "Authentication credentials the CDN uses when pushing logs. Loki requires `username` and `password`. OTLP requires `type` to be set to `basic` (with `username` and `password`) or `bearer` (with `token`).",
	"config_log_sink_credentials_type":                "The authentication type when using an OTLP log sink. Leave unset for Loki.",
	"config_log_sink_credentials_username":            "The username used to authenticate. Required for Loki and for OTLP when `credentials.type` is `basic`.",
	"config_log_sink_credentials_password":            "The password corresponding to `username`. Required for Loki and for OTLP when `credentials.type` is `basic`. Write-only argument `password_wo` should be preferred.",
	"config_log_sink_credentials_password_wo":         "Write-only password for log sink authentication. Never stored in state and never returned by the API. To rotate the password, update this value AND increment `password_wo_version`. Changing this field alone will NOT trigger an update.",
	"config_log_sink_credentials_password_wo_version": "User-managed rotation counter for `password_wo`. Must be incremented every time `password_wo` is changed. Note: because the API treats credentials atomically (username + password together for Loki/OTLP basic), the password is also automatically re-sent when `username`, `log_sink.type`, or `credentials.type` changes, even without a version bump.",
	"config_log_sink_credentials_token":               "The bearer token used to authenticate. Required for OTLP when `credentials.type` is `bearer`. Write-only argument `token_wo` should be preferred.",
	"config_log_sink_credentials_token_wo":            "Write-only bearer token for OTLP log sink authentication. Never stored in state and never returned by the API. To rotate the token, update this value AND increment `token_wo_version`. Changing this field alone will NOT trigger an update.",
	"config_log_sink_credentials_token_wo_version":    "User-managed rotation counter for `token_wo`. Must be incremented every time `token_wo` is changed. Note: the token is also automatically re-sent when `log_sink.type` or `credentials.type` changes, even without a version bump.",

	"config_default_root_object":       "Configures the default root object served when a request targets the root path '/' of the distribution (e.g. index.html). Must not contain a URL scheme.",
	"config_custom_404_error_response": "Configures a custom origin path to serve when the origin returns a 404 Not Found status (e.g. index.html or 404.html). Must not contain a URL scheme.",
}

type Model struct {
	ID             types.String `tfsdk:"id"`              // Required by Terraform
	DistributionId types.String `tfsdk:"distribution_id"` // DistributionID associated with the cdn distribution
	ProjectId      types.String `tfsdk:"project_id"`      // ProjectId associated with the cdn distribution
	Status         types.String `tfsdk:"status"`          // The status of the cdn distribution
	CreatedAt      types.String `tfsdk:"created_at"`      // When the distribution was created
	UpdatedAt      types.String `tfsdk:"updated_at"`      // When the distribution was last updated
	Errors         types.List   `tfsdk:"errors"`          // Any errors that the distribution has
	Domains        types.List   `tfsdk:"domains"`         // The domains associated with the distribution
	Config         types.Object `tfsdk:"config"`          // the configuration of the distribution
}

type matcher struct {
	Values              []string `tfsdk:"values"`
	ValueMatchCondition *string  `tfsdk:"value_match_condition"`
}

type redirectRule struct {
	Description        *string   `tfsdk:"description"`
	Enabled            *bool     `tfsdk:"enabled"`
	TargetUrl          string    `tfsdk:"target_url"`
	StatusCode         int32     `tfsdk:"status_code"`
	Matchers           []matcher `tfsdk:"matchers"`
	RuleMatchCondition *string   `tfsdk:"rule_match_condition"`
}

type redirectConfig struct {
	Rules []redirectRule `tfsdk:"rules"`
}

type distributionConfig struct {
	Backend                backend         `tfsdk:"backend"`                   // The backend associated with the distribution
	Redirects              *redirectConfig `tfsdk:"redirects"`                 // A wrapper for a list of redirect rules that allows for redirect settings on a distribution
	Regions                *[]string       `tfsdk:"regions"`                   // The regions in which data will be cached
	BlockedCountries       *[]string       `tfsdk:"blocked_countries"`         // The countries for which content will be blocked
	BlockedIps             types.List      `tfsdk:"blocked_ips"`               // Restricts access to your content by specifying a list of blocked IPv4 addresses.
	DefaultCacheDuration   types.String    `tfsdk:"default_cache_duration"`    // Sets the default cache duration for the distribution.
	MonthlyLimitBytes      types.Int64     `tfsdk:"monthly_limit_bytes"`       // Sets the monthly limit of bandwidth in bytes.
	Optimizer              types.Object    `tfsdk:"optimizer"`                 // The optimizer configuration
	Waf                    types.Object    `tfsdk:"waf"`                       // The WAF configuration
	Tls                    types.Object    `tfsdk:"tls"`                       // The TLS configuration
	CacheConfig            types.Object    `tfsdk:"cache_config"`              // The cache configuration
	StripResponseCookies   types.Bool      `tfsdk:"strip_response_cookies"`    // Enable this to prevent origin-level cookies from being forwarded to the end user
	ForwardHostHeader      types.Bool      `tfsdk:"forward_host_header"`       // Enable this allows the 'Host' header to be passed through to the origin.
	LogSink                types.Object    `tfsdk:"log_sink"`                  // The LogSink configuration
	DefaultRootObject      types.String    `tfsdk:"default_root_object"`       // Configures the default root object served when a request targets the root path '/' of the distribution
	Custom404ErrorResponse types.String    `tfsdk:"custom_404_error_response"` // Configures a custom origin path to serve when the origin returns a 404 Not Found status
}

type cacheConfigModel struct {
	CacheKeyHeaders           types.List `tfsdk:"cache_key_headers"`
	QueryStringVaryEnabled    types.Bool `tfsdk:"query_string_vary_enabled"`
	QueryStringVaryParameters types.List `tfsdk:"query_string_vary_parameters"`
}

type optimizerConfig struct {
	Enabled types.Bool `tfsdk:"enabled"`
}

type backend struct {
	Type                 string                `tfsdk:"type"`                   // The type of the backend. Currently, only "http" and "bucket" backend is supported
	OriginURL            *string               `tfsdk:"origin_url"`             // The origin URL of the backend
	OriginRequestHeaders *map[string]string    `tfsdk:"origin_request_headers"` // Request headers that should be added by the CDN distribution to incoming requests
	Geofencing           *map[string][]*string `tfsdk:"geofencing"`             // The geofencing is an object mapping multiple alternative origins to country codes.
	BucketURL            *string               `tfsdk:"bucket_url"`
	Region               *string               `tfsdk:"region"`
	Credentials          *backendCredentials   `tfsdk:"credentials"`
}

type tlsConfig struct {
	EnableTls10 types.Bool `tfsdk:"enable_tls_10"`
	EnableTls11 types.Bool `tfsdk:"enable_tls_11"`
}

type wafConfig struct {
	Mode                       types.String `tfsdk:"mode"`
	Type                       types.String `tfsdk:"type"`
	ParanoiaLevel              types.String `tfsdk:"paranoia_level"`
	AllowedHttpVersions        types.Set    `tfsdk:"allowed_http_versions"`
	AllowedRequestContentTypes types.Set    `tfsdk:"allowed_request_content_types"`
	AllowedHttpMethods         types.Set    `tfsdk:"allowed_http_methods"`
	EnabledRuleIds             types.Set    `tfsdk:"enabled_rule_ids"`
	DisabledRuleIds            types.Set    `tfsdk:"disabled_rule_ids"`
	LogOnlyRuleIds             types.Set    `tfsdk:"log_only_rule_ids"`
	EnabledRuleGroupIds        types.Set    `tfsdk:"enabled_rule_group_ids"`
	DisabledRuleGroupIds       types.Set    `tfsdk:"disabled_rule_group_ids"`
	LogOnlyRuleGroupIds        types.Set    `tfsdk:"log_only_rule_group_ids"`
	EnabledRuleCollectionIds   types.Set    `tfsdk:"enabled_rule_collection_ids"`
	DisabledRuleCollectionIds  types.Set    `tfsdk:"disabled_rule_collection_ids"`
	LogOnlyRuleCollectionIds   types.Set    `tfsdk:"log_only_rule_collection_ids"`
}

type logSinkConfig struct {
	Type        types.String `tfsdk:"type"` // Options: "loki" or "otlp"
	PushUrl     types.String `tfsdk:"push_url"`
	Credentials types.Object `tfsdk:"credentials"`
}

type logSinkCredentialsConfig struct {
	Type              types.String `tfsdk:"type"`     // Options: "basic" or "bearer"
	Username          types.String `tfsdk:"username"` // Used with loki and otlp ("basic")
	Password          types.String `tfsdk:"password"` // Used with loki and otlp ("basic")
	PasswordWo        types.String `tfsdk:"password_wo"`
	PasswordWoVersion types.Int64  `tfsdk:"password_wo_version"`
	Token             types.String `tfsdk:"token"` // Only with otlp ("bearer")
	TokenWo           types.String `tfsdk:"token_wo"`
	TokenWoVersion    types.Int64  `tfsdk:"token_wo_version"`
}

type backendCredentials struct {
	AccessKey *string `tfsdk:"access_key_id"` //nolint:gosec // AccessKey should be exported from this struct
	SecretKey *string `tfsdk:"secret_access_key"`
}

var configTypes = map[string]attr.Type{
	"backend":                types.ObjectType{AttrTypes: backendTypes},
	"regions":                types.ListType{ElemType: types.StringType},
	"blocked_countries":      types.ListType{ElemType: types.StringType},
	"blocked_ips":            types.ListType{ElemType: types.StringType},
	"default_cache_duration": types.StringType,
	"monthly_limit_bytes":    types.Int64Type,
	"optimizer": types.ObjectType{
		AttrTypes: optimizerTypes,
	},
	"redirects": types.ObjectType{
		AttrTypes: redirectsTypes,
	},
	"waf": types.ObjectType{
		AttrTypes: wafTypes,
	},
	"tls": types.ObjectType{
		AttrTypes: tlsTypes,
	},
	"cache_config": types.ObjectType{
		AttrTypes: cacheConfigTypes,
	},
	"log_sink": types.ObjectType{
		AttrTypes: logSinkTypes,
	},
	"strip_response_cookies":    types.BoolType,
	"forward_host_header":       types.BoolType,
	"default_root_object":       types.StringType,
	"custom_404_error_response": types.StringType,
}

var cacheConfigTypes = map[string]attr.Type{
	"cache_key_headers":            types.ListType{ElemType: types.StringType},
	"query_string_vary_enabled":    types.BoolType,
	"query_string_vary_parameters": types.ListType{ElemType: types.StringType},
}

var defaultCacheConfig = types.ObjectValueMust(cacheConfigTypes, map[string]attr.Value{
	"cache_key_headers":            types.ListValueMust(types.StringType, []attr.Value{}),
	"query_string_vary_enabled":    types.BoolValue(false),
	"query_string_vary_parameters": types.ListValueMust(types.StringType, []attr.Value{}),
})

var optimizerTypes = map[string]attr.Type{
	"enabled": types.BoolType,
}

var geofencingTypes = types.MapType{ElemType: types.ListType{
	ElemType: types.StringType,
}}

var matcherTypes = map[string]attr.Type{
	"values":                types.ListType{ElemType: types.StringType},
	"value_match_condition": types.StringType,
}

var redirectRuleTypes = map[string]attr.Type{
	"description":          types.StringType,
	"enabled":              types.BoolType,
	"target_url":           types.StringType,
	"status_code":          types.Int32Type,
	"rule_match_condition": types.StringType,
	"matchers": types.ListType{
		ElemType: types.ObjectType{
			AttrTypes: matcherTypes,
		},
	},
}

var redirectsTypes = map[string]attr.Type{
	"rules": types.ListType{
		ElemType: types.ObjectType{
			AttrTypes: redirectRuleTypes,
		},
	},
}

var tlsTypes = map[string]attr.Type{
	"enable_tls_10": types.BoolType,
	"enable_tls_11": types.BoolType,
}

var wafTypes = map[string]attr.Type{
	"mode":                          types.StringType,
	"type":                          types.StringType,
	"paranoia_level":                types.StringType,
	"allowed_http_versions":         types.SetType{ElemType: types.StringType},
	"allowed_request_content_types": types.SetType{ElemType: types.StringType},
	"allowed_http_methods":          types.SetType{ElemType: types.StringType},
	"enabled_rule_ids":              types.SetType{ElemType: types.StringType},
	"disabled_rule_ids":             types.SetType{ElemType: types.StringType},
	"log_only_rule_ids":             types.SetType{ElemType: types.StringType},
	"enabled_rule_group_ids":        types.SetType{ElemType: types.StringType},
	"disabled_rule_group_ids":       types.SetType{ElemType: types.StringType},
	"log_only_rule_group_ids":       types.SetType{ElemType: types.StringType},
	"enabled_rule_collection_ids":   types.SetType{ElemType: types.StringType},
	"disabled_rule_collection_ids":  types.SetType{ElemType: types.StringType},
	"log_only_rule_collection_ids":  types.SetType{ElemType: types.StringType},
}

var logSinkTypes = map[string]attr.Type{
	"type":        types.StringType,
	"push_url":    types.StringType,
	"credentials": types.ObjectType{AttrTypes: logSinkCredentialsTypes},
}

var logSinkCredentialsTypes = map[string]attr.Type{
	"password":            types.StringType,
	"password_wo":         types.StringType,
	"password_wo_version": types.Int64Type,
	"username":            types.StringType,
	"token":               types.StringType,
	"token_wo":            types.StringType,
	"token_wo_version":    types.Int64Type,
	"type":                types.StringType,
}

var backendTypes = map[string]attr.Type{
	"type":                   types.StringType,
	"origin_url":             types.StringType,
	"origin_request_headers": types.MapType{ElemType: types.StringType},
	"geofencing":             geofencingTypes,
	"bucket_url":             types.StringType,
	"region":                 types.StringType,
	"credentials":            types.ObjectType{AttrTypes: backendCredentialsTypes},
}

var backendCredentialsTypes = map[string]attr.Type{
	"access_key_id":     types.StringType,
	"secret_access_key": types.StringType,
}

var domainTypes = map[string]attr.Type{
	"name":   types.StringType,
	"status": types.StringType,
	"type":   types.StringType,
	"errors": types.ListType{ElemType: types.StringType},
}

type distributionResource struct {
	client       cdnSdk.DefaultAPI
	providerData core.ProviderData
}

func NewDistributionResource() resource.Resource {
	return &distributionResource{}
}

func (r *distributionResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	providerData, clients, ok := core.ParseProviderData(ctx, req.ProviderData, &resp.Diagnostics)
	if !ok {
		return
	}

	r.providerData = providerData
	r.client = clients.CdnV1Client

	features.CheckBetaResourcesEnabled(ctx, &r.providerData, &resp.Diagnostics, "stackit_cdn_distribution", "resource")
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "CDN client configured")
}

func (r *distributionResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_cdn_distribution"
}

func (r *distributionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) { //nolint:tfmodifyplan // false positive - cdn api has a 'regions' array field to define in which regions content to be cached
	backendOptions := []string{"http", "bucket"}
	statusCode := []int32{301, 302, 303, 307, 308}
	resp.Schema = schema.Schema{
		MarkdownDescription: features.AddBetaDescription("CDN distribution data source schema.", core.Resource),
		Description:         "CDN distribution data source schema.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: schemaDescriptions["id"],
				Computed:    true,
			},
			"distribution_id": schema.StringAttribute{
				Description: schemaDescriptions["distribution_id"],
				Computed:    true,
				Validators:  []validator.String{validate.UUID()},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"project_id": schema.StringAttribute{
				Description: schemaDescriptions["project_id"],
				Required:    true,
				Optional:    false,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: schemaDescriptions["status"],
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: schemaDescriptions["created_at"],
			},
			"updated_at": schema.StringAttribute{
				Computed:    true,
				Description: schemaDescriptions["updated_at"],
			},
			"errors": schema.ListAttribute{
				ElementType: types.StringType,
				Computed:    true,
				Description: schemaDescriptions["errors"],
			},
			"domains": schema.ListNestedAttribute{
				Computed:    true,
				Description: schemaDescriptions["domains"],
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Computed:    true,
							Description: schemaDescriptions["domain_name"],
						},
						"status": schema.StringAttribute{
							Computed:    true,
							Description: schemaDescriptions["domain_status"],
						},
						"type": schema.StringAttribute{
							Computed:    true,
							Description: schemaDescriptions["domain_type"],
						},
						"errors": schema.ListAttribute{
							Computed:    true,
							Description: schemaDescriptions["domain_errors"],
							ElementType: types.StringType,
						},
					},
				},
			},
			"config": schema.SingleNestedAttribute{
				Required:    true,
				Description: schemaDescriptions["config"],
				Attributes: map[string]schema.Attribute{
					"optimizer": schema.SingleNestedAttribute{
						Description: schemaDescriptions["config_optimizer"],
						Optional:    true,
						Computed:    true,
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Optional: true,
								Computed: true,
							},
						},
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("enabled")),
						},
					},
					"cache_config": schema.SingleNestedAttribute{
						Description: schemaDescriptions["config_cache_config"],
						Optional:    true,
						Computed:    true,
						Default:     objectdefault.StaticValue(defaultCacheConfig),
						Attributes: map[string]schema.Attribute{
							"cache_key_headers": schema.ListAttribute{
								Description: schemaDescriptions["config_cache_config_cache_key_headers"],
								Optional:    true,
								Computed:    true,
								Default:     listdefault.StaticValue(types.ListValueMust(types.StringType, []attr.Value{})),
								ElementType: types.StringType,
								Validators: []validator.List{
									listvalidator.NoNullValues(),
								},
							},
							"query_string_vary_enabled": schema.BoolAttribute{
								Description: schemaDescriptions["config_cache_config_query_string_vary_enabled"],
								Optional:    true,
								Computed:    true,
								Default:     booldefault.StaticBool(false),
							},
							"query_string_vary_parameters": schema.ListAttribute{
								Description: schemaDescriptions["config_cache_config_query_string_vary_parameters"],
								Optional:    true,
								Computed:    true,
								Default:     listdefault.StaticValue(types.ListValueMust(types.StringType, []attr.Value{})),
								ElementType: types.StringType,
								Validators: []validator.List{
									listvalidator.NoNullValues(),
								},
							},
						},
					},
					"strip_response_cookies": schema.BoolAttribute{
						Optional:    true,
						Computed:    true,
						Description: schemaDescriptions["config_strip_response_cookies"],
					},
					"forward_host_header": schema.BoolAttribute{
						Optional:    true,
						Computed:    true,
						Description: schemaDescriptions["config_forward_host_header"],
					},
					"tls": schema.SingleNestedAttribute{
						Description: schemaDescriptions["config_tls_config"],
						Optional:    true,
						Computed:    true,
						Attributes: map[string]schema.Attribute{
							"enable_tls_11": schema.BoolAttribute{
								Optional:    true,
								Computed:    true,
								Description: schemaDescriptions["config_tls_enable_tls_10"],
							},
							"enable_tls_10": schema.BoolAttribute{
								Optional:    true,
								Computed:    true,
								Description: schemaDescriptions["config_tls_enable_tls_11"],
							},
						},
					},
					"log_sink": schema.SingleNestedAttribute{
						Description: schemaDescriptions["config_log_sink"],
						Optional:    true,
						Attributes: map[string]schema.Attribute{
							"type": schema.StringAttribute{
								Required:    true,
								Description: schemaDescriptions["config_log_sink_type"] + utils.FormatPossibleValues(string(cdnSdk.LOKILOGSINKTYPE_LOKI), string(cdnSdk.OTLPLOGSINKTYPE_OTLP)),
								Validators: []validator.String{
									stringvalidator.OneOf(string(cdnSdk.LOKILOGSINKTYPE_LOKI), string(cdnSdk.OTLPLOGSINKTYPE_OTLP)),
								},
							},
							"push_url": schema.StringAttribute{
								Required:    true,
								Description: schemaDescriptions["config_log_sink_push_url"],
							},
							"credentials": schema.SingleNestedAttribute{
								Required:            true,
								Description:         schemaDescriptions["config_log_sink_credentials"],
								MarkdownDescription: schemaDescriptions["config_log_sink_credentials"] + "\n\n~> Write-Only arguments `password_wo` and `token_wo` are available to use in place of `password` and `token`. Write-Only arguments are supported in HashiCorp Terraform 1.11.0 and later. [Learn more](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments).",
								Attributes: map[string]schema.Attribute{
									"type": schema.StringAttribute{
										Optional:    true,
										Description: schemaDescriptions["config_log_sink_credentials_type"] + utils.FormatPossibleValues(string(cdnSdk.OTLPLOGSINKBASICCREDENTIALSTYPE_BASIC), string(cdnSdk.OTLPLOGSINKBEARERCREDENTIALSTYPE_BEARER)),
										Validators: []validator.String{
											stringvalidator.OneOf(string(cdnSdk.OTLPLOGSINKBASICCREDENTIALSTYPE_BASIC), string(cdnSdk.OTLPLOGSINKBEARERCREDENTIALSTYPE_BEARER)),
										},
									},
									"username": schema.StringAttribute{
										Optional:    true,
										Sensitive:   true,
										Description: schemaDescriptions["config_log_sink_credentials_username"],
									},
									"password": schema.StringAttribute{
										Optional:    true,
										Sensitive:   true,
										Description: schemaDescriptions["config_log_sink_credentials_password"],
										Validators: []validator.String{
											stringvalidator.ConflictsWith(
												path.MatchRelative().AtParent().AtName("password_wo"),
												path.MatchRelative().AtParent().AtName("password_wo_version"),
											),
											stringvalidator.PreferWriteOnlyAttribute(path.MatchRoot("config").AtName("log_sink").AtName("credentials").AtName("password_wo")),
										},
									},
									"password_wo": schema.StringAttribute{
										Optional:    true,
										WriteOnly:   true,
										Sensitive:   true,
										Description: schemaDescriptions["config_log_sink_credentials_password_wo"],
										Validators: []validator.String{
											stringvalidator.ConflictsWith(path.MatchRelative().AtParent().AtName("password")),
											stringvalidator.AlsoRequires(path.MatchRelative().AtParent().AtName("password_wo_version")),
										},
									},
									"password_wo_version": schema.Int64Attribute{
										Optional:    true,
										Description: schemaDescriptions["config_log_sink_credentials_password_wo_version"],
										Validators: []validator.Int64{
											int64validator.AlsoRequires(path.MatchRelative().AtParent().AtName("password_wo")),
											int64validator.ConflictsWith(path.MatchRelative().AtParent().AtName("password")),
										},
									},
									"token": schema.StringAttribute{
										Optional:    true,
										Sensitive:   true,
										Description: schemaDescriptions["config_log_sink_credentials_token"],
										Validators: []validator.String{
											stringvalidator.ConflictsWith(
												path.MatchRelative().AtParent().AtName("token_wo"),
												path.MatchRelative().AtParent().AtName("token_wo_version"),
											),
											stringvalidator.PreferWriteOnlyAttribute(path.MatchRoot("config").AtName("log_sink").AtName("credentials").AtName("token_wo")),
										},
									},
									"token_wo": schema.StringAttribute{
										Optional:    true,
										WriteOnly:   true,
										Sensitive:   true,
										Description: schemaDescriptions["config_log_sink_credentials_token_wo"],
										Validators: []validator.String{
											stringvalidator.ConflictsWith(path.MatchRelative().AtParent().AtName("token")),
											stringvalidator.AlsoRequires(path.MatchRelative().AtParent().AtName("token_wo_version")),
										},
									},
									"token_wo_version": schema.Int64Attribute{
										Optional:    true,
										Description: schemaDescriptions["config_log_sink_credentials_token_wo_version"],
										Validators: []validator.Int64{
											int64validator.AlsoRequires(path.MatchRelative().AtParent().AtName("token_wo")),
											int64validator.ConflictsWith(path.MatchRelative().AtParent().AtName("token")),
										},
									},
								},
							},
						},
					},
					"redirects": schema.SingleNestedAttribute{
						Optional:    true,
						Description: schemaDescriptions["config_redirects"],
						Attributes: map[string]schema.Attribute{
							"rules": schema.ListNestedAttribute{
								Description: schemaDescriptions["config_redirects_rules"],
								Required:    true,
								Validators: []validator.List{
									listvalidator.SizeAtLeast(1),
								},
								NestedObject: schema.NestedAttributeObject{
									Attributes: map[string]schema.Attribute{
										"description": schema.StringAttribute{
											Description: schemaDescriptions["config_redirects_rule_description"],
											Optional:    true,
											Computed:    true,
											Default:     stringdefault.StaticString(""),
										},
										"enabled": schema.BoolAttribute{
											Optional:    true,
											Computed:    true,
											Description: schemaDescriptions["config_redirects_rule_enabled"],
											Default:     booldefault.StaticBool(true),
										},
										"target_url": schema.StringAttribute{
											Required:    true,
											Description: schemaDescriptions["config_redirects_rule_target_url"],
										},
										"status_code": schema.Int32Attribute{
											Required:    true,
											Description: schemaDescriptions["config_redirects_rule_status_code"],
											Validators:  []validator.Int32{int32validator.OneOf(statusCode...)},
										},
										"rule_match_condition": schema.StringAttribute{
											Optional:    true,
											Computed:    true,
											Description: schemaDescriptions["config_redirects_rule_match_condition"],
											Default:     stringdefault.StaticString("ANY"),
											Validators:  []validator.String{stringvalidator.OneOf(sdkUtils.EnumSliceToStringSlice(cdnSdk.AllowedMatchConditionEnumValues)...)},
										},
										"matchers": schema.ListNestedAttribute{
											Description: schemaDescriptions["config_redirects_rule_matchers"],
											Required:    true,
											Validators: []validator.List{
												listvalidator.SizeAtLeast(1),
											},
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"values": schema.ListAttribute{
														Description: schemaDescriptions["config_redirects_rule_matcher_values"],
														Required:    true,
														ElementType: types.StringType,
														Validators: []validator.List{
															listvalidator.SizeAtLeast(1),
															listvalidator.NoNullValues(),
														},
													},
													"value_match_condition": schema.StringAttribute{
														Optional:    true,
														Description: schemaDescriptions["config_redirects_rule_match_condition"],
														Default:     stringdefault.StaticString("ANY"),
														Computed:    true,
														Validators:  []validator.String{stringvalidator.OneOf(sdkUtils.EnumSliceToStringSlice(cdnSdk.AllowedMatchConditionEnumValues)...)},
													},
												},
											},
										},
									},
								},
							},
						},
					},
					"waf": schema.SingleNestedAttribute{
						Description: schemaDescriptions["config_waf"],
						Optional:    true,
						Computed:    true,
						Attributes: map[string]schema.Attribute{
							"mode": schema.StringAttribute{
								Optional:    true,
								Computed:    true,
								Description: schemaDescriptions["waf_mode"],
								Validators:  []validator.String{stringvalidator.OneOf(sdkUtils.EnumSliceToStringSlice(cdnSdk.AllowedWafModeEnumValues)...)},
								Default:     stringdefault.StaticString(string(cdnSdk.WAFMODE_DISABLED)),
							},
							"type": schema.StringAttribute{
								Optional:    true,
								Computed:    true,
								Description: schemaDescriptions["waf_type"],
								Validators:  []validator.String{stringvalidator.OneOf(sdkUtils.EnumSliceToStringSlice(cdnSdk.AllowedWafTypeEnumValues)...)},
								Default:     stringdefault.StaticString(string(cdnSdk.WAFTYPE_FREE)),
							},
							"paranoia_level": schema.StringAttribute{
								Optional:    true,
								Computed:    true,
								Description: schemaDescriptions["waf_paranoia_level"],
								Validators:  []validator.String{stringvalidator.OneOf(sdkUtils.EnumSliceToStringSlice(cdnSdk.AllowedWafParanoiaLevelEnumValues)...)},
							},
							"allowed_http_versions": schema.SetAttribute{
								Optional:    true,
								Computed:    true,
								ElementType: types.StringType,
								Description: schemaDescriptions["waf_allowed_http_versions"],
								Validators: []validator.Set{
									setvalidator.SizeAtLeast(1),
								},
							},
							"allowed_request_content_types": schema.SetAttribute{
								Optional:    true,
								Computed:    true,
								ElementType: types.StringType,
								Description: schemaDescriptions["waf_allowed_request_content_types"],
								Validators: []validator.Set{
									setvalidator.SizeAtLeast(1),
								},
							},
							"allowed_http_methods": schema.SetAttribute{
								Optional:    true,
								ElementType: types.StringType,
								Computed:    true,
								Description: schemaDescriptions["waf_allowed_http_methods"],
								Validators: []validator.Set{
									setvalidator.SizeAtLeast(1),
								},
							},
							"enabled_rule_ids": schema.SetAttribute{
								Optional:    true,
								Computed:    true,
								ElementType: types.StringType,
								Description: schemaDescriptions["waf_enabled_rule_ids"],
							},
							"disabled_rule_ids": schema.SetAttribute{
								Optional:    true,
								Computed:    true,
								ElementType: types.StringType,
								Description: schemaDescriptions["waf_disabled_rule_ids"],
							},
							"log_only_rule_ids": schema.SetAttribute{
								Optional:    true,
								Computed:    true,
								ElementType: types.StringType,
								Description: schemaDescriptions["waf_log_only_rule_ids"],
							},
							"enabled_rule_group_ids": schema.SetAttribute{
								Optional:    true,
								ElementType: types.StringType,
								Computed:    true,
								Description: schemaDescriptions["waf_enabled_rule_group_ids"],
							},
							"disabled_rule_group_ids": schema.SetAttribute{
								Optional:    true,
								Computed:    true,
								ElementType: types.StringType,
								Description: schemaDescriptions["waf_disabled_rule_group_ids"],
							},
							"log_only_rule_group_ids": schema.SetAttribute{
								Optional:    true,
								Computed:    true,
								ElementType: types.StringType,
								Description: schemaDescriptions["waf_log_only_rule_group_ids"],
							},
							"enabled_rule_collection_ids": schema.SetAttribute{
								Optional:    true,
								Computed:    true,
								ElementType: types.StringType,
								Description: schemaDescriptions["waf_enabled_rule_collection_ids"],
							},
							"disabled_rule_collection_ids": schema.SetAttribute{
								Optional:    true,
								Computed:    true,
								ElementType: types.StringType,
								Description: schemaDescriptions["waf_disabled_rule_collection_ids"],
							},
							"log_only_rule_collection_ids": schema.SetAttribute{
								Optional:    true,
								Computed:    true,
								ElementType: types.StringType,
								Description: schemaDescriptions["waf_log_only_rule_collection_ids"],
							},
						},
					},
					"backend": schema.SingleNestedAttribute{
						Required:    true,
						Description: schemaDescriptions["config_backend"],
						Attributes: map[string]schema.Attribute{
							"type": schema.StringAttribute{
								Required:    true,
								Description: schemaDescriptions["config_backend_type"] + utils.FormatPossibleValues(backendOptions...),
								Validators:  []validator.String{stringvalidator.OneOf(backendOptions...)},
							},
							"origin_url": schema.StringAttribute{
								Optional:    true,
								Description: schemaDescriptions["config_backend_origin_url"],
								Validators: []validator.String{
									stringvalidator.ConflictsWith(
										// If the origin_url field is populated, no bucket fields can be used
										path.MatchRelative().AtParent().AtName("bucket_url"),
										path.MatchRelative().AtParent().AtName("region"),
										path.MatchRelative().AtParent().AtName("credentials"),
									),
								},
							},
							"origin_request_headers": schema.MapAttribute{
								Optional:    true,
								Description: schemaDescriptions["config_backend_origin_request_headers"],
								ElementType: types.StringType,
								Validators: []validator.Map{
									mapvalidator.AlsoRequires(path.MatchRelative().AtParent().AtName("origin_url")),
								},
							},
							"geofencing": schema.MapAttribute{
								Description: schemaDescriptions["config_backend_geofencing"],
								Optional:    true,
								ElementType: types.ListType{
									ElemType: types.StringType,
								},
								Validators: []validator.Map{
									mapvalidator.SizeAtLeast(1),
									mapvalidator.AlsoRequires(path.MatchRelative().AtParent().AtName("origin_url")),
								},
							},
							"bucket_url": schema.StringAttribute{
								Optional:    true,
								Description: schemaDescriptions["config_backend_bucket_url"],
								Validators: []validator.String{
									stringvalidator.AlsoRequires(path.MatchRelative().AtParent().AtName("region"), path.MatchRelative().AtParent().AtName("credentials")),
									stringvalidator.ConflictsWith(
										// If the origin_url is populated, bucket_url can not be used
										path.MatchRelative().AtParent().AtName("origin_url"),
									),
								},
							},
							"region": schema.StringAttribute{
								Optional:    true,
								Description: schemaDescriptions["config_backend_region"],
								Validators:  []validator.String{stringvalidator.AlsoRequires(path.MatchRelative().AtParent().AtName("bucket_url"))},
							},
							"credentials": schema.SingleNestedAttribute{
								Optional:    true,
								Description: schemaDescriptions["config_backend_credentials"],
								Attributes: map[string]schema.Attribute{
									"access_key_id": schema.StringAttribute{
										Required:    true,
										Sensitive:   true,
										Description: schemaDescriptions["config_backend_credentials_access_key_id"],
									},

									"secret_access_key": schema.StringAttribute{
										Required:    true,
										Sensitive:   true,
										Description: schemaDescriptions["config_backend_credentials_access_key_id"],
									},
								},
								Validators: []validator.Object{objectvalidator.AlsoRequires(path.MatchRelative().AtParent().AtName("bucket_url"))},
							},
						},
					},
					"regions": schema.ListAttribute{
						Required:    true,
						Description: schemaDescriptions["config_regions"],
						ElementType: types.StringType,
					},
					"blocked_countries": schema.ListAttribute{
						Optional:    true,
						Computed:    true, // Required when using Default
						Description: schemaDescriptions["config_blocked_countries"],
						ElementType: types.StringType,
						// The API returns an empty list for blocked_countries even if the field is omitted
						// (null) in the request. This causes an "inconsistent result" error in Terraform
						// because the config is null but the state is [].
						//
						// By setting a Default value of an empty list, we tell Terraform to treat a missing
						// blocked_countries block in the HCL as if the user explicitly defined
						// blocked_countries = []. This ensures the config (empty list) matches the
						// API response (empty list).
						Default: listdefault.StaticValue(types.ListValueMust(types.StringType, []attr.Value{})),
					},
					"blocked_ips": schema.ListAttribute{
						Optional:    true,
						Computed:    true,
						Description: schemaDescriptions["config_blocked_ips"],
						ElementType: types.StringType,
					},
					"default_cache_duration": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: schemaDescriptions["config_default_cache_duration"],
					},
					"monthly_limit_bytes": schema.Int64Attribute{
						Optional:    true,
						Computed:    true,
						Description: schemaDescriptions["config_monthly_limit_bytes"],
					},
					"default_root_object": schema.StringAttribute{
						Optional:    true,
						Description: schemaDescriptions["config_default_root_object"],
						Validators: []validator.String{
							originPathValidator{},
						},
					},
					"custom_404_error_response": schema.StringAttribute{
						Optional:    true,
						Description: schemaDescriptions["config_custom_404_error_response"],
						Validators: []validator.String{
							originPathValidator{},
						},
					},
				},
			},
		},
	}
}

func (r *distributionResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	// Redirects are only supported for backend type http
	var (
		backendType types.String
		redirects   types.Object
	)

	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("config").AtName("backend").AtName("type"), &backendType)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("config").AtName("redirects"), &redirects)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !utils.IsUndefined(backendType) && backendType.ValueString() != "http" && !redirects.IsNull() {
		resp.Diagnostics.AddAttributeError(
			path.Root("config").AtName("redirects"),
			"Invalid redirects config",
			fmt.Sprintf("Redirects can only be configured for backend type \"http\", got %q.", backendType.ValueString()),
		)
	}

	var model Model
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !utils.IsUndefined(model.Config) {
		var config distributionConfig
		if !model.Config.IsNull() {
			diags := model.Config.As(ctx, &config, basetypes.ObjectAsOptions{})
			if diags.HasError() {
				return
			}

			if geofencing := config.Backend.Geofencing; geofencing != nil {
				for url, region := range *geofencing {
					if region == nil {
						core.LogAndAddError(ctx, &resp.Diagnostics, "Invalid geofencing config", fmt.Sprintf("The list of countries for URL %q must not be null.", url))
						continue
					}

					if len(region) == 0 {
						core.LogAndAddError(ctx, &resp.Diagnostics, "Invalid geofencing config", fmt.Sprintf("The list of countries for URL %q must not be empty.", url))
						continue
					}

					for i, countryPtr := range region {
						if countryPtr == nil {
							core.LogAndAddError(ctx, &resp.Diagnostics, "Invalid geofencing config", fmt.Sprintf("Found a null value in the country list for URL %q at index %d.", url, i))
							break
						}
					}
				}
			}

			validateLogSinkConfig(ctx, &config, &resp.Diagnostics)
		}
	}
}

// validateLogSinkConfig enforces cross-attribute rules on the log_sink block
// that Terraform's declarative validators cannot express because the required
// credential fields depend on both `log_sink.type` and
// `log_sink.credentials.type`.
//
// Loki: requires credentials.username + credentials.password; credentials.type
// and credentials.token must not be set.
//
// OTLP: requires credentials.type. When credentials.type is "basic", username and
// password are required and token must not be set. When credentials.type is "bearer",
// token is required and username/password must not be set.
func validateLogSinkConfig(ctx context.Context, config *distributionConfig, diags *diag.Diagnostics) {
	if utils.IsUndefined(config.LogSink) {
		return
	}

	var logSink logSinkConfig

	d := config.LogSink.As(ctx, &logSink, basetypes.ObjectAsOptions{})
	if d.HasError() {
		diags.Append(d...)
		return
	}

	if utils.IsUndefined(logSink.Credentials) {
		return
	}

	var creds logSinkCredentialsConfig

	d = logSink.Credentials.As(ctx, &creds, basetypes.ObjectAsOptions{})
	if d.HasError() {
		diags.Append(d...)
		return
	}

	// Skip validation while values are still unknown (e.g. plan phase with
	// interpolated references). The validation will re-run with concrete
	// values before apply.
	if logSink.Type.IsUnknown() ||
		creds.Type.IsUnknown() ||
		creds.Token.IsUnknown() ||
		creds.TokenWo.IsUnknown() ||
		creds.TokenWoVersion.IsUnknown() ||
		creds.Username.IsUnknown() ||
		creds.Password.IsUnknown() ||
		creds.PasswordWo.IsUnknown() ||
		creds.PasswordWoVersion.IsUnknown() {
		return
	}

	sinkType := logSink.Type.ValueString()
	credsType := creds.Type.ValueString()

	usernameSet := !utils.IsUndefined(creds.Username)
	passwordSet := !utils.IsUndefined(creds.Password) || !utils.IsUndefined(creds.PasswordWo)
	tokenSet := !utils.IsUndefined(creds.Token) || !utils.IsUndefined(creds.TokenWo)
	credsTypeSet := !utils.IsUndefined(creds.Type)

	switch sinkType {
	case string(cdnSdk.LOKILOGSINKTYPE_LOKI):
		if credsTypeSet {
			core.LogAndAddError(ctx, diags, "Invalid log_sink config",
				"When log_sink.type is \"loki\" "+
					"log_sink.credentials.type must not be set. Loki only supports basic auth (username/password).")
		}

		if tokenSet {
			core.LogAndAddError(ctx, diags, "Invalid log_sink config",
				"When log_sink.type is \"loki\" "+
					"log_sink.credentials.token/token_wo must not be set. Use username and password instead.")
		}

		if !usernameSet {
			core.LogAndAddError(ctx, diags, "Invalid log_sink config",
				"When log_sink.type is \"loki\" "+
					"log_sink.credentials.username is required.")
		}

		if !passwordSet {
			core.LogAndAddError(ctx, diags, "Invalid log_sink config",
				"When log_sink.type is \"loki\" "+
					"one of log_sink.credentials.password or password_wo is required.")
		}
	case string(cdnSdk.OTLPLOGSINKTYPE_OTLP):
		if !credsTypeSet {
			core.LogAndAddError(ctx, diags, "Invalid log_sink config",
				fmt.Sprintf("When log_sink.type is \"otlp\", log_sink.credentials.type is required (%q or %q).",
					cdnSdk.OTLPLOGSINKBASICCREDENTIALSTYPE_BASIC,
					cdnSdk.OTLPLOGSINKBEARERCREDENTIALSTYPE_BEARER))

			return
		}

		switch credsType {
		case string(cdnSdk.OTLPLOGSINKBASICCREDENTIALSTYPE_BASIC):
			if tokenSet {
				core.LogAndAddError(ctx, diags, "Invalid log_sink config",
					"When log_sink.credentials.type is \"basic\", log_sink.credentials.token/token_wo must not be set.")
			}

			if !usernameSet {
				core.LogAndAddError(ctx, diags, "Invalid log_sink config",
					"When log_sink.credentials.type is \"basic\", log_sink.credentials.username is required.")
			}

			if !passwordSet {
				core.LogAndAddError(ctx, diags, "Invalid log_sink config",
					"When log_sink.credentials.type is \"basic\", one of log_sink.credentials.password or password_wo is required.")
			}
		case string(cdnSdk.OTLPLOGSINKBEARERCREDENTIALSTYPE_BEARER):
			if usernameSet || passwordSet {
				core.LogAndAddError(ctx, diags, "Invalid log_sink config",
					"When log_sink.credentials.type is \"bearer\", "+
						"log_sink.credentials.username, password, and password_wo must not be set.")
			}

			if !tokenSet {
				core.LogAndAddError(ctx, diags, "Invalid log_sink config",
					"When log_sink.credentials.type is \"bearer\", one of log_sink.credentials.token or token_wo is required.")
			}
		}
	}
}

func (r *distributionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) { // nolint:gocritic // function signature required by Terraform
	var model Model

	diags := req.Plan.Get(ctx, &model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Read config model to access write-only fields (e.g. password_wo, token_wo)
	// which are stripped from the plan model by Terraform for security.
	var configModel Model

	diags = req.Config.Get(ctx, &configModel)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx = core.InitProviderContext(ctx)

	projectId := model.ProjectId.ValueString()
	ctx = tflog.SetField(ctx, "project_id", projectId)

	payload, err := toCreatePayload(ctx, &model, &configModel)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error creating CDN distribution", fmt.Sprintf("Creating API payload: %v", err))
		return
	}

	createResp, err := r.client.CreateDistribution(ctx, projectId).CreateDistributionPayload(*payload).Execute()
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error creating CDN distribution", fmt.Sprintf("Calling API: %v", err))
		return
	}

	ctx = core.LogResponse(ctx)

	if createResp.Distribution.Id == "" {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error creating CDN distribution", "Got empty cdn distribution id")
		return
	}

	// Write id attributes to state before polling via the wait handler - just in case anything goes wrong during the wait handler
	ctx = utils.SetAndLogStateFields(ctx, &resp.Diagnostics, &resp.State, map[string]any{
		"project_id":      projectId,
		"distribution_id": createResp.Distribution.Id,
	})
	if resp.Diagnostics.HasError() {
		return
	}

	waitResp, err := wait.CreateDistributionPoolWaitHandler(ctx, r.client, projectId, createResp.Distribution.Id).SetTimeout(5 * time.Minute).WaitWithContext(ctx)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error creating CDN distribution", fmt.Sprintf("Waiting for create: %v", err))
		return
	}

	err = mapFields(ctx, &waitResp.Distribution, &model)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error creating CDN distribution", fmt.Sprintf("Processing API payload: %v", err))
		return
	}

	diags = resp.State.Set(ctx, model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "CDN distribution created")
}

func (r *distributionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) { // nolint:gocritic // function signature required by Terraform
	var model Model

	diags := req.State.Get(ctx, &model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx = core.InitProviderContext(ctx)

	projectId := model.ProjectId.ValueString()

	distributionId := model.DistributionId.ValueString()
	if distributionId == "" {
		// Resource not yet created; ID is unknown.
		resp.State.RemoveResource(ctx)
		return
	}

	ctx = tflog.SetField(ctx, "project_id", projectId)
	ctx = tflog.SetField(ctx, "distribution_id", distributionId)

	cdnResp, err := r.client.GetDistribution(ctx, projectId, distributionId).Execute()
	if err != nil {
		var oapiErr *oapierror.GenericOpenAPIError
		// n.b. err is caught here if of type *oapierror.GenericOpenAPIError, which the stackit SDK client returns
		if errors.As(err, &oapiErr) {
			if oapiErr.StatusCode == http.StatusNotFound {
				resp.State.RemoveResource(ctx)
				return
			}
		}

		core.LogAndAddError(ctx, &resp.Diagnostics, "Error reading CDN distribution", fmt.Sprintf("Calling API: %v", err))

		return
	}

	ctx = core.LogResponse(ctx)

	err = mapFields(ctx, &cdnResp.Distribution, &model)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error reading CDN ditribution", fmt.Sprintf("Processing API payload: %v", err))
		return
	}
	// Set refreshed state
	diags = resp.State.Set(ctx, model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "CDN distribution read")
}

func (r *distributionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) { // nolint:gocritic // function signature required by Terraform
	var model Model

	diags := req.Plan.Get(ctx, &model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var stateModel Model

	diags = req.State.Get(ctx, &stateModel)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var rawConfigModel Model

	diags = req.Config.Get(ctx, &rawConfigModel)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx = core.InitProviderContext(ctx)

	projectId := model.ProjectId.ValueString()
	distributionId := model.DistributionId.ValueString()
	ctx = tflog.SetField(ctx, "project_id", projectId)
	ctx = tflog.SetField(ctx, "distribution_id", distributionId)

	patchPayload, err := toPatchPayload(ctx, &model, &stateModel, &rawConfigModel)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Update CDN distribution", fmt.Sprintf("Error creating patch payload: %v", err))
		return
	}

	_, err = r.client.PatchDistribution(ctx, projectId, distributionId).PatchDistributionPayload(*patchPayload).Execute()
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Update CDN distribution", fmt.Sprintf("Patch distribution: %v", err))
		return
	}

	ctx = core.LogResponse(ctx)

	waitResp, err := wait.UpdateDistributionWaitHandler(ctx, r.client, projectId, distributionId).WaitWithContext(ctx)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Update CDN distribution", fmt.Sprintf("Waiting for update: %v", err))
		return
	}

	err = mapFields(ctx, &waitResp.Distribution, &model)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Update CDN distribution", fmt.Sprintf("Processing API payload: %v", err))
		return
	}

	diags = resp.State.Set(ctx, model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "CDN distribution updated")
}

func (r *distributionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) { // nolint:gocritic // function signature required by Terraform
	var model Model

	diags := req.State.Get(ctx, &model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx = core.InitProviderContext(ctx)

	projectId := model.ProjectId.ValueString()
	distributionId := model.DistributionId.ValueString()
	ctx = tflog.SetField(ctx, "project_id", projectId)
	ctx = tflog.SetField(ctx, "distribution_id", distributionId)

	_, err := r.client.DeleteDistribution(ctx, projectId, distributionId).Execute()
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Delete CDN distribution", fmt.Sprintf("Delete distribution: %v", err))
	}

	ctx = core.LogResponse(ctx)

	_, err = wait.DeleteDistributionWaitHandler(ctx, r.client, projectId, distributionId).WaitWithContext(ctx)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Delete CDN distribution", fmt.Sprintf("Waiting for deletion: %v", err))
		return
	}

	tflog.Info(ctx, "CDN distribution deleted")
}

func (r *distributionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	idParts := strings.Split(req.ID, core.Separator)

	if len(idParts) != 2 || idParts[0] == "" || idParts[1] == "" {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error importing CDN distribution", fmt.Sprintf("Expected import identifier on the format: [project_id]%q[distribution_id], got %q", core.Separator, req.ID))
	}

	ctx = utils.SetAndLogStateFields(ctx, &resp.Diagnostics, &resp.State, map[string]any{
		"project_id":      idParts[0],
		"distribution_id": idParts[1],
	})
	tflog.Info(ctx, "CDN distribution state imported")
}

func mapFields(ctx context.Context, distribution *cdnSdk.Distribution, model *Model) error {
	if distribution == nil {
		return fmt.Errorf("response input is nil")
	}

	if model == nil {
		return fmt.Errorf("model input is nil")
	}

	if distribution.ProjectId == "" {
		return fmt.Errorf("'Project ID' not present")
	}

	if distribution.Id == "" {
		return fmt.Errorf("CDN distribution ID not present")
	}

	if distribution.Status == "" {
		return fmt.Errorf("'Status' missing in response")
	}

	model.ID = utils.BuildInternalTerraformId(distribution.ProjectId, distribution.Id)
	model.DistributionId = types.StringValue(distribution.Id)
	model.ProjectId = types.StringValue(distribution.ProjectId)
	model.Status = types.StringValue(string(distribution.GetStatus()))
	model.CreatedAt = types.StringValue(distribution.CreatedAt.String())
	model.UpdatedAt = types.StringValue(distribution.UpdatedAt.String())

	// distributionErrors
	distributionErrors := []attr.Value{}
	if distribution.Errors != nil {
		for _, e := range distribution.Errors {
			distributionErrors = append(distributionErrors, types.StringValue(e.En))
		}
	}

	modelErrors, diags := types.ListValue(types.StringType, distributionErrors)
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	model.Errors = modelErrors

	// regions
	regions := []attr.Value{}
	for _, r := range distribution.Config.Regions {
		regions = append(regions, types.StringValue(string(r)))
	}

	modelRegions, diags := types.ListValue(types.StringType, regions)
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	// Check if we have existing configuration to preserve secrets
	var oldConfig distributionConfig
	if !utils.IsUndefined(model.Config) {
		diags := model.Config.As(ctx, &oldConfig, basetypes.ObjectAsOptions{
			UnhandledNullAsEmpty:    false,
			UnhandledUnknownAsEmpty: false,
		})
		if diags.HasError() {
			return core.DiagsToError(diags)
		}
	}

	// redirects
	redirectsVal := types.ObjectNull(redirectsTypes)
	if distribution.Config.Redirects != nil && distribution.Config.Redirects.Rules != nil {
		var tfRules []attr.Value
		for _, r := range distribution.Config.Redirects.Rules {
			var tfMatchers []attr.Value
			if r.Matchers != nil {
				for _, m := range r.Matchers {
					tfValuesList, diags := types.ListValueFrom(ctx, types.StringType, m.Values)
					if diags.HasError() {
						return core.DiagsToError(diags)
					}

					tfValMatchCond := types.StringValue("ANY")
					if m.ValueMatchCondition != nil {
						tfValMatchCond = types.StringValue(string(*m.ValueMatchCondition))
					}

					tfMatcherObj, diags := types.ObjectValue(matcherTypes, map[string]attr.Value{
						"values":                tfValuesList,
						"value_match_condition": tfValMatchCond,
					})
					if diags.HasError() {
						return core.DiagsToError(diags)
					}

					tfMatchers = append(tfMatchers, tfMatcherObj)
				}
			}

			tfMatchersList, diags := types.ListValue(types.ObjectType{AttrTypes: matcherTypes}, tfMatchers)
			if diags.HasError() {
				return core.DiagsToError(diags)
			}

			tfDesc := types.StringValue("")
			if r.Description != nil {
				tfDesc = types.StringValue(*r.Description)
			}

			tfEnabled := types.BoolValue(true)
			if r.Enabled != nil {
				tfEnabled = types.BoolValue(*r.Enabled)
			}

			tfTargetUrl := types.StringNull()
			if r.TargetUrl != "" {
				tfTargetUrl = types.StringValue(r.TargetUrl)
			}

			tfStatusCode := types.Int32Null()
			if r.StatusCode > 0 {
				tfStatusCode = types.Int32Value(int32(r.StatusCode))
			}

			tfRuleMatchCond := types.StringValue("ANY")
			if r.RuleMatchCondition != nil {
				tfRuleMatchCond = types.StringValue(string(*r.RuleMatchCondition))
			}

			tfRuleObj, diags := types.ObjectValue(redirectRuleTypes, map[string]attr.Value{
				"description":          tfDesc,
				"enabled":              tfEnabled,
				"target_url":           tfTargetUrl,
				"status_code":          tfStatusCode,
				"rule_match_condition": tfRuleMatchCond,
				"matchers":             tfMatchersList,
			})
			if diags.HasError() {
				return core.DiagsToError(diags)
			}

			tfRules = append(tfRules, tfRuleObj)
		}

		tfRulesList, diags := types.ListValue(types.ObjectType{AttrTypes: redirectRuleTypes}, tfRules)
		if diags.HasError() {
			return core.DiagsToError(diags)
		}

		var objDiags diag.Diagnostics

		redirectsVal, objDiags = types.ObjectValue(redirectsTypes, map[string]attr.Value{
			"rules": tfRulesList,
		})
		if objDiags.HasError() {
			return core.DiagsToError(objDiags)
		}
	}

	// blockedCountries
	var blockedCountries []attr.Value
	if distribution.Config.BlockedCountries != nil {
		for _, c := range distribution.Config.BlockedCountries {
			blockedCountries = append(blockedCountries, types.StringValue(string(c)))
		}
	}

	modelBlockedCountries, diags := types.ListValue(types.StringType, blockedCountries)
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	// originRequestHeaders
	originRequestHeaders := types.MapNull(types.StringType)
	if distribution.Config.Backend.HttpBackend != nil {
		if origHeaders := distribution.Config.Backend.HttpBackend.OriginRequestHeaders; len(origHeaders) > 0 {
			headers := map[string]attr.Value{}
			for k, v := range origHeaders {
				headers[k] = types.StringValue(v)
			}

			mappedHeaders, diags := types.MapValue(types.StringType, headers)
			originRequestHeaders = mappedHeaders

			if diags.HasError() {
				return core.DiagsToError(diags)
			}
		}
	}

	// geofencing
	oldGeofencingMap := make(map[string][]*string)
	if oldConfig.Backend.Geofencing != nil {
		oldGeofencingMap = *oldConfig.Backend.Geofencing
	}

	reconciledGeofencingData := make(map[string][]string)
	if distribution.Config.Backend.HttpBackend != nil {
		if geofencingAPI := distribution.Config.Backend.HttpBackend.Geofencing; len(geofencingAPI) > 0 {
			newGeofencingMap := geofencingAPI
			for url, newCountries := range newGeofencingMap {
				oldCountriesPtrs := oldGeofencingMap[url]

				oldCountries := utils.ConvertPointerSliceToStringSlice(oldCountriesPtrs)

				reconciledCountries := utils.ReconcileStringSlices(oldCountries, newCountries)
				reconciledGeofencingData[url] = reconciledCountries
			}
		}
	}

	geofencingVal := types.MapNull(geofencingTypes.ElemType)
	if len(reconciledGeofencingData) > 0 {
		geofencingMapElems := make(map[string]attr.Value)
		for url, countries := range reconciledGeofencingData {
			listVal, diags := types.ListValueFrom(ctx, types.StringType, countries)
			if diags.HasError() {
				return core.DiagsToError(diags)
			}

			geofencingMapElems[url] = listVal
		}

		var mappedGeofencing basetypes.MapValue

		mappedGeofencing, diags = types.MapValue(geofencingTypes.ElemType, geofencingMapElems)
		if diags.HasError() {
			return core.DiagsToError(diags)
		}

		geofencingVal = mappedGeofencing
	}
	// Map Backend Fields (HTTP or Bucket)
	var backendValues map[string]attr.Value

	if distribution.Config.Backend.HttpBackend != nil {
		backendValues = map[string]attr.Value{
			"type":                   types.StringValue("http"),
			"origin_url":             types.StringValue(distribution.Config.Backend.HttpBackend.OriginUrl),
			"origin_request_headers": originRequestHeaders,
			"geofencing":             geofencingVal,
			// bucket fields must be null when using HTTP
			"bucket_url":  types.StringNull(),
			"region":      types.StringNull(),
			"credentials": types.ObjectNull(backendCredentialsTypes),
		}
	} else if distribution.Config.Backend.BucketBackend != nil {
		// Preserve secrets from previous state because API does not return them
		accessKeyVal := types.StringNull()
		secretKeyVal := types.StringNull()

		if oldConfig.Backend.Credentials != nil && oldConfig.Backend.Credentials.AccessKey != nil {
			accessKeyVal = types.StringValue(*oldConfig.Backend.Credentials.AccessKey)
		}

		if oldConfig.Backend.Credentials != nil && oldConfig.Backend.Credentials.SecretKey != nil {
			secretKeyVal = types.StringValue(*oldConfig.Backend.Credentials.SecretKey)
		}

		credentialsObj, diags := types.ObjectValue(backendCredentialsTypes, map[string]attr.Value{
			"access_key_id":     accessKeyVal,
			"secret_access_key": secretKeyVal,
		})
		if diags.HasError() {
			return core.DiagsToError(diags)
		}

		backendValues = map[string]attr.Value{
			"type":        types.StringValue("bucket"),
			"bucket_url":  types.StringValue(distribution.Config.Backend.BucketBackend.BucketUrl),
			"region":      types.StringValue(distribution.Config.Backend.BucketBackend.Region),
			"credentials": credentialsObj,
			// HTTP field must be null when using Bucket
			"origin_url":             types.StringNull(),
			"origin_request_headers": types.MapNull(types.StringType),
			"geofencing":             types.MapNull(geofencingTypes.ElemType),
		}
	}

	// note that httpbackend is hardcoded here as long as it is the only available backend
	backend, diags := types.ObjectValue(backendTypes, backendValues)
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	// Map Waf
	var pl *string
	if distribution.Config.Waf.ParanoiaLevel != nil {
		pl = new(string(*distribution.Config.Waf.ParanoiaLevel))
	}

	wafObjAttrs := map[string]attr.Value{
		"mode":                          types.StringValue(string(distribution.Config.Waf.Mode)),
		"type":                          types.StringValue(string(distribution.Config.Waf.Type)),
		"paranoia_level":                types.StringPointerValue(pl),
		"allowed_http_versions":         conversion.StringListToSet(ctx, distribution.Config.Waf.AllowedHttpVersions, &diags),
		"allowed_request_content_types": conversion.StringListToSet(ctx, distribution.Config.Waf.AllowedRequestContentTypes, &diags),
		"allowed_http_methods":          conversion.StringListToSet(ctx, distribution.Config.Waf.AllowedHttpMethods, &diags),
		"enabled_rule_ids":              conversion.StringListToSet(ctx, distribution.Config.Waf.EnabledRuleIds, &diags),
		"disabled_rule_ids":             conversion.StringListToSet(ctx, distribution.Config.Waf.DisabledRuleIds, &diags),
		"log_only_rule_ids":             conversion.StringListToSet(ctx, distribution.Config.Waf.LogOnlyRuleIds, &diags),
		"enabled_rule_group_ids":        conversion.StringListToSet(ctx, distribution.Config.Waf.EnabledRuleGroupIds, &diags),
		"disabled_rule_group_ids":       conversion.StringListToSet(ctx, distribution.Config.Waf.DisabledRuleGroupIds, &diags),
		"log_only_rule_group_ids":       conversion.StringListToSet(ctx, distribution.Config.Waf.LogOnlyRuleGroupIds, &diags),
		"enabled_rule_collection_ids":   conversion.StringListToSet(ctx, distribution.Config.Waf.EnabledRuleCollectionIds, &diags),
		"disabled_rule_collection_ids":  conversion.StringListToSet(ctx, distribution.Config.Waf.DisabledRuleCollectionIds, &diags),
		"log_only_rule_collection_ids":  conversion.StringListToSet(ctx, distribution.Config.Waf.LogOnlyRuleCollectionIds, &diags),
	}

	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	var wafVal attr.Value

	var diagWaf diag.Diagnostics

	wafVal, diagWaf = types.ObjectValue(wafTypes, wafObjAttrs)
	if diagWaf.HasError() {
		return core.DiagsToError(diagWaf)
	}

	optimizerVal := types.ObjectNull(optimizerTypes)
	if o := distribution.Config.Optimizer; o != nil {
		optimizerEnabled, ok := o.GetEnabledOk()
		if ok {
			var diags diag.Diagnostics

			optimizerVal, diags = types.ObjectValue(optimizerTypes, map[string]attr.Value{
				"enabled": types.BoolPointerValue(optimizerEnabled),
			})
			if diags.HasError() {
				return core.DiagsToError(diags)
			}
		}
	}

	tlsObjAttrs := map[string]attr.Value{
		"enable_tls_10": types.BoolValue(distribution.Config.Tls.EnableTls10),
		"enable_tls_11": types.BoolValue(distribution.Config.Tls.EnableTls11),
	}

	tlsVal, diagTls := types.ObjectValue(tlsTypes, tlsObjAttrs)
	if diagTls.HasError() {
		return core.DiagsToError(diagTls)
	}

	var cacheKeyHeaders []attr.Value
	for _, h := range distribution.Config.CacheConfig.CacheKeyHeaders {
		cacheKeyHeaders = append(cacheKeyHeaders, types.StringValue(h))
	}

	cacheKeyHeadersList, diags := types.ListValue(types.StringType, cacheKeyHeaders)
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	var queryStringVaryParams []attr.Value
	for _, p := range distribution.Config.CacheConfig.QueryStringVaryParameters {
		queryStringVaryParams = append(queryStringVaryParams, types.StringValue(p))
	}

	queryStringVaryParamsList, diags := types.ListValue(types.StringType, queryStringVaryParams)
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	cacheConfigVal, diagCache := types.ObjectValue(cacheConfigTypes, map[string]attr.Value{
		"cache_key_headers":            cacheKeyHeadersList,
		"query_string_vary_enabled":    types.BoolValue(distribution.Config.CacheConfig.QueryStringVaryEnabled),
		"query_string_vary_parameters": queryStringVaryParamsList,
	})
	if diagCache.HasError() {
		return core.DiagsToError(diagCache)
	}

	// blockedIps
	var blockedIps []attr.Value
	if distribution.Config.BlockedIps != nil {
		for _, ip := range distribution.Config.BlockedIps {
			blockedIps = append(blockedIps, types.StringValue(ip))
		}
	}

	modelBlockedIps, diags := types.ListValue(types.StringType, blockedIps)
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	defaultCacheDuration := types.StringPointerValue(distribution.Config.DefaultCacheDuration.Get())
	monthlyLimitBytes := types.Int64PointerValue(distribution.Config.MonthlyLimitBytes.Get())
	defaultRootObject := types.StringPointerValue(distribution.Config.DefaultRootObject.Get())
	custom404ErrorResponse := types.StringPointerValue(distribution.Config.Custom404ErrorResponse.Get())

	// LogSink: the API never returns raw credentials. Preserve any secrets
	// (username/password/token) from the existing state while refreshing the
	// non-sensitive fields (type, push_url) from the API response.
	logSinkVal, err := mapLogSinkResource(ctx, distribution.Config.LogSink, oldConfig.LogSink)
	if err != nil {
		return err
	}

	cfg, diags := types.ObjectValue(configTypes, map[string]attr.Value{
		"backend":                   backend,
		"regions":                   modelRegions,
		"blocked_countries":         modelBlockedCountries,
		"blocked_ips":               modelBlockedIps,
		"default_cache_duration":    defaultCacheDuration,
		"monthly_limit_bytes":       monthlyLimitBytes,
		"optimizer":                 optimizerVal,
		"redirects":                 redirectsVal,
		"waf":                       wafVal,
		"tls":                       tlsVal,
		"cache_config":              cacheConfigVal,
		"log_sink":                  logSinkVal,
		"strip_response_cookies":    types.BoolValue(distribution.Config.StripResponseCookies),
		"forward_host_header":       types.BoolValue(distribution.Config.ForwardHostHeader),
		"default_root_object":       defaultRootObject,
		"custom_404_error_response": custom404ErrorResponse,
	})
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	model.Config = cfg

	domains := []attr.Value{}
	if distribution.Domains != nil {
		for _, d := range distribution.Domains {
			domainErrors := []attr.Value{}
			if d.Errors != nil {
				for _, e := range d.Errors {
					if e.En == "" {
						return fmt.Errorf("error description missing")
					}

					domainErrors = append(domainErrors, types.StringValue(e.En))
				}
			}

			modelDomainErrors, diags := types.ListValue(types.StringType, domainErrors)
			if diags.HasError() {
				return core.DiagsToError(diags)
			}

			if d.Name == "" || d.Status == "" || d.Type == "" {
				return fmt.Errorf("domain entry incomplete")
			}

			modelDomain, diags := types.ObjectValue(domainTypes, map[string]attr.Value{
				"name":   types.StringValue(d.Name),
				"status": types.StringValue(string(d.Status)),
				"type":   types.StringValue(string(d.Type)),
				"errors": modelDomainErrors,
			})
			if diags.HasError() {
				return core.DiagsToError(diags)
			}

			domains = append(domains, modelDomain)
		}
	}

	modelDomains, diags := types.ListValue(types.ObjectType{AttrTypes: domainTypes}, domains)
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	model.Domains = modelDomains

	return nil
}

func toCreatePayload(ctx context.Context, model, configModel *Model) (*cdnSdk.CreateDistributionPayload, error) {
	if model == nil {
		return nil, fmt.Errorf("missing model")
	}

	var rawConfig distributionConfig

	diags := model.Config.As(ctx, &rawConfig, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    false,
		UnhandledUnknownAsEmpty: false,
	})
	if diags.HasError() {
		return nil, core.DiagsToError(diags)
	}

	var userConfig distributionConfig
	if configModel != nil && !utils.IsUndefined(configModel.Config) {
		diags = configModel.Config.As(ctx, &userConfig, basetypes.ObjectAsOptions{})
		if diags.HasError() {
			return nil, core.DiagsToError(diags)
		}
	}

	cfg, err := convertConfig(ctx, model)
	if err != nil {
		return nil, err
	}

	var optimizer *cdnSdk.Optimizer
	if cfg.Optimizer != nil {
		optimizer = cdnSdk.NewOptimizer(cfg.Optimizer.GetEnabled())
	}

	var tls *cdnSdk.TlsConfig
	if !utils.IsUndefined(rawConfig.Tls) {
		tls = &cfg.Tls
	}

	var backend *cdnSdk.CreateDistributionPayloadBackend
	if cfg.Backend.HttpBackend != nil {
		backend = &cdnSdk.CreateDistributionPayloadBackend{
			HttpBackendCreate: &cdnSdk.HttpBackendCreate{
				OriginUrl:            cfg.Backend.HttpBackend.OriginUrl,
				OriginRequestHeaders: &cfg.Backend.HttpBackend.OriginRequestHeaders,
				Geofencing:           &cfg.Backend.HttpBackend.Geofencing,
				Type:                 "http",
			},
		}
	} else if cfg.Backend.BucketBackend != nil {
		var accessKey, secretKey *string
		if rawConfig.Backend.Credentials != nil {
			accessKey = rawConfig.Backend.Credentials.AccessKey
			secretKey = rawConfig.Backend.Credentials.SecretKey
		}

		backend = &cdnSdk.CreateDistributionPayloadBackend{
			BucketBackendCreate: &cdnSdk.BucketBackendCreate{
				Type:      "bucket",
				BucketUrl: cfg.Backend.BucketBackend.BucketUrl,
				Region:    cfg.Backend.BucketBackend.Region,
				Credentials: cdnSdk.BucketCredentials{
					AccessKeyId:     *accessKey,
					SecretAccessKey: *secretKey,
				},
			},
		}
	}

	// Conditionally set the WAF payload to nil if it's not defined
	var wafPayload *cdnSdk.WafConfig
	if !utils.IsUndefined(rawConfig.Waf) {
		wafPayload = &cfg.Waf
	}

	var cacheConfig *cdnSdk.CacheConfigCreate
	if !utils.IsUndefined(rawConfig.CacheConfig) {
		var cacheModel cacheConfigModel

		diags := rawConfig.CacheConfig.As(ctx, &cacheModel, basetypes.ObjectAsOptions{})
		if diags.HasError() {
			return nil, core.DiagsToError(diags)
		}

		cacheConfig = cdnSdk.NewCacheConfigCreate()
		if !utils.IsUndefined(cacheModel.QueryStringVaryEnabled) {
			cacheConfig.SetQueryStringVaryEnabled(cacheModel.QueryStringVaryEnabled.ValueBool())
		}

		if !utils.IsUndefined(cacheModel.CacheKeyHeaders) {
			headers, err := conversion.StringListToSlice(cacheModel.CacheKeyHeaders)
			if err != nil {
				return nil, err
			}

			cacheConfig.SetCacheKeyHeaders(headers)
		}

		if !utils.IsUndefined(cacheModel.QueryStringVaryParameters) {
			params, err := conversion.StringListToSlice(cacheModel.QueryStringVaryParameters)
			if err != nil {
				return nil, err
			}

			cacheConfig.SetQueryStringVaryParameters(params)
		}
	}

	payload := &cdnSdk.CreateDistributionPayload{
		IntentId:         new(uuid.NewString()),
		Regions:          cfg.Regions,
		Backend:          *backend,
		BlockedCountries: cfg.BlockedCountries,
		BlockedIps:       cfg.BlockedIps,
		Optimizer:        optimizer,
		Redirects:        cfg.Redirects,
		Waf:              wafPayload,
		Tls:              tls,
		CacheConfig:      cacheConfig,
	}

	if !utils.IsUndefined(rawConfig.ForwardHostHeader) {
		payload.ForwardHostHeader = rawConfig.ForwardHostHeader.ValueBoolPointer()
	}

	if !utils.IsUndefined(rawConfig.StripResponseCookies) {
		payload.StripResponseCookies = rawConfig.StripResponseCookies.ValueBoolPointer()
	}

	if !utils.IsUndefined(rawConfig.DefaultCacheDuration) {
		payload.DefaultCacheDuration = conversion.StringValueToPointer(rawConfig.DefaultCacheDuration)
	}

	if !utils.IsUndefined(rawConfig.MonthlyLimitBytes) {
		payload.MonthlyLimitBytes = conversion.Int64ValueToPointer(rawConfig.MonthlyLimitBytes)
	}

	if !utils.IsUndefined(rawConfig.DefaultRootObject) {
		payload.DefaultRootObject = conversion.StringValueToPointer(rawConfig.DefaultRootObject)
	}

	if !utils.IsUndefined(rawConfig.Custom404ErrorResponse) {
		payload.Custom404ErrorResponse = conversion.StringValueToPointer(rawConfig.Custom404ErrorResponse)
	}

	if !utils.IsUndefined(rawConfig.LogSink) {
		logSinkPayload, err := toCreateLogSinkPayload(ctx, rawConfig.LogSink, userConfig.LogSink)
		if err != nil {
			return nil, fmt.Errorf("mapping log_sink: %w", err)
		}

		payload.LogSink = logSinkPayload
	}

	return payload, nil
}

func toPatchPayload(ctx context.Context, model *Model, extraModels ...*Model) (*cdnSdk.PatchDistributionPayload, error) {
	if model == nil {
		return nil, fmt.Errorf("missing model")
	}

	if model.Config.IsNull() || model.Config.IsUnknown() {
		return nil, fmt.Errorf("config cannot be nil or unknown")
	}

	var stateModel, rawConfigModel *Model
	if len(extraModels) > 0 {
		stateModel = extraModels[0]
	}

	if len(extraModels) > 1 {
		rawConfigModel = extraModels[1]
	}

	configModel := distributionConfig{}

	diags := model.Config.As(ctx, &configModel, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    false,
		UnhandledUnknownAsEmpty: false,
	})
	if diags.HasError() {
		return nil, core.DiagsToError(diags)
	}

	regions := []cdnSdk.Region{}
	if configModel.Regions != nil {
		for _, r := range *configModel.Regions {
			regionEnum, err := cdnSdk.NewRegionFromValue(r)
			if err != nil {
				return nil, fmt.Errorf("map regions: %w", err)
			}

			regions = append(regions, *regionEnum)
		}
	}

	// blockedCountries
	var blockedCountries []string
	if configModel.BlockedCountries != nil {
		tempBlockedCountries := []string{}
		for _, blockedCountry := range *configModel.BlockedCountries {
			validatedBlockedCountry, err := validateCountryCode(blockedCountry)
			if err != nil {
				return nil, fmt.Errorf("blocked countries: %w", err)
			}

			tempBlockedCountries = append(tempBlockedCountries, validatedBlockedCountry)
		}

		blockedCountries = tempBlockedCountries
	}

	// blockedIps
	var blockedIps []string
	if !utils.IsUndefined(configModel.BlockedIps) {
		bipDiags := configModel.BlockedIps.ElementsAs(ctx, &blockedIps, false)
		if bipDiags.HasError() {
			return nil, fmt.Errorf("blocked IPs: %w", core.DiagsToError(bipDiags))
		}
	}

	// tls
	var tls *cdnSdk.TlsConfigPatch
	if !utils.IsUndefined(configModel.Tls) {
		var tlsValue tlsConfig

		diags = configModel.Tls.As(ctx, &tlsValue, basetypes.ObjectAsOptions{})
		if diags.HasError() {
			return nil, core.DiagsToError(diags)
		}

		tls = &cdnSdk.TlsConfigPatch{
			EnableTls10: new(tlsValue.EnableTls10.ValueBool()),
			EnableTls11: new(tlsValue.EnableTls11.ValueBool()),
		}
	}

	// redirects
	redirectsConfig := convertRedirectconfig(configModel.Redirects)

	configPatchBackend := &cdnSdk.ConfigPatchBackend{}

	switch configModel.Backend.Type {
	case "http":
		geofencingPatch := map[string][]string{}
		if configModel.Backend.Geofencing != nil {
			gf := make(map[string][]string)
			for url, countries := range *configModel.Backend.Geofencing {
				countryStrings := make([]string, len(countries))
				for i, countryPtr := range countries {
					if countryPtr == nil {
						return nil, fmt.Errorf("geofencing url %q has a null value", url)
					}

					countryStrings[i] = *countryPtr
				}

				gf[url] = countryStrings
			}

			geofencingPatch = gf
		}

		configPatchBackend.HttpBackendPatch = &cdnSdk.HttpBackendPatch{
			OriginRequestHeaders: configModel.Backend.OriginRequestHeaders,
			OriginUrl:            configModel.Backend.OriginURL,
			Type:                 "http",
			Geofencing:           &geofencingPatch,
		}
	case "bucket":
		configPatchBackend.BucketBackendPatch = &cdnSdk.BucketBackendPatch{
			Type:      "bucket",
			BucketUrl: configModel.Backend.BucketURL,
			Region:    configModel.Backend.Region,
		}
		if configModel.Backend.Credentials != nil {
			configPatchBackend.BucketBackendPatch.Credentials = &cdnSdk.BucketCredentials{
				AccessKeyId:     *configModel.Backend.Credentials.AccessKey,
				SecretAccessKey: *configModel.Backend.Credentials.SecretKey,
			}
		}
	}

	configPatch := &cdnSdk.ConfigPatch{
		Backend:          configPatchBackend,
		Regions:          regions,
		BlockedCountries: blockedCountries,
		BlockedIps:       blockedIps,
		Redirects:        redirectsConfig,
		Tls:              tls,
	}

	// forwardHostHeader
	if !utils.IsUndefined(configModel.ForwardHostHeader) {
		configPatch.ForwardHostHeader = new(configModel.ForwardHostHeader.ValueBool())
	}
	// stripResponseCookies
	if !utils.IsUndefined(configModel.StripResponseCookies) {
		configPatch.StripResponseCookies = configModel.StripResponseCookies.ValueBoolPointer()
	}

	if !utils.IsUndefined(configModel.DefaultCacheDuration) {
		configPatch.DefaultCacheDuration = *cdnSdk.NewNullableString(conversion.StringValueToPointer(configModel.DefaultCacheDuration))
	}

	if !utils.IsUndefined(configModel.MonthlyLimitBytes) {
		configPatch.MonthlyLimitBytes = *cdnSdk.NewNullableInt64(conversion.Int64ValueToPointer(configModel.MonthlyLimitBytes))
	}

	// DefaultRootObject: set the value when provided, or explicitly set it to
	// null so the API removes any existing default_root_object configuration.
	if utils.IsUndefined(configModel.DefaultRootObject) {
		configPatch.SetDefaultRootObjectNil()
	} else {
		configPatch.SetDefaultRootObject(configModel.DefaultRootObject.ValueString())
	}

	// Custom404ErrorResponse: set the value when provided, or explicitly set it
	// to null so the API removes any existing custom_404_error_response configuration.
	if utils.IsUndefined(configModel.Custom404ErrorResponse) {
		configPatch.SetCustom404ErrorResponseNil()
	} else {
		configPatch.SetCustom404ErrorResponse(configModel.Custom404ErrorResponse.ValueString())
	}

	configPatch.Waf = &cdnSdk.WafConfigPatch{
		Mode: new(cdnSdk.WAFMODE_DISABLED),
		Type: new(cdnSdk.WAFTYPE_FREE),
	}

	// Map WAF Update
	if !utils.IsUndefined(configModel.Waf) {
		var wafModel wafConfig

		diags := configModel.Waf.As(ctx, &wafModel, basetypes.ObjectAsOptions{})
		if diags.HasError() {
			return nil, core.DiagsToError(diags)
		}

		configPatch.Waf.Mode = new(cdnSdk.WafMode(wafModel.Mode.ValueString()))
		configPatch.Waf.Type = new(cdnSdk.WafType(wafModel.Type.ValueString()))
		configPatch.Waf.AllowedHttpVersions = conversion.TerraformStringSetToList(ctx, wafModel.AllowedHttpVersions, &diags)
		configPatch.Waf.AllowedRequestContentTypes = conversion.TerraformStringSetToList(ctx, wafModel.AllowedRequestContentTypes, &diags)
		configPatch.Waf.AllowedHttpMethods = conversion.TerraformStringSetToList(ctx, wafModel.AllowedHttpMethods, &diags)
		configPatch.Waf.EnabledRuleIds = conversion.TerraformStringSetToList(ctx, wafModel.EnabledRuleIds, &diags)
		configPatch.Waf.DisabledRuleIds = conversion.TerraformStringSetToList(ctx, wafModel.DisabledRuleIds, &diags)
		configPatch.Waf.LogOnlyRuleIds = conversion.TerraformStringSetToList(ctx, wafModel.LogOnlyRuleIds, &diags)
		configPatch.Waf.EnabledRuleGroupIds = conversion.TerraformStringSetToList(ctx, wafModel.EnabledRuleGroupIds, &diags)
		configPatch.Waf.DisabledRuleGroupIds = conversion.TerraformStringSetToList(ctx, wafModel.DisabledRuleGroupIds, &diags)
		configPatch.Waf.LogOnlyRuleGroupIds = conversion.TerraformStringSetToList(ctx, wafModel.LogOnlyRuleGroupIds, &diags)
		configPatch.Waf.EnabledRuleCollectionIds = conversion.TerraformStringSetToList(ctx, wafModel.EnabledRuleCollectionIds, &diags)
		configPatch.Waf.DisabledRuleCollectionIds = conversion.TerraformStringSetToList(ctx, wafModel.DisabledRuleCollectionIds, &diags)
		configPatch.Waf.LogOnlyRuleCollectionIds = conversion.TerraformStringSetToList(ctx, wafModel.LogOnlyRuleCollectionIds, &diags)

		if diags.HasError() {
			return nil, core.DiagsToError(diags)
		}

		if !utils.IsUndefined(wafModel.ParanoiaLevel) {
			configPatch.Waf.ParanoiaLevel = new(cdnSdk.WafParanoiaLevel(wafModel.ParanoiaLevel.ValueString()))
		}
	}

	if !utils.IsUndefined(configModel.Optimizer) {
		var optimizerModel optimizerConfig

		diags = configModel.Optimizer.As(ctx, &optimizerModel, basetypes.ObjectAsOptions{})
		if diags.HasError() {
			return nil, core.DiagsToError(diags)
		}

		optimizer := cdnSdk.NewOptimizerPatch()
		if !utils.IsUndefined(optimizerModel.Enabled) {
			optimizer.SetEnabled(optimizerModel.Enabled.ValueBool())
		}

		configPatch.Optimizer = optimizer
	}

	var cacheConfigPatch *cdnSdk.CacheConfigPatch
	if !utils.IsUndefined(configModel.CacheConfig) {
		var cacheModel cacheConfigModel

		diags = configModel.CacheConfig.As(ctx, &cacheModel, basetypes.ObjectAsOptions{})
		if diags.HasError() {
			return nil, core.DiagsToError(diags)
		}

		cacheConfigPatch = cdnSdk.NewCacheConfigPatch()
		if !utils.IsUndefined(cacheModel.QueryStringVaryEnabled) {
			cacheConfigPatch.SetQueryStringVaryEnabled(cacheModel.QueryStringVaryEnabled.ValueBool())
		}

		if !utils.IsUndefined(cacheModel.CacheKeyHeaders) {
			headers, err := conversion.StringListToSlice(cacheModel.CacheKeyHeaders)
			if err != nil {
				return nil, err
			}

			cacheConfigPatch.SetCacheKeyHeaders(headers)
		}

		if !utils.IsUndefined(cacheModel.QueryStringVaryParameters) {
			params, err := conversion.StringListToSlice(cacheModel.QueryStringVaryParameters)
			if err != nil {
				return nil, err
			}

			cacheConfigPatch.SetQueryStringVaryParameters(params)
		}
	}

	configPatch.CacheConfig = cacheConfigPatch

	// LogSink: set the value when the user provided one, or explicitly set it
	// to null so the API removes any existing log_sink configuration.
	if utils.IsUndefined(configModel.LogSink) {
		configPatch.SetLogSinkNil()
	} else {
		var stateConfig distributionConfig
		if stateModel != nil && !utils.IsUndefined(stateModel.Config) {
			diags = stateModel.Config.As(ctx, &stateConfig, basetypes.ObjectAsOptions{})
			if diags.HasError() {
				return nil, core.DiagsToError(diags)
			}
		}

		var rawConfig distributionConfig
		if rawConfigModel != nil && !utils.IsUndefined(rawConfigModel.Config) {
			diags = rawConfigModel.Config.As(ctx, &rawConfig, basetypes.ObjectAsOptions{})
			if diags.HasError() {
				return nil, core.DiagsToError(diags)
			}
		}

		logSinkPatch, err := toPatchLogSinkPayload(ctx, configModel.LogSink, stateConfig.LogSink, rawConfig.LogSink)
		if err != nil {
			return nil, fmt.Errorf("mapping log_sink: %w", err)
		}

		configPatch.SetLogSink(*logSinkPatch)
	}

	return &cdnSdk.PatchDistributionPayload{
		Config:   configPatch,
		IntentId: new(uuid.NewString()),
	}, nil
}

// getLogSinkPassword extracts the password to send on Create, preferring the
// legacy `password` field and falling back to `password_wo` from the config.
func getLogSinkPassword(planCreds, configCreds *logSinkCredentialsConfig) string {
	if planCreds != nil && !utils.IsUndefined(planCreds.Password) {
		return planCreds.Password.ValueString()
	}

	if configCreds != nil && !utils.IsUndefined(configCreds.PasswordWo) {
		return configCreds.PasswordWo.ValueString()
	}

	return ""
}

// getLogSinkToken extracts the bearer token to send on Create, preferring the
// legacy `token` field and falling back to `token_wo` from the config.
func getLogSinkToken(planCreds, configCreds *logSinkCredentialsConfig) string {
	if planCreds != nil && !utils.IsUndefined(planCreds.Token) {
		return planCreds.Token.ValueString()
	}

	if configCreds != nil && !utils.IsUndefined(configCreds.TokenWo) {
		return configCreds.TokenWo.ValueString()
	}

	return ""
}

// shouldSendLokiCredentials returns true when Loki credentials must be
// included in the PATCH request. Because Loki credentials in the API are
// atomic ({username, password} together), the password must also be re-sent
// when the username changes, or when the sink type changes, even if the
// version counter was not explicitly bumped.
func shouldSendLokiCredentials(
	planSink, stateSink *logSinkConfig,
	planCreds, stateCreds, configCreds *logSinkCredentialsConfig,
) bool {
	// Legacy plain `password` set in plan: always send
	if planCreds != nil && !utils.IsUndefined(planCreds.Password) {
		return true
	}
	// No write-only password available in config: cannot send
	if configCreds == nil || utils.IsUndefined(configCreds.PasswordWo) {
		return false
	}
	// Explicit rotation signal via version counter bump
	if stateCreds != nil && !planCreds.PasswordWoVersion.Equal(stateCreds.PasswordWoVersion) {
		return true
	}
	// Username changed: must re-send credentials atomically alongside new username.
	// Only trigger if state username was known (avoid false positives on fresh import).
	if stateCreds != nil && !utils.IsUndefined(stateCreds.Username) &&
		!planCreds.Username.Equal(stateCreds.Username) {
		return true
	}
	// Top-level sink type changed (e.g. OTLP -> Loki)
	if stateSink != nil && !utils.IsUndefined(stateSink.Type) &&
		!planSink.Type.Equal(stateSink.Type) {
		return true
	}

	return false
}

// shouldSendOtlpCredentials returns true when OTLP credentials must be
// included in the PATCH request. Basic credentials couple {username, password},
// and credential type or sink type changes require sending credentials.
func shouldSendOtlpCredentials(
	planSink, stateSink *logSinkConfig,
	planCreds, stateCreds, configCreds *logSinkCredentialsConfig,
) bool {
	if planCreds != nil {
		if !utils.IsUndefined(planCreds.Password) {
			return true
		}

		if !utils.IsUndefined(planCreds.Token) {
			return true
		}
	}

	noPasswordWo := configCreds == nil || utils.IsUndefined(configCreds.PasswordWo)

	noTokenWo := configCreds == nil || utils.IsUndefined(configCreds.TokenWo)
	if noPasswordWo && noTokenWo {
		return false
	}

	// Explicit rotation signals via version bump
	if stateCreds != nil {
		if !planCreds.PasswordWoVersion.Equal(stateCreds.PasswordWoVersion) {
			return true
		}

		if !planCreds.TokenWoVersion.Equal(stateCreds.TokenWoVersion) {
			return true
		}
	}
	// Username changed: re-send credentials atomically (only relevant for basic)
	if stateCreds != nil && !utils.IsUndefined(stateCreds.Username) &&
		!planCreds.Username.Equal(stateCreds.Username) {
		return true
	}
	// Top-level sink type changed (e.g. Loki -> OTLP)
	if stateSink != nil && !utils.IsUndefined(stateSink.Type) &&
		!planSink.Type.Equal(stateSink.Type) {
		return true
	}
	// Credentials type changed (basic <-> bearer)
	if stateCreds != nil && !utils.IsUndefined(stateCreds.Type) &&
		!planCreds.Type.Equal(stateCreds.Type) {
		return true
	}

	return false
}

// getLogSinkPasswordForPatch returns the password to send on Update, or nil if
// the password has not been rotated and does not need to be re-sent.
func getLogSinkPasswordForPatch(
	planSink, stateSink *logSinkConfig,
	planCreds, stateCreds, configCreds *logSinkCredentialsConfig,
) *string {
	if planCreds != nil && !utils.IsUndefined(planCreds.Password) {
		s := planCreds.Password.ValueString()
		return &s
	}

	if shouldSendLokiCredentials(planSink, stateSink, planCreds, stateCreds, configCreds) ||
		shouldSendOtlpCredentials(planSink, stateSink, planCreds, stateCreds, configCreds) {
		if configCreds != nil && !utils.IsUndefined(configCreds.PasswordWo) {
			s := configCreds.PasswordWo.ValueString()
			return &s
		}
	}

	return nil
}

// getLogSinkTokenForPatch returns the token to send on Update, or nil if
// the token has not been rotated and does not need to be re-sent.
func getLogSinkTokenForPatch(
	planSink, stateSink *logSinkConfig,
	planCreds, stateCreds, configCreds *logSinkCredentialsConfig,
) *string {
	if planCreds != nil && !utils.IsUndefined(planCreds.Token) {
		s := planCreds.Token.ValueString()
		return &s
	}

	if shouldSendOtlpCredentials(planSink, stateSink, planCreds, stateCreds, configCreds) {
		if configCreds != nil && !utils.IsUndefined(configCreds.TokenWo) {
			s := configCreds.TokenWo.ValueString()
			return &s
		}
	}

	return nil
}

// toCreateLogSinkPayload converts the log_sink Terraform object into the
// CreateDistributionPayloadLogSink SDK type. The Terraform schema uses a
// single log_sink block with a "type" discriminator ("loki" or "otlp"),
// so this function branches on that value.
func toCreateLogSinkPayload(ctx context.Context, planLogSink, configLogSink types.Object) (*cdnSdk.CreateDistributionPayloadLogSink, error) {
	var planModel logSinkConfig

	diags := planLogSink.As(ctx, &planModel, basetypes.ObjectAsOptions{})
	if diags.HasError() {
		return nil, core.DiagsToError(diags)
	}

	var planCreds logSinkCredentialsConfig

	diags = planModel.Credentials.As(ctx, &planCreds, basetypes.ObjectAsOptions{})
	if diags.HasError() {
		return nil, core.DiagsToError(diags)
	}

	var configCreds logSinkCredentialsConfig
	if !utils.IsUndefined(configLogSink) {
		var configModel logSinkConfig

		diags = configLogSink.As(ctx, &configModel, basetypes.ObjectAsOptions{})
		if diags.HasError() {
			return nil, core.DiagsToError(diags)
		}

		if !utils.IsUndefined(configModel.Credentials) {
			diags = configModel.Credentials.As(ctx, &configCreds, basetypes.ObjectAsOptions{})
			if diags.HasError() {
				return nil, core.DiagsToError(diags)
			}
		}
	}

	switch planModel.Type.ValueString() {
	case string(cdnSdk.LOKILOGSINKCREATETYPE_LOKI):
		return &cdnSdk.CreateDistributionPayloadLogSink{
			LokiLogSinkCreate: &cdnSdk.LokiLogSinkCreate{
				Credentials: cdnSdk.LokiLogSinkCredentials{
					Username: planCreds.Username.ValueString(),
					Password: getLogSinkPassword(&planCreds, &configCreds),
				},
				PushUrl: planModel.PushUrl.ValueString(),
				Type:    cdnSdk.LokiLogSinkCreateType(planModel.Type.ValueString()),
			},
		}, nil
	case string(cdnSdk.OTLPLOGSINKCREATETYPE_OTLP):
		otlpCreds, err := toOtlpCreateCredentials(&planCreds, &configCreds)
		if err != nil {
			return nil, err
		}

		return &cdnSdk.CreateDistributionPayloadLogSink{
			OtlpLogSinkCreate: &cdnSdk.OtlpLogSinkCreate{
				Credentials: *otlpCreds,
				PushUrl:     planModel.PushUrl.ValueString(),
				Type:        cdnSdk.OtlpLogSinkCreateType(planModel.Type.ValueString()),
			},
		}, nil
	default:
		return nil, fmt.Errorf("unexpected log_sink type %q; must be one of %q or %q",
			planModel.Type.ValueString(),
			cdnSdk.LOKILOGSINKCREATETYPE_LOKI,
			cdnSdk.OTLPLOGSINKCREATETYPE_OTLP)
	}
}

// toOtlpCreateCredentials builds the OtlpLogSinkCreateCredentials union based
// on the credentials.type discriminator ("basic" or "bearer").
func toOtlpCreateCredentials(planCreds, configCreds *logSinkCredentialsConfig) (*cdnSdk.OtlpLogSinkCreateCredentials, error) {
	switch planCreds.Type.ValueString() {
	case string(cdnSdk.OTLPLOGSINKBASICCREDENTIALSTYPE_BASIC):
		return &cdnSdk.OtlpLogSinkCreateCredentials{
			OtlpLogSinkBasicCredentials: &cdnSdk.OtlpLogSinkBasicCredentials{
				Type:     cdnSdk.OTLPLOGSINKBASICCREDENTIALSTYPE_BASIC,
				Username: planCreds.Username.ValueString(),
				Password: getLogSinkPassword(planCreds, configCreds),
			},
		}, nil
	case string(cdnSdk.OTLPLOGSINKBEARERCREDENTIALSTYPE_BEARER):
		return &cdnSdk.OtlpLogSinkCreateCredentials{
			OtlpLogSinkBearerCredentials: &cdnSdk.OtlpLogSinkBearerCredentials{
				Type:  cdnSdk.OTLPLOGSINKBEARERCREDENTIALSTYPE_BEARER,
				Token: getLogSinkToken(planCreds, configCreds),
			},
		}, nil
	default:
		return nil, fmt.Errorf("unexpected otlp credentials type %q; must be one of %q or %q",
			planCreds.Type.ValueString(),
			cdnSdk.OTLPLOGSINKBASICCREDENTIALSTYPE_BASIC,
			cdnSdk.OTLPLOGSINKBEARERCREDENTIALSTYPE_BEARER)
	}
}

// toPatchLogSinkPayload converts the log_sink Terraform object into the
// ConfigPatchLogSink SDK type used by the Update path.
func toPatchLogSinkPayload(ctx context.Context, planLogSink, stateLogSink, configLogSink types.Object) (*cdnSdk.ConfigPatchLogSink, error) {
	var planModel logSinkConfig

	diags := planLogSink.As(ctx, &planModel, basetypes.ObjectAsOptions{})
	if diags.HasError() {
		return nil, core.DiagsToError(diags)
	}

	var planCreds logSinkCredentialsConfig

	diags = planModel.Credentials.As(ctx, &planCreds, basetypes.ObjectAsOptions{})
	if diags.HasError() {
		return nil, core.DiagsToError(diags)
	}

	var (
		stateCreds logSinkCredentialsConfig
		stateModel logSinkConfig
	)
	if !utils.IsUndefined(stateLogSink) {
		diags = stateLogSink.As(ctx, &stateModel, basetypes.ObjectAsOptions{})
		if diags.HasError() {
			return nil, core.DiagsToError(diags)
		}

		if !utils.IsUndefined(stateModel.Credentials) {
			diags = stateModel.Credentials.As(ctx, &stateCreds, basetypes.ObjectAsOptions{})
			if diags.HasError() {
				return nil, core.DiagsToError(diags)
			}
		}
	}

	var configCreds logSinkCredentialsConfig
	if !utils.IsUndefined(configLogSink) {
		var configModel logSinkConfig

		diags = configLogSink.As(ctx, &configModel, basetypes.ObjectAsOptions{})
		if diags.HasError() {
			return nil, core.DiagsToError(diags)
		}

		if !utils.IsUndefined(configModel.Credentials) {
			diags = configModel.Credentials.As(ctx, &configCreds, basetypes.ObjectAsOptions{})
			if diags.HasError() {
				return nil, core.DiagsToError(diags)
			}
		}
	}

	pushUrl := planModel.PushUrl.ValueString()

	switch planModel.Type.ValueString() {
	case string(cdnSdk.LOKILOGSINKPATCHTYPE_LOKI):
		var lokiCreds *cdnSdk.LokiLogSinkCredentials
		if pwd := getLogSinkPasswordForPatch(&planModel, &stateModel, &planCreds, &stateCreds, &configCreds); pwd != nil {
			lokiCreds = &cdnSdk.LokiLogSinkCredentials{
				Username: planCreds.Username.ValueString(),
				Password: *pwd,
			}
		}

		return &cdnSdk.ConfigPatchLogSink{
			LokiLogSinkPatch: &cdnSdk.LokiLogSinkPatch{
				Credentials: lokiCreds,
				PushUrl:     &pushUrl,
				Type:        cdnSdk.LokiLogSinkPatchType(planModel.Type.ValueString()),
			},
		}, nil
	case string(cdnSdk.OTLPLOGSINKPATCHTYPE_OTLP):
		otlpCreds, err := toOtlpPatchCredentials(&planModel, &stateModel, &planCreds, &stateCreds, &configCreds)
		if err != nil {
			return nil, err
		}

		return &cdnSdk.ConfigPatchLogSink{
			OtlpLogSinkPatch: &cdnSdk.OtlpLogSinkPatch{
				Credentials: otlpCreds,
				PushUrl:     &pushUrl,
				Type:        cdnSdk.OtlpLogSinkPatchType(planModel.Type.ValueString()),
			},
		}, nil
	default:
		return nil, fmt.Errorf("unexpected log_sink type %q; must be one of %q or %q",
			planModel.Type.ValueString(),
			cdnSdk.LOKILOGSINKPATCHTYPE_LOKI,
			cdnSdk.OTLPLOGSINKPATCHTYPE_OTLP)
	}
}

func toOtlpPatchCredentials(planSink, stateSink *logSinkConfig, planCreds, stateCreds, configCreds *logSinkCredentialsConfig) (*cdnSdk.OtlpLogSinkPatchCredentials, error) {
	switch planCreds.Type.ValueString() {
	case string(cdnSdk.OTLPLOGSINKBASICCREDENTIALSTYPE_BASIC):
		pwd := getLogSinkPasswordForPatch(planSink, stateSink, planCreds, stateCreds, configCreds)
		if pwd == nil {
			return nil, nil
		}

		return &cdnSdk.OtlpLogSinkPatchCredentials{
			OtlpLogSinkBasicCredentials: &cdnSdk.OtlpLogSinkBasicCredentials{
				Type:     cdnSdk.OTLPLOGSINKBASICCREDENTIALSTYPE_BASIC,
				Username: planCreds.Username.ValueString(),
				Password: *pwd,
			},
		}, nil
	case string(cdnSdk.OTLPLOGSINKBEARERCREDENTIALSTYPE_BEARER):
		tok := getLogSinkTokenForPatch(planSink, stateSink, planCreds, stateCreds, configCreds)
		if tok == nil {
			return nil, nil
		}

		return &cdnSdk.OtlpLogSinkPatchCredentials{
			OtlpLogSinkBearerCredentials: &cdnSdk.OtlpLogSinkBearerCredentials{
				Type:  cdnSdk.OTLPLOGSINKBEARERCREDENTIALSTYPE_BEARER,
				Token: *tok,
			},
		}, nil
	default:
		return nil, fmt.Errorf("unexpected otlp credentials type %q; must be one of %q or %q",
			planCreds.Type.ValueString(),
			cdnSdk.OTLPLOGSINKBASICCREDENTIALSTYPE_BASIC,
			cdnSdk.OTLPLOGSINKBEARERCREDENTIALSTYPE_BEARER)
	}
}

func convertRedirectconfig(redirectConfigModel *redirectConfig) *cdnSdk.RedirectConfig {
	var redirectsConfig *cdnSdk.RedirectConfig
	if redirectConfigModel != nil {
		sdkRules := []cdnSdk.RedirectRule{}
		if len(redirectConfigModel.Rules) > 0 {
			for _, rule := range redirectConfigModel.Rules {
				matchers := []cdnSdk.Matcher{}
				for _, matcher := range rule.Matchers {
					var matchCond *cdnSdk.MatchCondition
					if matcher.ValueMatchCondition != nil {
						cond := cdnSdk.MatchCondition(*matcher.ValueMatchCondition)
						matchCond = &cond
					}

					matchers = append(matchers, cdnSdk.Matcher{
						Values:              matcher.Values,
						ValueMatchCondition: matchCond,
					})
				}

				var ruleMatchCond *cdnSdk.MatchCondition
				if rule.RuleMatchCondition != nil {
					ruleMatchCond = new(cdnSdk.MatchCondition(*rule.RuleMatchCondition))
				}

				targetUrl := rule.TargetUrl

				sdkConfigRule := cdnSdk.RedirectRule{
					Description:        rule.Description,
					Enabled:            rule.Enabled,
					Matchers:           matchers,
					RuleMatchCondition: ruleMatchCond,
					StatusCode:         cdnSdk.RedirectRuleStatusCode(rule.StatusCode),
					TargetUrl:          targetUrl,
				}
				sdkRules = append(sdkRules, sdkConfigRule)
			}
		}

		redirectsConfig = &cdnSdk.RedirectConfig{
			Rules: sdkRules,
		}
	}

	return redirectsConfig
}

func convertConfig(ctx context.Context, model *Model) (*cdnSdk.Config, error) {
	if model == nil {
		return nil, errors.New("model cannot be nil")
	}

	if utils.IsUndefined(model.Config) {
		return nil, errors.New("config cannot be nil or unknown")
	}

	configModel := distributionConfig{}

	diags := model.Config.As(ctx, &configModel, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    false,
		UnhandledUnknownAsEmpty: false,
	})
	if diags.HasError() {
		return nil, core.DiagsToError(diags)
	}

	// regions
	regions := []cdnSdk.Region{}
	for _, r := range *configModel.Regions {
		regionEnum, err := cdnSdk.NewRegionFromValue(r)
		if err != nil {
			return nil, err
		}

		regions = append(regions, *regionEnum)
	}

	// tls
	var tls cdnSdk.TlsConfig
	if !utils.IsUndefined(configModel.Tls) {
		var tlsValue tlsConfig

		diags := configModel.Tls.As(ctx, &tlsValue, basetypes.ObjectAsOptions{})
		if diags.HasError() {
			return nil, core.DiagsToError(diags)
		}

		tls = cdnSdk.TlsConfig{
			EnableTls10: tlsValue.EnableTls10.ValueBool(),
			EnableTls11: tlsValue.EnableTls11.ValueBool(),
		}
	}

	// blockedCountries
	var blockedCountries []string
	if configModel.BlockedCountries != nil {
		for _, blockedCountry := range *configModel.BlockedCountries {
			validatedBlockedCountry, err := validateCountryCode(blockedCountry)
			if err != nil {
				return nil, err
			}

			blockedCountries = append(blockedCountries, validatedBlockedCountry)
		}
	}

	// redirects
	redirectsConfig := convertRedirectconfig(configModel.Redirects)

	if configModel.Redirects != nil {
		sdkRules := []cdnSdk.RedirectRule{}

		if len(configModel.Redirects.Rules) > 0 {
			for _, rule := range configModel.Redirects.Rules {
				matchers := []cdnSdk.Matcher{}
				for _, matcher := range rule.Matchers {
					var matchCond *cdnSdk.MatchCondition
					if matcher.ValueMatchCondition != nil {
						cond := cdnSdk.MatchCondition(*matcher.ValueMatchCondition)
						matchCond = &cond
					}

					matchers = append(matchers, cdnSdk.Matcher{
						Values:              matcher.Values,
						ValueMatchCondition: matchCond,
					})
				}

				var ruleMatchCond *cdnSdk.MatchCondition
				if rule.RuleMatchCondition != nil {
					ruleMatchCond = new(cdnSdk.MatchCondition(*rule.RuleMatchCondition))
				}

				sdkConfigRule := cdnSdk.RedirectRule{
					Description:        rule.Description,
					Enabled:            rule.Enabled,
					Matchers:           matchers,
					RuleMatchCondition: ruleMatchCond,
					StatusCode:         cdnSdk.RedirectRuleStatusCode(rule.StatusCode),
					TargetUrl:          rule.TargetUrl,
				}
				sdkRules = append(sdkRules, sdkConfigRule)
			}
		}

		redirectsConfig = &cdnSdk.RedirectConfig{
			Rules: sdkRules,
		}
	}

	// geofencing
	geofencing := map[string][]string{}
	if configModel.Backend.Geofencing != nil {
		for endpoint, countryCodes := range *configModel.Backend.Geofencing {
			geofencingCountry := make([]string, len(countryCodes))
			for i, countryCodePtr := range countryCodes {
				if countryCodePtr == nil {
					return nil, fmt.Errorf("geofencing url %q has a null value", endpoint)
				}

				validatedCountry, err := validateCountryCode(*countryCodePtr)
				if err != nil {
					return nil, err
				}

				geofencingCountry[i] = validatedCountry
			}

			geofencing[endpoint] = geofencingCountry
		}
	}

	// blockedIps
	var blockedIps []string
	if !utils.IsUndefined(configModel.BlockedIps) {
		diags := configModel.BlockedIps.ElementsAs(ctx, &blockedIps, false)
		if diags.HasError() {
			return nil, core.DiagsToError(diags)
		}
	}

	var cacheConfig cdnSdk.CacheConfig
	if !utils.IsUndefined(configModel.CacheConfig) {
		var cacheModel cacheConfigModel

		diags := configModel.CacheConfig.As(ctx, &cacheModel, basetypes.ObjectAsOptions{})
		if diags.HasError() {
			return nil, core.DiagsToError(diags)
		}

		var cacheKeyHeaders []string
		if !utils.IsUndefined(cacheModel.CacheKeyHeaders) {
			headers, err := conversion.StringListToSlice(cacheModel.CacheKeyHeaders)
			if err != nil {
				return nil, err
			}

			cacheKeyHeaders = headers
		}

		var queryStringVaryParams []string
		if !utils.IsUndefined(cacheModel.QueryStringVaryParameters) {
			params, err := conversion.StringListToSlice(cacheModel.QueryStringVaryParameters)
			if err != nil {
				return nil, err
			}

			queryStringVaryParams = params
		}

		queryStringVaryEnabled := false
		if !utils.IsUndefined(cacheModel.QueryStringVaryEnabled) {
			queryStringVaryEnabled = cacheModel.QueryStringVaryEnabled.ValueBool()
		}

		cacheConfig = cdnSdk.CacheConfig{
			CacheKeyHeaders:           cacheKeyHeaders,
			QueryStringVaryEnabled:    queryStringVaryEnabled,
			QueryStringVaryParameters: queryStringVaryParams,
		}
	}

	cdnConfig := &cdnSdk.Config{
		Backend:          cdnSdk.ConfigBackend{},
		Regions:          regions,
		BlockedCountries: blockedCountries,
		BlockedIps:       blockedIps,
		Redirects:        redirectsConfig,
		Tls:              tls,
		CacheConfig:      cacheConfig,
	}

	if !utils.IsUndefined(configModel.DefaultCacheDuration) {
		cdnConfig.DefaultCacheDuration = *cdnSdk.NewNullableString(conversion.StringValueToPointer(configModel.DefaultCacheDuration))
	}

	if !utils.IsUndefined(configModel.MonthlyLimitBytes) {
		cdnConfig.MonthlyLimitBytes = *cdnSdk.NewNullableInt64(conversion.Int64ValueToPointer(configModel.MonthlyLimitBytes))
	}

	if !utils.IsUndefined(configModel.DefaultRootObject) {
		cdnConfig.DefaultRootObject = *cdnSdk.NewNullableString(conversion.StringValueToPointer(configModel.DefaultRootObject))
	}

	if !utils.IsUndefined(configModel.Custom404ErrorResponse) {
		cdnConfig.Custom404ErrorResponse = *cdnSdk.NewNullableString(conversion.StringValueToPointer(configModel.Custom404ErrorResponse))
	}

	if !utils.IsUndefined(configModel.Waf) {
		var wafModel wafConfig

		diags := configModel.Waf.As(ctx, &wafModel, basetypes.ObjectAsOptions{})
		if diags.HasError() {
			return nil, core.DiagsToError(diags)
		}

		cdnConfig.Waf = cdnSdk.WafConfig{
			Mode:                       cdnSdk.WafMode(wafModel.Mode.ValueString()),
			Type:                       cdnSdk.WafType(wafModel.Type.ValueString()),
			AllowedHttpVersions:        conversion.TerraformStringSetToList(ctx, wafModel.AllowedHttpVersions, &diags),
			AllowedRequestContentTypes: conversion.TerraformStringSetToList(ctx, wafModel.AllowedRequestContentTypes, &diags),
			AllowedHttpMethods:         conversion.TerraformStringSetToList(ctx, wafModel.AllowedHttpMethods, &diags),
			EnabledRuleIds:             conversion.TerraformStringSetToList(ctx, wafModel.EnabledRuleIds, &diags),
			DisabledRuleIds:            conversion.TerraformStringSetToList(ctx, wafModel.DisabledRuleIds, &diags),
			LogOnlyRuleIds:             conversion.TerraformStringSetToList(ctx, wafModel.LogOnlyRuleIds, &diags),
			EnabledRuleGroupIds:        conversion.TerraformStringSetToList(ctx, wafModel.EnabledRuleGroupIds, &diags),
			DisabledRuleGroupIds:       conversion.TerraformStringSetToList(ctx, wafModel.DisabledRuleGroupIds, &diags),
			LogOnlyRuleGroupIds:        conversion.TerraformStringSetToList(ctx, wafModel.LogOnlyRuleGroupIds, &diags),
			EnabledRuleCollectionIds:   conversion.TerraformStringSetToList(ctx, wafModel.EnabledRuleCollectionIds, &diags),
			DisabledRuleCollectionIds:  conversion.TerraformStringSetToList(ctx, wafModel.DisabledRuleCollectionIds, &diags),
			LogOnlyRuleCollectionIds:   conversion.TerraformStringSetToList(ctx, wafModel.LogOnlyRuleCollectionIds, &diags),
		}

		if !utils.IsUndefined(wafModel.ParanoiaLevel) {
			pl := cdnSdk.WafParanoiaLevel(wafModel.ParanoiaLevel.ValueString())
			cdnConfig.Waf.ParanoiaLevel = &pl
		}
	}

	switch configModel.Backend.Type {
	case "http":
		originRequestHeaders := map[string]string{}
		if configModel.Backend.OriginRequestHeaders != nil {
			maps.Copy(originRequestHeaders, *configModel.Backend.OriginRequestHeaders)
		}

		cdnConfig.Backend.HttpBackend = &cdnSdk.HttpBackend{
			OriginRequestHeaders: originRequestHeaders,
			OriginUrl:            *configModel.Backend.OriginURL,
			Type:                 "http",
			Geofencing:           geofencing,
		}
	case "bucket":
		cdnConfig.Backend.BucketBackend = &cdnSdk.BucketBackend{
			Type:      "bucket",
			BucketUrl: *configModel.Backend.BucketURL,
			Region:    *configModel.Backend.Region,
		}
	}

	if !utils.IsUndefined(configModel.Optimizer) {
		var optimizerModel optimizerConfig

		diags := configModel.Optimizer.As(ctx, &optimizerModel, basetypes.ObjectAsOptions{})
		if diags.HasError() {
			return nil, core.DiagsToError(diags)
		}

		if !utils.IsUndefined(optimizerModel.Enabled) {
			cdnConfig.Optimizer = cdnSdk.NewOptimizer(optimizerModel.Enabled.ValueBool())
		}
	}

	return cdnConfig, nil
}

// mapLogSinkResource maps the API log_sink response into a Terraform object
// suitable for the resource schema. Credentials are preserved from the prior
// Terraform state (`oldLogSink`) only when the sink type has not changed,
// because the API never returns raw secrets. If the sink type was changed
// out-of-band (e.g. Loki <-> OTLP), credentials from the old sink type do not
// apply to the new one and are cleared so Terraform can re-apply the configured
// credentials on the next apply.
//
// Returns a null object when the API response has no log_sink configured.
func mapLogSinkResource(ctx context.Context, apiLogSink *cdnSdk.ConfigLogSink, oldLogSink types.Object) (types.Object, error) {
	if apiLogSink == nil {
		return types.ObjectNull(logSinkTypes), nil
	}

	// Extract the prior credentials and sink type so we can preserve secrets that
	// the API does not return, provided the sink type hasn't changed.
	var (
		oldCreds logSinkCredentialsConfig
		oldType  types.String
	)
	if !utils.IsUndefined(oldLogSink) {
		var oldLogSinkModel logSinkConfig

		diags := oldLogSink.As(ctx, &oldLogSinkModel, basetypes.ObjectAsOptions{})
		if diags.HasError() {
			return types.ObjectNull(logSinkTypes), core.DiagsToError(diags)
		}

		oldType = oldLogSinkModel.Type
		if !utils.IsUndefined(oldLogSinkModel.Credentials) {
			diags = oldLogSinkModel.Credentials.As(ctx, &oldCreds, basetypes.ObjectAsOptions{})
			if diags.HasError() {
				return types.ObjectNull(logSinkTypes), core.DiagsToError(diags)
			}
		}
	}

	var typeVal, pushUrlVal types.String

	credsAttrs := map[string]attr.Value{
		"type":                types.StringNull(),
		"username":            types.StringNull(),
		"password":            types.StringNull(),
		"password_wo":         types.StringNull(),
		"password_wo_version": types.Int64Null(),
		"token":               types.StringNull(),
		"token_wo":            types.StringNull(),
		"token_wo_version":    types.Int64Null(),
	}

	switch {
	case apiLogSink.LokiLogSink != nil:
		typeVal = types.StringValue(string(apiLogSink.LokiLogSink.Type))
		pushUrlVal = types.StringValue(apiLogSink.LokiLogSink.PushUrl)
		// Loki only supports basic auth (username/password). Only preserve
		// secrets if the prior state was also Loki; if the sink type was changed
		// out-of-band, the old credentials do not apply.
		if !utils.IsUndefined(oldType) &&
			oldType.ValueString() == string(cdnSdk.LOKILOGSINKTYPE_LOKI) {
			if !oldCreds.Username.IsNull() {
				credsAttrs["username"] = oldCreds.Username
			}

			if !oldCreds.Password.IsNull() {
				credsAttrs["password"] = oldCreds.Password
			}

			if !oldCreds.PasswordWoVersion.IsNull() {
				credsAttrs["password_wo_version"] = oldCreds.PasswordWoVersion
			}
		}
	case apiLogSink.OtlpLogSink != nil:
		typeVal = types.StringValue(string(apiLogSink.OtlpLogSink.Type))
		pushUrlVal = types.StringValue(apiLogSink.OtlpLogSink.PushUrl)
		// OTLP supports both basic and bearer credentials. Only restore
		// whichever credentials the user previously configured if the prior
		// state was also OTLP; if the sink type was changed out-of-band, the
		// old credentials do not apply.
		if !utils.IsUndefined(oldType) &&
			oldType.ValueString() == string(cdnSdk.OTLPLOGSINKTYPE_OTLP) {
			if !oldCreds.Type.IsNull() {
				credsAttrs["type"] = oldCreds.Type
			}

			if !oldCreds.Username.IsNull() {
				credsAttrs["username"] = oldCreds.Username
			}

			if !oldCreds.Password.IsNull() {
				credsAttrs["password"] = oldCreds.Password
			}

			if !oldCreds.PasswordWoVersion.IsNull() {
				credsAttrs["password_wo_version"] = oldCreds.PasswordWoVersion
			}

			if !oldCreds.Token.IsNull() {
				credsAttrs["token"] = oldCreds.Token
			}

			if !oldCreds.TokenWoVersion.IsNull() {
				credsAttrs["token_wo_version"] = oldCreds.TokenWoVersion
			}
		}
	default:
		return types.ObjectNull(logSinkTypes), nil
	}

	credsObj, diags := types.ObjectValue(logSinkCredentialsTypes, credsAttrs)
	if diags.HasError() {
		return types.ObjectNull(logSinkTypes), core.DiagsToError(diags)
	}

	logSinkObj, diags := types.ObjectValue(logSinkTypes, map[string]attr.Value{
		"type":        typeVal,
		"push_url":    pushUrlVal,
		"credentials": credsObj,
	})
	if diags.HasError() {
		return types.ObjectNull(logSinkTypes), core.DiagsToError(diags)
	}

	return logSinkObj, nil
}

// validateCountryCode checks for a valid country user input. This is just a quick check
// since the API already does a more thorough check.
func validateCountryCode(country string) (string, error) {
	if len(country) != 2 {
		return "", errors.New("country code must be exactly 2 characters long")
	}

	upperCountry := strings.ToUpper(country)

	// Check if both characters are alphabetical letters within the ASCII range A-Z.
	// Yes, we could use the unicode package, but we are only targeting ASCII letters specifically, so
	// let's omit this dependency.
	char1 := upperCountry[0]
	char2 := upperCountry[1]

	if !((char1 >= 'A' && char1 <= 'Z') && (char2 >= 'A' && char2 <= 'Z')) {
		return "", fmt.Errorf("country code '%s' must consist of two alphabetical letters (A-Z or a-z)", country)
	}

	return upperCountry, nil
}

// originPathValidator validates origin path attributes such as
// default_root_object and custom_404_error_response, matching the CDN API
// validation rules (must not be empty/whitespace-only, must not be '/' only,
// and must not contain a URL scheme).
type originPathValidator struct{}

func (v originPathValidator) Description(_ context.Context) string {
	return "value must be a non-empty origin path, must not be '/' only, and must not contain a URL scheme"
}

func (v originPathValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v originPathValidator) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) { // nolint:gocritic // function signature required by Terraform
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	val := req.ConfigValue.ValueString()
	trimmed := strings.TrimSpace(val)

	if trimmed == "" {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid origin path",
			fmt.Sprintf("%s must not be empty or whitespace only.", req.Path.String()),
		)

		return
	}

	if strings.TrimLeft(trimmed, "/") == "" {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid origin path",
			fmt.Sprintf("%s must not be '/' only.", req.Path.String()),
		)
	}

	if strings.Contains(val, "://") {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid origin path",
			fmt.Sprintf("%s must not contain a URL scheme.", req.Path.String()),
		)
	}
}
