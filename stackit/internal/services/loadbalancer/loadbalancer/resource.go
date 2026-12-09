package loadbalancer

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int32planmodifier"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework-validators/int32validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/stackitcloud/stackit-sdk-go/core/oapierror"
	loadbalancer "github.com/stackitcloud/stackit-sdk-go/services/loadbalancer/v2api"
	"github.com/stackitcloud/stackit-sdk-go/services/loadbalancer/v2api/wait"

	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/conversion"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/core"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/utils"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/validate"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ resource.Resource                = &loadBalancerResource{}
	_ resource.ResourceWithConfigure   = &loadBalancerResource{}
	_ resource.ResourceWithImportState = &loadBalancerResource{}
	_ resource.ResourceWithModifyPlan  = &loadBalancerResource{}
)

type Model struct {
	Id                             types.String `tfsdk:"id"` // needed by TF
	ProjectId                      types.String `tfsdk:"project_id"`
	Errors                         types.Set    `tfsdk:"errors"`
	ExternalAddress                types.String `tfsdk:"external_address"`
	DisableSecurityGroupAssignment types.Bool   `tfsdk:"disable_security_group_assignment"`
	Labels                         types.Map    `tfsdk:"labels"`
	Listeners                      types.List   `tfsdk:"listeners"`
	Name                           types.String `tfsdk:"name"`
	PlanId                         types.String `tfsdk:"plan_id"`
	Networks                       types.List   `tfsdk:"networks"`
	Options                        types.Object `tfsdk:"options"`
	PrivateAddress                 types.String `tfsdk:"private_address"`
	Status                         types.String `tfsdk:"status"`
	TargetPools                    types.List   `tfsdk:"target_pools"`
	Region                         types.String `tfsdk:"region"`
	SecurityGroupId                types.String `tfsdk:"security_group_id"`
	LoadBalancerSecurityGroupId    types.String `tfsdk:"load_balancer_security_group_id"`
	Version                        types.String `tfsdk:"version"`
}

var errorsTypes = map[string]attr.Type{
	"description": types.StringType,
	"type":        types.StringType,
}

// Struct corresponding to Model.Listeners[i]
type listener struct {
	DisplayName          types.String `tfsdk:"display_name"`
	Port                 types.Int32  `tfsdk:"port"`
	Protocol             types.String `tfsdk:"protocol"`
	ServerNameIndicators types.List   `tfsdk:"server_name_indicators"`
	TargetPool           types.String `tfsdk:"target_pool"`
	TCP                  types.Object `tfsdk:"tcp"`
	UDP                  types.Object `tfsdk:"udp"`
}

// Types corresponding to listener
var listenerTypes = map[string]attr.Type{
	"display_name":           types.StringType,
	"port":                   types.Int32Type,
	"protocol":               types.StringType,
	"server_name_indicators": types.ListType{ElemType: types.ObjectType{AttrTypes: serverNameIndicatorTypes}},
	"target_pool":            types.StringType,
	"tcp":                    types.ObjectType{AttrTypes: tcpTypes},
	"udp":                    types.ObjectType{AttrTypes: udpTypes},
}

// Struct corresponding to listener.ServerNameIndicators[i]
type serverNameIndicator struct {
	Name types.String `tfsdk:"name"`
}

// Types corresponding to serverNameIndicator
var serverNameIndicatorTypes = map[string]attr.Type{
	"name": types.StringType,
}

type tcp struct {
	IdleTimeout types.String `tfsdk:"idle_timeout"`
}

var tcpTypes = map[string]attr.Type{
	"idle_timeout": types.StringType,
}

type udp struct {
	IdleTimeout types.String `tfsdk:"idle_timeout"`
}

var udpTypes = map[string]attr.Type{
	"idle_timeout": types.StringType,
}

// Struct corresponding to Model.Networks[i]
type network struct {
	NetworkId types.String `tfsdk:"network_id"`
	Role      types.String `tfsdk:"role"`
}

// Types corresponding to network
var networkTypes = map[string]attr.Type{
	"network_id": types.StringType,
	"role":       types.StringType,
}

// Struct corresponding to Model.Options
type options struct {
	ACL                types.Set    `tfsdk:"acl"`
	AccessLogs         types.Bool   `tfsdk:"access_logs"`
	EphemeralAddress   types.Bool   `tfsdk:"ephemeral_address"`
	PrivateNetworkOnly types.Bool   `tfsdk:"private_network_only"`
	Observability      types.Object `tfsdk:"observability"`
}

// Types corresponding to options
var optionsTypes = map[string]attr.Type{
	"acl":                  types.SetType{ElemType: types.StringType},
	"access_logs":          types.BoolType,
	"ephemeral_address":    types.BoolType,
	"private_network_only": types.BoolType,
	"observability":        types.ObjectType{AttrTypes: observabilityTypes},
}

type observability struct {
	Logs    types.Object `tfsdk:"logs"`
	Metrics types.Object `tfsdk:"metrics"`
}

var observabilityTypes = map[string]attr.Type{
	"logs":    types.ObjectType{AttrTypes: observabilityOptionTypes},
	"metrics": types.ObjectType{AttrTypes: observabilityOptionTypes},
}

type observabilityOption struct {
	CredentialsRef types.String `tfsdk:"credentials_ref"`
	PushUrl        types.String `tfsdk:"push_url"`
}

var observabilityOptionTypes = map[string]attr.Type{
	"credentials_ref": types.StringType,
	"push_url":        types.StringType,
}

// Struct corresponding to Model.TargetPools[i]
type targetPool struct {
	ActiveHealthCheck  types.Object `tfsdk:"active_health_check"`
	Name               types.String `tfsdk:"name"`
	TargetPort         types.Int32  `tfsdk:"target_port"`
	Targets            types.List   `tfsdk:"targets"`
	SessionPersistence types.Object `tfsdk:"session_persistence"`
}

// Types corresponding to targetPool
var targetPoolTypes = map[string]attr.Type{
	"active_health_check": types.ObjectType{AttrTypes: activeHealthCheckTypes},
	"name":                types.StringType,
	"target_port":         types.Int32Type,
	"targets":             types.ListType{ElemType: types.ObjectType{AttrTypes: targetTypes}},
	"session_persistence": types.ObjectType{AttrTypes: sessionPersistenceTypes},
}

// Struct corresponding to targetPool.ActiveHealthCheck
type activeHealthCheck struct {
	AltPort            types.Int32  `tfsdk:"alt_port"`
	HealthyThreshold   types.Int32  `tfsdk:"healthy_threshold"`
	HttpHealthChecks   types.Object `tfsdk:"http_health_checks"`
	Interval           types.String `tfsdk:"interval"`
	IntervalJitter     types.String `tfsdk:"interval_jitter"`
	Timeout            types.String `tfsdk:"timeout"`
	UnhealthyThreshold types.Int32  `tfsdk:"unhealthy_threshold"`
}

// Types corresponding to activeHealthCheck
var activeHealthCheckTypes = map[string]attr.Type{
	"alt_port":            types.Int32Type,
	"healthy_threshold":   types.Int32Type,
	"http_health_checks":  types.ObjectType{AttrTypes: httpHealthChecksTypes},
	"interval":            types.StringType,
	"interval_jitter":     types.StringType,
	"timeout":             types.StringType,
	"unhealthy_threshold": types.Int32Type,
}

type httpHealthChecks struct {
	OkStatus types.Set    `tfsdk:"ok_status"`
	Path     types.String `tfsdk:"path"`
	Tls      types.Object `tfsdk:"tls"`
}

var httpHealthChecksTypes = map[string]attr.Type{
	"ok_status": types.SetType{ElemType: types.StringType},
	"path":      types.StringType,
	"tls":       types.ObjectType{AttrTypes: tlsConfigTypes},
}

type tlsConfig struct {
	CustomCA           types.String `tfsdk:"custom_ca"`
	Enabled            types.Bool   `tfsdk:"enabled"`
	SkipCertValidation types.Bool   `tfsdk:"skip_certificate_validation"`
}

var tlsConfigTypes = map[string]attr.Type{
	"custom_ca":                   types.StringType,
	"enabled":                     types.BoolType,
	"skip_certificate_validation": types.BoolType,
}

// Struct corresponding to targetPool.Targets[i]
type target struct {
	DisplayName types.String `tfsdk:"display_name"`
	Ip          types.String `tfsdk:"ip"`
}

// Types corresponding to target
var targetTypes = map[string]attr.Type{
	"display_name": types.StringType,
	"ip":           types.StringType,
}

// Struct corresponding to targetPool.SessionPersistence
type sessionPersistence struct {
	UseSourceIPAddress types.Bool `tfsdk:"use_source_ip_address"`
}

// Types corresponding to SessionPersistence
var sessionPersistenceTypes = map[string]attr.Type{
	"use_source_ip_address": types.BoolType,
}

// NewLoadBalancerResource is a helper function to simplify the provider implementation.
func NewLoadBalancerResource() resource.Resource {
	return &loadBalancerResource{}
}

// loadBalancerResource is the resource implementation.
type loadBalancerResource struct {
	client       loadbalancer.DefaultAPI
	providerData core.ProviderData
}

// Metadata returns the resource type name.
func (r *loadBalancerResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_loadbalancer"
}

// ModifyPlan implements resource.ResourceWithModifyPlan.
// Use the modifier to set the effective region in the current plan.
func (r *loadBalancerResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) { // nolint:gocritic // function signature required by Terraform
	var configModel Model
	// skip initial empty configuration to avoid follow-up errors
	if req.Config.Raw.IsNull() {
		return
	}

	resp.Diagnostics.Append(req.Config.Get(ctx, &configModel)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var planModel Model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &planModel)...)
	if resp.Diagnostics.HasError() {
		return
	}

	utils.AdaptRegion(ctx, configModel.Region, &planModel.Region, r.providerData.GetRegion(), resp)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.Plan.Set(ctx, planModel)...)
	if resp.Diagnostics.HasError() {
		return
	}
}

// ConfigValidators validates the resource configuration
func (r *loadBalancerResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var model Model
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// validation is done in extracted func so it's easier to unit-test it
	validateConfig(ctx, &resp.Diagnostics, &model)
}

func validateConfig(ctx context.Context, diags *diag.Diagnostics, model *Model) {
	validateHealthCheckTLS(ctx, diags, model)

	externalAddressIsSet := !model.ExternalAddress.IsNull()

	lbOptions, err := toOptionsPayload(ctx, model)
	if err != nil || lbOptions == nil {
		if !externalAddressIsSet {
			core.LogAndAddError(ctx, diags, "Error configuring load balancer", fmt.Sprintf("You need to provide exactly one of `external_address`, `options.private_network_only = true`, or `options.ephemeral_address = true`. %v", err))
		}
		return
	}

	privateNetworkOnly := lbOptions.PrivateNetworkOnly != nil && *lbOptions.PrivateNetworkOnly
	ephemeralAddress := lbOptions.EphemeralAddress != nil && *lbOptions.EphemeralAddress

	count := 0
	if externalAddressIsSet {
		count++
	}

	if privateNetworkOnly {
		count++
	}

	if ephemeralAddress {
		count++
	}

	if count != 1 {
		core.LogAndAddError(ctx, diags, "Error configuring load balancer", "You need to provide exactly one of `external_address`, `options.private_network_only = true`, or `options.ephemeral_address = true`.")
	}
}

// validateHealthCheckTLS verifies prints an error to the user when custom_ca is used when the config does not allow it.
// Logic is based on the description of the customCa attribute in the API docs.
func validateHealthCheckTLS(ctx context.Context, diags *diag.Diagnostics, model *Model) {
	if utils.IsUndefined(model.TargetPools) {
		return
	}

	targetPools := []targetPool{}
	diagnostics := model.TargetPools.ElementsAs(ctx, &targetPools, false)
	diags.Append(diagnostics...)

	if diagnostics.HasError() {
		return
	}

	for i := range targetPools {
		if utils.IsUndefined(targetPools[i].ActiveHealthCheck) {
			continue
		}

		activeHealthCheckModel := activeHealthCheck{}
		diagnostics = targetPools[i].ActiveHealthCheck.As(ctx, &activeHealthCheckModel, basetypes.ObjectAsOptions{})
		diags.Append(diagnostics...)

		if diagnostics.HasError() || utils.IsUndefined(activeHealthCheckModel.HttpHealthChecks) {
			continue
		}

		httpHealthChecksModel := httpHealthChecks{}
		diagnostics = activeHealthCheckModel.HttpHealthChecks.As(ctx, &httpHealthChecksModel, basetypes.ObjectAsOptions{})
		diags.Append(diagnostics...)

		if diagnostics.HasError() || utils.IsUndefined(httpHealthChecksModel.Tls) {
			continue
		}

		tlsModel := tlsConfig{}
		diagnostics = httpHealthChecksModel.Tls.As(ctx, &tlsModel, basetypes.ObjectAsOptions{})
		diags.Append(diagnostics...)

		if diagnostics.HasError() || utils.IsUndefined(tlsModel.CustomCA) {
			continue
		}

		if utils.IsUndefined(tlsModel.Enabled) || !tlsModel.Enabled.ValueBool() || (!utils.IsUndefined(tlsModel.SkipCertValidation) && tlsModel.SkipCertValidation.ValueBool()) {
			core.LogAndAddError(ctx, diags, "Invalid HTTP health check TLS configuration", fmt.Sprintf("target_pools[%d].active_health_check.http_health_checks.tls.custom_ca requires `enabled = true` and `skip_certificate_validation = false`", i))
		}
	}
}

// Configure adds the provider configured client to the resource.
func (r *loadBalancerResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	providerData, clients, ok := core.ParseProviderData(ctx, req.ProviderData, &resp.Diagnostics)
	if !ok {
		return
	}

	r.providerData = providerData
	r.client = clients.LoadbalancerV2Client

	tflog.Info(ctx, "Load Balancer client configured")
}

// Schema defines the schema for the resource.
func (r *loadBalancerResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	protocolOptions := []string{"PROTOCOL_UNSPECIFIED", "PROTOCOL_TCP", "PROTOCOL_UDP", "PROTOCOL_TCP_PROXY", "PROTOCOL_TLS_PASSTHROUGH"}
	roleOptions := []string{"ROLE_UNSPECIFIED", "ROLE_LISTENERS_AND_TARGETS", "ROLE_LISTENERS", "ROLE_TARGETS"}
	servicePlanOptions := []string{"p10", "p50", "p250", "p750"}

	descriptions := map[string]string{
		"main":                                  "Load Balancer resource schema.",
		"id":                                    "Terraform's internal resource ID. It is structured as \"`project_id`\",\"region\",\"`name`\".",
		"project_id":                            "STACKIT project ID to which the Load Balancer is associated.",
		"errors":                                "Reports all errors a Load Balancer has.",
		"errors.description":                    "The error description contains additional helpful user information to fix the error state of the Load Balancer.",
		"errors.type":                           "The error type specifies which part of the Load Balancer encountered the error.",
		"external_address":                      "External Load Balancer IP address where this Load Balancer is exposed.",
		"disable_security_group_assignment":     "If set to true, this will disable the automatic assignment of a security group to the load balancer's targets. This option is primarily used to allow targets that are not within the load balancer's own network or SNA (STACKIT network area). When this is enabled, you are fully responsible for ensuring network connectivity to the targets, including managing all routing and security group rules manually. This setting cannot be changed after the load balancer is created.",
		"labels":                                "Labels represent user-defined metadata as key-value pairs. Label count cannot exceed 64 per Load Balancer.",
		"listeners":                             "List of all listeners which will accept traffic. Limited to 20.",
		"port":                                  "Port number where we listen for traffic.",
		"protocol":                              "Protocol is the highest network protocol we understand to load balance. " + utils.FormatPossibleValues(protocolOptions...),
		"target_pool":                           "Reference target pool by target pool name.",
		"name":                                  "Load balancer name.",
		"plan_id":                               "The service plan ID. If not defined, the default service plan is `p10`. " + utils.FormatPossibleValues(servicePlanOptions...),
		"networks":                              "List of networks that listeners and targets reside in.",
		"network_id":                            "Openstack network ID.",
		"role":                                  "The role defines how the load balancer is using the network. " + utils.FormatPossibleValues(roleOptions...),
		"observability":                         "We offer Load Balancer metrics observability via ARGUS or external solutions. Not changeable after creation.",
		"observability_logs":                    "Observability logs configuration. Not changeable after creation.",
		"observability_logs_credentials_ref":    "Credentials reference for logs. Not changeable after creation.",
		"observability_logs_push_url":           "The ARGUS/Loki remote write Push URL to ship the logs to. Not changeable after creation.",
		"observability_metrics":                 "Observability metrics configuration. Not changeable after creation.",
		"observability_metrics_credentials_ref": "Credentials reference for metrics. Not changeable after creation.",
		"observability_metrics_push_url":        "The ARGUS/Prometheus remote write Push URL to ship the metrics to. Not changeable after creation.",
		"options":                               "Defines any optional functionality you want to have enabled on your load balancer.",
		"acl":                                   "Load Balancer is accessible only from an IP address in this range.",
		"access_logs":                           "Enable per-request access logs on the Load Balancer. Defaults to false.",
		"ephemeral_address":                     "This option automates the handling of the external IP address for a Load Balancer. If set to true a new IP address will be automatically created. It will also be automatically deleted when the Load Balancer is deleted.",
		"private_network_only":                  "If true, Load Balancer is accessible only via a private network IP address.",
		"session_persistence":                   "Here you can setup various session persistence options, so far only \"`use_source_ip_address`\" is supported.",
		"use_source_ip_address":                 "If true then all connections from one source IP address are redirected to the same target. This setting changes the load balancing algorithm to Maglev.",
		"server_name_indicators":                "A list of domain names to match in order to pass TLS traffic to the target pool in the current listener",
		"server_name_indicators.name":           "A domain name to match in order to pass TLS traffic to the target pool in the current listener",
		"private_address":                       "Transient private Load Balancer IP address. It can change any time.",
		"status":                                "Status of the Load Balancer.",
		"target_pools":                          "List of all target pools which will be used in the Load Balancer. Limited to 20.",
		"alt_port":                              "Overrides the default port used for health check probes.",
		"healthy_threshold":                     "Healthy threshold of the health checking.",
		"http_health_checks":                    "Options for the HTTP health checking.",
		"http_health_checks.ok_status":          "List of HTTP status codes that indicate a healthy response.",
		"http_health_checks.path":               "Path to send the health check request to.",
		"tls":                                   "TLS configuration for HTTP health checks.",
		"tls.custom_ca":                         "Specifies a custom Certificate Authority (CA). When provided, the health check will trust certificates signed by this CA, in addition to any system-trusted CAs. `enabled` needs to be set to true and `skip_certificate_validation` to false for this option.",
		"tls.enabled":                           "Enable TLS for HTTP health checks.",
		"tls.skip_certificate_validation":       "Bypass certificate validation for TLS HTTP health checks. This option is insecure and meant for testing purposes only.",
		"interval":                              "Interval duration of health checking in seconds.",
		"interval_jitter":                       "Interval duration threshold of the health checking in seconds.",
		"timeout":                               "Active health checking timeout duration in seconds.",
		"unhealthy_threshold":                   "Unhealthy threshold of the health checking.",
		"target_pools.name":                     "Target pool name.",
		"target_port":                           "Identical port number where each target listens for traffic.",
		"targets":                               "List of all targets which will be used in the pool. Limited to 1000.",
		"targets.display_name":                  "Target display name",
		"ip":                                    "Target IP",
		"region":                                "The resource region. If not defined, the provider region is used.",
		"security_group_id":                     "The ID of the automatically created security group that allows the targets to receive traffic from the LoadBalancer. Useful when disableTargetSecurityGroupAssignment=true to manually assign this security groups to targets.",
		"load_balancer_security_group_id":       "The ID of the egress security group assigned to the Load Balancer's internal machines. This ID is essential for allowing traffic from the Load Balancer to targets in different networks or STACKIT network areas (SNA). To enable this, create a security group rule for your target VMs and set the `remote_security_group_id` of that rule to this value. This is typically used when `disable_security_group_assignment` is set to `true`.",
		"tcp_options":                           "Options that are specific to the TCP protocol.",
		"tcp_options_idle_timeout":              "Time after which an idle connection is closed. The default value is set to 300 seconds, and the maximum value is 3600 seconds. The format is a duration and the unit must be seconds. Example: 30s",
		"udp_options":                           "Options that are specific to the UDP protocol.",
		"udp_options_idle_timeout":              "Time after which an idle session is closed. The default value is set to 1 minute, and the maximum value is 2 minutes. The format is a duration and the unit must be seconds. Example: 30s",
		"version":                               "Load balancer resource version. This is needed to have concurrency safe updates.",
	}

	resp.Schema = schema.Schema{
		Description: descriptions["main"],
		MarkdownDescription: `
## Setting up supporting infrastructure` + "\n" + `

The example below creates the supporting infrastructure using the STACKIT Terraform provider, including the network, network interface, a public IP address and server resources.
`,
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: descriptions["id"],
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"project_id": schema.StringAttribute{
				Description: descriptions["project_id"],
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					validate.UUID(),
				},
			},
			"errors": schema.SetNestedAttribute{
				Description: descriptions["errors"],
				Computed:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"type": schema.StringAttribute{
							Description: descriptions["errors.type"],
							Computed:    true,
						},
						"description": schema.StringAttribute{
							Description: descriptions["errors.description"],
							Computed:    true,
						},
					},
				},
			},
			"external_address": schema.StringAttribute{
				Description: descriptions["external_address"],
				Optional:    true,
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"disable_security_group_assignment": schema.BoolAttribute{
				Description: descriptions["disable_security_group_assignment"],
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.RequiresReplace(),
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"labels": schema.MapAttribute{
				Description: descriptions["labels"],
				Optional:    true,
				ElementType: types.StringType,
				Validators: []validator.Map{
					mapvalidator.SizeBetween(1, 64),
					mapvalidator.KeysAre(stringvalidator.LengthBetween(1, 63)),
					mapvalidator.ValueStringsAre(stringvalidator.LengthBetween(0, 63)),
				},
			},
			"plan_id": schema.StringAttribute{
				Description: descriptions["plan_id"],
				Optional:    true,
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"listeners": schema.ListNestedAttribute{
				Description: descriptions["listeners"],
				Required:    true,
				Validators: []validator.List{
					listvalidator.SizeBetween(1, 20),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"display_name": schema.StringAttribute{
							Description: descriptions["listeners.display_name"],
							Optional:    true,
							Computed:    true,
							PlanModifiers: []planmodifier.String{
								stringplanmodifier.UseStateForUnknown(),
							},
						},
						"port": schema.Int32Attribute{
							Description: descriptions["port"],
							Required:    true,
							PlanModifiers: []planmodifier.Int32{
								int32planmodifier.UseStateForUnknown(),
							},
						},
						"protocol": schema.StringAttribute{
							Description: descriptions["protocol"],
							Required:    true,
							PlanModifiers: []planmodifier.String{
								stringplanmodifier.UseStateForUnknown(),
							},
							Validators: []validator.String{
								stringvalidator.OneOf(protocolOptions...),
							},
						},
						"server_name_indicators": schema.ListNestedAttribute{
							Description:        descriptions["server_name_indicators"],
							DeprecationMessage: "`server_name_indicators` is deprecated and will be removed after October 2026",
							Optional:           true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"name": schema.StringAttribute{
										Description: descriptions["server_name_indicators.name"],
										Optional:    true,
									},
								},
							},
						},
						"target_pool": schema.StringAttribute{
							Description: descriptions["target_pool"],
							Required:    true,
							PlanModifiers: []planmodifier.String{
								stringplanmodifier.UseStateForUnknown(),
							},
						},
						"tcp": schema.SingleNestedAttribute{
							Description: descriptions["tcp_options"],
							Optional:    true,
							Attributes: map[string]schema.Attribute{
								"idle_timeout": schema.StringAttribute{
									Description: descriptions["tcp_options_idle_timeout"],
									Optional:    true,
								},
							},
						},
						"udp": schema.SingleNestedAttribute{
							Description: descriptions["udp_options"],
							Optional:    true,
							Computed:    false,
							Attributes: map[string]schema.Attribute{
								"idle_timeout": schema.StringAttribute{
									Description: descriptions["udp_options_idle_timeout"],
									Optional:    true,
								},
							},
						},
					},
				},
			},
			"name": schema.StringAttribute{
				Description: descriptions["name"],
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
					stringvalidator.LengthAtMost(63),
					validate.NoSeparator(),
				},
			},
			"networks": schema.ListNestedAttribute{
				Description: descriptions["networks"],
				Required:    true,
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
				Validators: []validator.List{
					listvalidator.SizeBetween(1, 1),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"network_id": schema.StringAttribute{
							Description: descriptions["network_id"],
							Required:    true,
							PlanModifiers: []planmodifier.String{
								stringplanmodifier.RequiresReplace(),
							},
							Validators: []validator.String{
								validate.UUID(),
								validate.NoSeparator(),
							},
						},
						"role": schema.StringAttribute{
							Description: descriptions["role"],
							Required:    true,
							PlanModifiers: []planmodifier.String{
								stringplanmodifier.RequiresReplace(),
								stringplanmodifier.UseStateForUnknown(),
							},
							Validators: []validator.String{
								stringvalidator.OneOf(roleOptions...),
							},
						},
					},
				},
			},
			"options": schema.SingleNestedAttribute{
				Description: descriptions["options"],
				Optional:    true,
				Computed:    true,
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.UseStateForUnknown(),
				},
				Attributes: map[string]schema.Attribute{
					"acl": schema.SetAttribute{
						Description: descriptions["acl"],
						ElementType: types.StringType,
						Optional:    true,
						Computed:    true,
						PlanModifiers: []planmodifier.Set{
							setplanmodifier.UseStateForUnknown(),
						},
						Validators: []validator.Set{
							setvalidator.ValueStringsAre(
								validate.CIDR(),
							),
						},
					},
					"access_logs": schema.BoolAttribute{
						Description: descriptions["access_logs"],
						Optional:    true,
						Computed:    true,
						PlanModifiers: []planmodifier.Bool{
							boolplanmodifier.UseStateForUnknown(),
						},
					},
					"ephemeral_address": schema.BoolAttribute{
						Description: descriptions["ephemeral_address"],
						Optional:    true,
						Computed:    true,
						PlanModifiers: []planmodifier.Bool{
							boolplanmodifier.UseStateForUnknown(),
							// The external address can't be updated in place. Treat null and false
							// as equal so that only an actual switch forces a replacement.
							boolplanmodifier.RequiresReplaceIf(
								func(_ context.Context, req planmodifier.BoolRequest, resp *boolplanmodifier.RequiresReplaceIfFuncResponse) {
									resp.RequiresReplace = req.PlanValue.IsUnknown() || req.PlanValue.ValueBool() != req.StateValue.ValueBool()
								},
								"requires replacement if `ephemeral_address` is switched on or off",
								"requires replacement if `ephemeral_address` is switched on or off",
							),
						},
					},
					"private_network_only": schema.BoolAttribute{
						Description: descriptions["private_network_only"],
						Optional:    true,
						Computed:    true,
						PlanModifiers: []planmodifier.Bool{
							boolplanmodifier.RequiresReplace(),
							boolplanmodifier.UseStateForUnknown(),
						},
					},
					"observability": schema.SingleNestedAttribute{
						Description: descriptions["observability"],
						Optional:    true,
						Computed:    true,
						PlanModifiers: []planmodifier.Object{
							objectplanmodifier.UseStateForUnknown(),
						},
						Attributes: map[string]schema.Attribute{
							"logs": schema.SingleNestedAttribute{
								Description: descriptions["observability_logs"],
								Optional:    true,
								Computed:    true,
								Attributes: map[string]schema.Attribute{
									"credentials_ref": schema.StringAttribute{
										Description: descriptions["observability_logs_credentials_ref"],
										Optional:    true,
										Computed:    true,
									},
									"push_url": schema.StringAttribute{
										Description: descriptions["observability_logs_push_url"],
										Optional:    true,
										Computed:    true,
									},
								},
							},
							"metrics": schema.SingleNestedAttribute{
								Description: descriptions["observability_metrics"],
								Optional:    true,
								Computed:    true,
								Attributes: map[string]schema.Attribute{
									"credentials_ref": schema.StringAttribute{
										Description: descriptions["observability_metrics_credentials_ref"],
										Optional:    true,
										Computed:    true,
									},
									"push_url": schema.StringAttribute{
										Description: descriptions["observability_metrics_push_url"],
										Optional:    true,
										Computed:    true,
									},
								},
							},
						},
					},
				},
			},
			"private_address": schema.StringAttribute{
				Description: descriptions["private_address"],
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"status": schema.StringAttribute{
				Description: descriptions["status"],
				Computed:    true,
			},
			"target_pools": schema.ListNestedAttribute{
				Description: descriptions["target_pools"],
				Required:    true,
				Validators: []validator.List{
					listvalidator.SizeBetween(1, 20),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"active_health_check": schema.SingleNestedAttribute{
							Description: descriptions["active_health_check"],
							Optional:    true,
							Computed:    true,
							Attributes: map[string]schema.Attribute{
								"alt_port": schema.Int32Attribute{
									Description: descriptions["alt_port"],
									Optional:    true,
									Validators: []validator.Int32{
										int32validator.Between(1, 65535),
									},
								},
								"healthy_threshold": schema.Int32Attribute{
									Description: descriptions["healthy_threshold"],
									Optional:    true,
									Computed:    true,
								},
								"http_health_checks": schema.SingleNestedAttribute{
									Description: descriptions["http_health_checks"],
									Optional:    true,
									Attributes: map[string]schema.Attribute{
										"path": schema.StringAttribute{
											Description: descriptions["http_health_checks.path"],
											Required:    true,
											Validators: []validator.String{
												stringvalidator.LengthBetween(1, 253),
											},
										},
										"ok_status": schema.SetAttribute{
											Description: descriptions["http_health_checks.ok_status"],
											Required:    true,
											ElementType: types.StringType,
											Validators: []validator.Set{
												setvalidator.SizeBetween(1, 100),
												setvalidator.ValueStringsAre(
													stringvalidator.RegexMatches(
														regexp.MustCompile(`^2\d{2}$`),
														"must be a valid HTTP status code between 200 and 299",
													),
												),
											},
										},
										"tls": schema.SingleNestedAttribute{
											Description: descriptions["tls"],
											Optional:    true,
											Attributes: map[string]schema.Attribute{
												"enabled": schema.BoolAttribute{
													Description: descriptions["tls.enabled"],
													Optional:    true,
													Computed:    true,
													Default:     booldefault.StaticBool(false),
												},
												"skip_certificate_validation": schema.BoolAttribute{
													Description: descriptions["tls.skip_certificate_validation"],
													Optional:    true,
													Computed:    true,
													Default:     booldefault.StaticBool(false),
												},
												"custom_ca": schema.StringAttribute{
													Description: descriptions["tls.custom_ca"],
													Optional:    true,
													Validators: []validator.String{
														stringvalidator.LengthBetween(1, 8192),
													},
												},
											},
										},
									},
								},
								"interval": schema.StringAttribute{
									Description: descriptions["interval"],
									Optional:    true,
									Computed:    true,
								},
								"interval_jitter": schema.StringAttribute{
									Description: descriptions["interval_jitter"],
									Optional:    true,
									Computed:    true,
								},
								"timeout": schema.StringAttribute{
									Description: descriptions["timeout"],
									Optional:    true,
									Computed:    true,
								},
								"unhealthy_threshold": schema.Int32Attribute{
									Description: descriptions["unhealthy_threshold"],
									Optional:    true,
									Computed:    true,
								},
							},
						},
						"name": schema.StringAttribute{
							Description: descriptions["target_pools.name"],
							Required:    true,
						},
						"target_port": schema.Int32Attribute{
							Description: descriptions["target_port"],
							Required:    true,
						},
						"session_persistence": schema.SingleNestedAttribute{
							Description: descriptions["session_persistence"],
							Optional:    true,
							Computed:    true,
							Attributes: map[string]schema.Attribute{
								"use_source_ip_address": schema.BoolAttribute{
									Description: descriptions["use_source_ip_address"],
									Optional:    true,
									Computed:    true,
									Default:     booldefault.StaticBool(false),
								},
							},
						},
						"targets": schema.ListNestedAttribute{
							Description: descriptions["targets"],
							Required:    true,
							Validators: []validator.List{
								listvalidator.SizeBetween(1, 1000),
							},
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"display_name": schema.StringAttribute{
										Description: descriptions["targets.display_name"],
										Required:    true,
									},
									"ip": schema.StringAttribute{
										Description: descriptions["ip"],
										Required:    true,
									},
								},
							},
						},
					},
				},
			},
			"region": schema.StringAttribute{
				Optional: true,
				// must be computed to allow for storing the override value from the provider
				Computed:    true,
				Description: descriptions["region"],
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"security_group_id": schema.StringAttribute{
				Description: descriptions["security_group_id"],
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"load_balancer_security_group_id": schema.StringAttribute{
				Description: descriptions["load_balancer_security_group_id"],
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"version": schema.StringAttribute{
				Description: descriptions["version"],
				Computed:    true,
			},
		},
	}
}

// Create creates the resource and sets the initial Terraform state.
func (r *loadBalancerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) { // nolint:gocritic // function signature required by Terraform
	// Retrieve values from plan
	var model Model

	diags := req.Plan.Get(ctx, &model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx = core.InitProviderContext(ctx)

	projectId := model.ProjectId.ValueString()
	region := model.Region.ValueString()
	ctx = tflog.SetField(ctx, "project_id", projectId)
	ctx = tflog.SetField(ctx, "region", region)

	// Generate API request body from model
	payload, err := toCreatePayload(ctx, &model)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error creating load balancer", fmt.Sprintf("Creating API payload: %v", err))
		return
	}

	// Create a new load balancer
	createResp, err := r.client.CreateLoadBalancer(ctx, projectId, region).CreateLoadBalancerPayload(*payload).XRequestID(uuid.NewString()).Execute()
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error creating load balancer", fmt.Sprintf("Calling API: %v", err))
		return
	}

	ctx = core.LogResponse(ctx)

	if createResp.Name == nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error creating load balancer", "Got empty load balancer name")
		return
	}

	// Write id attributes to state before polling via the wait handler - just in case anything goes wrong during the wait handler
	ctx = utils.SetAndLogStateFields(ctx, &resp.Diagnostics, &resp.State, map[string]any{
		"project_id": projectId,
		"region":     region,
		"name":       *createResp.Name,
	})
	if resp.Diagnostics.HasError() {
		return
	}

	waitResp, err := wait.CreateLoadBalancerWaitHandler(ctx, r.client, projectId, region, *createResp.Name).SetTimeout(90 * time.Minute).WaitWithContext(ctx)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error creating load balancer", fmt.Sprintf("Load balancer creation waiting: %v", err))
		return
	}

	// Map response body to schema
	err = mapFields(ctx, waitResp, &model, region)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error creating load balancer", fmt.Sprintf("Processing API payload: %v", err))
		return
	}

	// Set state to fully populated data
	diags = resp.State.Set(ctx, model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "Load balancer created")
}

// Read refreshes the Terraform state with the latest data.
func (r *loadBalancerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) { // nolint:gocritic // function signature required by Terraform
	var model Model

	diags := req.State.Get(ctx, &model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx = core.InitProviderContext(ctx)

	projectId := model.ProjectId.ValueString()
	name := model.Name.ValueString()
	region := r.providerData.GetRegionWithOverride(model.Region)

	ctx = tflog.SetField(ctx, "project_id", projectId)
	ctx = tflog.SetField(ctx, "name", name)
	ctx = tflog.SetField(ctx, "region", region)

	lbResp, err := r.client.GetLoadBalancer(ctx, projectId, region, name).Execute()
	if err != nil {
		var oapiErr *oapierror.GenericOpenAPIError
		if errors.As(err, &oapiErr) && oapiErr.StatusCode == http.StatusNotFound {
			resp.State.RemoveResource(ctx)
			return
		}

		core.LogAndAddError(ctx, &resp.Diagnostics, "Error reading load balancer", fmt.Sprintf("Calling API: %v", err))

		return
	}

	ctx = core.LogResponse(ctx)

	// Map response body to schema
	err = mapFields(ctx, lbResp, &model, region)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error reading load balancer", fmt.Sprintf("Processing API payload: %v", err))
		return
	}

	// Set refreshed state
	diags = resp.State.Set(ctx, model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "Load balancer read")
}

// Update updates the resource and sets the updated Terraform state on success.
func (r *loadBalancerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) { // nolint:gocritic // function signature required by Terraform
	// Retrieve values from plan
	var model Model

	diags := req.Plan.Get(ctx, &model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Get version from state. It's not included in the plan because it's a computed attribute
	var stateVersion types.String
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("version"), &stateVersion)...)
	if resp.Diagnostics.HasError() {
		return
	}

	model.Version = stateVersion

	ctx = core.InitProviderContext(ctx)

	projectId := model.ProjectId.ValueString()
	name := model.Name.ValueString()
	region := model.Region.ValueString()
	ctx = tflog.SetField(ctx, "project_id", projectId)
	ctx = tflog.SetField(ctx, "name", name)
	ctx = tflog.SetField(ctx, "region", region)

	// Generate API request body from model
	payload, err := toUpdatePayload(ctx, &model)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error updating load balancer", fmt.Sprintf("Creating API payload: %v", err))
		return
	}

	loadBalancer, err := r.client.UpdateLoadBalancer(ctx, projectId, region, name).UpdateLoadBalancerPayload(*payload).Execute()
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error updating load balancer", fmt.Sprintf("Calling API: %v", utils.PrettyApiErr(ctx, &resp.Diagnostics, err)))
		return
	}

	ctx = core.LogResponse(ctx)

	// Map response body to schema
	err = mapFields(ctx, loadBalancer, &model, region)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error creating load balancer", fmt.Sprintf("Processing API payload: %v", err))
		return
	}

	// Set state to fully populated data
	diags = resp.State.Set(ctx, model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "Load balancer updated")
}

// Delete deletes the resource and removes the Terraform state on success.
func (r *loadBalancerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) { // nolint:gocritic // function signature required by Terraform
	var model Model

	diags := req.State.Get(ctx, &model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx = core.InitProviderContext(ctx)

	projectId := model.ProjectId.ValueString()
	name := model.Name.ValueString()
	region := model.Region.ValueString()
	ctx = tflog.SetField(ctx, "project_id", projectId)
	ctx = tflog.SetField(ctx, "name", name)
	ctx = tflog.SetField(ctx, "region", region)

	// Delete load balancer
	_, err := r.client.DeleteLoadBalancer(ctx, projectId, region, name).Execute()
	if err != nil {
		var oapiErr *oapierror.GenericOpenAPIError
		if errors.As(err, &oapiErr) && oapiErr.StatusCode == http.StatusNotFound {
			resp.State.RemoveResource(ctx)
			return
		}

		core.LogAndAddError(ctx, &resp.Diagnostics, "Error deleting load balancer", fmt.Sprintf("Calling API: %v", err))

		return
	}

	ctx = core.LogResponse(ctx)

	_, err = wait.DeleteLoadBalancerWaitHandler(ctx, r.client, projectId, region, name).WaitWithContext(ctx)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error deleting load balancer", fmt.Sprintf("Load balancer deleting waiting: %v", err))
		return
	}

	tflog.Info(ctx, "Load balancer deleted")
}

// ImportState imports a resource into the Terraform state on success.
// The expected format of the resource import identifier is: project_id,name
func (r *loadBalancerResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	idParts := strings.Split(req.ID, core.Separator)

	if len(idParts) != 3 || idParts[0] == "" || idParts[1] == "" || idParts[2] == "" {
		core.LogAndAddError(ctx, &resp.Diagnostics,
			"Error importing load balancer",
			fmt.Sprintf("Expected import identifier with format: [project_id],[region],[name]  Got: %q", req.ID),
		)

		return
	}

	ctx = utils.SetAndLogStateFields(ctx, &resp.Diagnostics, &resp.State, map[string]any{
		"project_id": idParts[0],
		"region":     idParts[1],
		"name":       idParts[2],
	})
	tflog.Info(ctx, "Load balancer state imported")
}

// toCreatePayload and all other toX functions in this file turn a Terraform load balancer model into a createLoadBalancerPayload to be used with the load balancer API.
func toCreatePayload(ctx context.Context, model *Model) (*loadbalancer.CreateLoadBalancerPayload, error) {
	if model == nil {
		return nil, fmt.Errorf("nil model")
	}

	labelsPayload, err := toLabelPayload(ctx, model)
	if err != nil {
		return nil, fmt.Errorf("converting labels: %w", err)
	}

	listenersPayload, err := toListenersPayload(ctx, model)
	if err != nil {
		return nil, fmt.Errorf("converting listeners: %w", err)
	}

	networksPayload, err := toNetworksPayload(ctx, model)
	if err != nil {
		return nil, fmt.Errorf("converting networks: %w", err)
	}

	optionsPayload, err := toOptionsPayload(ctx, model)
	if err != nil {
		return nil, fmt.Errorf("converting options: %w", err)
	}

	targetPoolsPayload, err := toTargetPoolsPayload(ctx, model)
	if err != nil {
		return nil, fmt.Errorf("converting target_pools: %w", err)
	}

	externalAddress, err := toExternalAddress(ctx, model)
	if err != nil {
		return nil, fmt.Errorf("converting external_address: %w", err)
	}

	return &loadbalancer.CreateLoadBalancerPayload{
		ExternalAddress:                      externalAddress,
		DisableTargetSecurityGroupAssignment: conversion.BoolValueToPointer(model.DisableSecurityGroupAssignment),
		Labels:                               labelsPayload,
		Listeners:                            listenersPayload,
		Name:                                 conversion.StringValueToPointer(model.Name),
		PlanId:                               conversion.StringValueToPointer(model.PlanId),
		Networks:                             networksPayload,
		Options:                              optionsPayload,
		TargetPools:                          targetPoolsPayload,
	}, nil
}

func toUpdatePayload(ctx context.Context, model *Model) (*loadbalancer.UpdateLoadBalancerPayload, error) {
	if model == nil {
		return nil, fmt.Errorf("nil model")
	}

	labelsPayload, err := toLabelPayload(ctx, model)
	if err != nil {
		return nil, fmt.Errorf("converting labels: %w", err)
	}

	listenersPayload, err := toListenersPayload(ctx, model)
	if err != nil {
		return nil, fmt.Errorf("converting listeners: %w", err)
	}

	networksPayload, err := toNetworksPayload(ctx, model)
	if err != nil {
		return nil, fmt.Errorf("converting networks: %w", err)
	}

	optionsPayload, err := toOptionsPayload(ctx, model)
	if err != nil {
		return nil, fmt.Errorf("converting options: %w", err)
	}

	targetPoolsPayload, err := toTargetPoolsPayload(ctx, model)
	if err != nil {
		return nil, fmt.Errorf("converting target_pools: %w", err)
	}

	externalAddress, err := toExternalAddress(ctx, model)
	if err != nil {
		return nil, fmt.Errorf("converting external_address: %w", err)
	}

	return &loadbalancer.UpdateLoadBalancerPayload{
		Labels:      labelsPayload,
		Listeners:   listenersPayload,
		PlanId:      conversion.StringValueToPointer(model.PlanId),
		Options:     optionsPayload,
		TargetPools: targetPoolsPayload,
		Version:     conversion.StringValueToPointer(model.Version),
		// Not updatable but must be present
		Name:                                 conversion.StringValueToPointer(model.Name),
		ExternalAddress:                      externalAddress,
		DisableTargetSecurityGroupAssignment: conversion.BoolValueToPointer(model.DisableSecurityGroupAssignment),
		Networks:                             networksPayload,
	}, nil
}

func toLabelPayload(ctx context.Context, model *Model) (*map[string]string, error) { //nolint:gocritic // pointer to map required by SDK
	if utils.IsUndefined(model.Labels) {
		return nil, nil
	}

	var payload map[string]string

	diags := model.Labels.ElementsAs(ctx, &payload, false)
	if diags.HasError() {
		return nil, fmt.Errorf("converting labels: %w", core.DiagsToError(diags))
	}

	return &payload, nil
}

// toExternalAddress omits external_address when ephemeral_address or private_network_only is true,
// since during updates the computed ephemeral IP is present in state.
func toExternalAddress(ctx context.Context, m *Model) (*string, error) {
	if utils.IsUndefined(m.Options) {
		return conversion.StringValueToPointer(m.ExternalAddress), nil
	}

	o := &options{}

	diags := m.Options.As(ctx, o, basetypes.ObjectAsOptions{})
	if diags.HasError() {
		return nil, fmt.Errorf("converting options: %w", core.DiagsToError(diags))
	}

	ephemeral := !utils.IsUndefined(o.EphemeralAddress) && o.EphemeralAddress.ValueBool()
	privateOnly := !utils.IsUndefined(o.PrivateNetworkOnly) && o.PrivateNetworkOnly.ValueBool()

	if ephemeral && privateOnly {
		return nil, fmt.Errorf("ephemeral_address and private_network_only cannot both be true")
	}

	if ephemeral || privateOnly {
		return nil, nil
	}

	return conversion.StringValueToPointer(m.ExternalAddress), nil
}

func toListenersPayload(ctx context.Context, model *Model) ([]loadbalancer.Listener, error) {
	if utils.IsUndefined(model.Listeners) {
		return nil, nil
	}

	listenersModel := []listener{}

	diags := model.Listeners.ElementsAs(ctx, &listenersModel, false)
	if diags.HasError() {
		return nil, core.DiagsToError(diags)
	}

	if len(listenersModel) == 0 {
		return nil, nil
	}

	payload := []loadbalancer.Listener{}
	for i := range listenersModel {
		listenerModel := listenersModel[i]

		serverNameIndicatorsPayload, err := toServerNameIndicatorsPayload(ctx, &listenerModel)
		if err != nil {
			return nil, fmt.Errorf("converting index %d: converting server_name_indicator: %w", i, err)
		}

		tcp, err := toTCP(ctx, &listenerModel)
		if err != nil {
			return nil, fmt.Errorf("converting index %d: converting tcp: %w", i, err)
		}

		udp, err := toUDP(ctx, &listenerModel)
		if err != nil {
			return nil, fmt.Errorf("converting index %d: converting udp: %w", i, err)
		}

		payload = append(payload, loadbalancer.Listener{
			DisplayName:          conversion.StringValueToPointer(listenerModel.DisplayName),
			Port:                 conversion.Int32ValueToPointer(listenerModel.Port),
			Protocol:             conversion.StringValueToEnumPointer[loadbalancer.ListenerProtocol](listenerModel.Protocol),
			ServerNameIndicators: serverNameIndicatorsPayload,
			TargetPool:           conversion.StringValueToPointer(listenerModel.TargetPool),
			Tcp:                  tcp,
			Udp:                  udp,
		})
	}

	return payload, nil
}

func toServerNameIndicatorsPayload(ctx context.Context, l *listener) ([]loadbalancer.ServerNameIndicator, error) {
	if utils.IsUndefined(l.ServerNameIndicators) {
		return nil, nil
	}

	serverNameIndicatorsModel := []serverNameIndicator{}

	diags := l.ServerNameIndicators.ElementsAs(ctx, &serverNameIndicatorsModel, false)
	if diags.HasError() {
		return nil, core.DiagsToError(diags)
	}

	payload := []loadbalancer.ServerNameIndicator{}
	for i := range serverNameIndicatorsModel {
		indicatorModel := serverNameIndicatorsModel[i]
		payload = append(payload, loadbalancer.ServerNameIndicator{
			Name: conversion.StringValueToPointer(indicatorModel.Name),
		})
	}

	return payload, nil
}

func toTCP(ctx context.Context, listener *listener) (*loadbalancer.OptionsTCP, error) {
	if utils.IsUndefined(listener.TCP) {
		return nil, nil
	}

	tcp := tcp{}

	diags := listener.TCP.As(ctx, &tcp, basetypes.ObjectAsOptions{})
	if diags.HasError() {
		return nil, core.DiagsToError(diags)
	}

	if utils.IsUndefined(tcp.IdleTimeout) {
		return nil, nil
	}

	return &loadbalancer.OptionsTCP{
		IdleTimeout: tcp.IdleTimeout.ValueStringPointer(),
	}, nil
}

func toUDP(ctx context.Context, listener *listener) (*loadbalancer.OptionsUDP, error) {
	if utils.IsUndefined(listener.UDP) {
		return nil, nil
	}

	udp := udp{}

	diags := listener.UDP.As(ctx, &udp, basetypes.ObjectAsOptions{})
	if diags.HasError() {
		return nil, core.DiagsToError(diags)
	}

	if utils.IsUndefined(udp.IdleTimeout) {
		return nil, nil
	}

	return &loadbalancer.OptionsUDP{
		IdleTimeout: udp.IdleTimeout.ValueStringPointer(),
	}, nil
}

func toNetworksPayload(ctx context.Context, model *Model) ([]loadbalancer.Network, error) {
	if utils.IsUndefined(model.Networks) {
		return nil, nil
	}

	networksModel := []network{}

	diags := model.Networks.ElementsAs(ctx, &networksModel, false)
	if diags.HasError() {
		return nil, core.DiagsToError(diags)
	}

	if len(networksModel) == 0 {
		return nil, nil
	}

	payload := []loadbalancer.Network{}
	for i := range networksModel {
		networkModel := networksModel[i]
		payload = append(payload, loadbalancer.Network{
			NetworkId: conversion.StringValueToPointer(networkModel.NetworkId),
			Role:      conversion.StringValueToEnumPointer[loadbalancer.NetworkRole](networkModel.Role),
		})
	}

	return payload, nil
}

func toOptionsPayload(ctx context.Context, model *Model) (*loadbalancer.LoadBalancerOptions, error) {
	if utils.IsUndefined(model.Options) {
		return &loadbalancer.LoadBalancerOptions{
			AccessControl: &loadbalancer.LoadbalancerOptionAccessControl{},
			Observability: &loadbalancer.LoadbalancerOptionObservability{},
		}, nil
	}

	optionsModel := options{}

	diags := model.Options.As(ctx, &optionsModel, basetypes.ObjectAsOptions{})
	if diags.HasError() {
		return nil, core.DiagsToError(diags)
	}

	accessControlPayload := &loadbalancer.LoadbalancerOptionAccessControl{}
	if !utils.IsUndefined(optionsModel.ACL) {
		var aclModel []types.String

		diags := optionsModel.ACL.ElementsAs(ctx, &aclModel, false)
		if diags.HasError() {
			return nil, fmt.Errorf("converting acl: %w", core.DiagsToError(diags))
		}

		allowedRanges := make([]string, 0, len(aclModel))
		for _, val := range aclModel {
			if utils.IsUndefined(val) {
				continue
			}

			allowedRanges = append(allowedRanges, val.ValueString())
		}

		accessControlPayload.AllowedSourceRanges = allowedRanges
	}

	var observabilityPayload *loadbalancer.LoadbalancerOptionObservability
	if !utils.IsUndefined(optionsModel.Observability) {
		observabilityModel := observability{}
		observabilityPayload = &loadbalancer.LoadbalancerOptionObservability{}

		diags := optionsModel.Observability.As(ctx, &observabilityModel, basetypes.ObjectAsOptions{})
		if diags.HasError() {
			return nil, fmt.Errorf("converting observability: %w", core.DiagsToError(diags))
		}

		// observability logs
		observabilityLogsModel := observabilityOption{}

		diags = observabilityModel.Logs.As(ctx, &observabilityLogsModel, basetypes.ObjectAsOptions{})
		if diags.HasError() {
			return nil, fmt.Errorf("converting observability logs: %w", core.DiagsToError(diags))
		}

		observabilityPayload.Logs = &loadbalancer.LoadbalancerOptionLogs{
			CredentialsRef: observabilityLogsModel.CredentialsRef.ValueStringPointer(),
			PushUrl:        observabilityLogsModel.PushUrl.ValueStringPointer(),
		}

		// observability metrics
		observabilityMetricsModel := observabilityOption{}

		diags = observabilityModel.Metrics.As(ctx, &observabilityMetricsModel, basetypes.ObjectAsOptions{})
		if diags.HasError() {
			return nil, fmt.Errorf("converting observability metrics: %w", core.DiagsToError(diags))
		}

		observabilityPayload.Metrics = &loadbalancer.LoadbalancerOptionMetrics{
			CredentialsRef: observabilityMetricsModel.CredentialsRef.ValueStringPointer(),
			PushUrl:        observabilityMetricsModel.PushUrl.ValueStringPointer(),
		}
	}

	payload := loadbalancer.LoadBalancerOptions{
		AccessControl:      accessControlPayload,
		AccessLogs:         conversion.BoolValueToPointer(optionsModel.AccessLogs),
		EphemeralAddress:   conversion.BoolValueToPointer(optionsModel.EphemeralAddress),
		Observability:      observabilityPayload,
		PrivateNetworkOnly: conversion.BoolValueToPointer(optionsModel.PrivateNetworkOnly),
	}

	return &payload, nil
}

func toTargetPoolsPayload(ctx context.Context, model *Model) ([]loadbalancer.TargetPool, error) {
	if utils.IsUndefined(model.TargetPools) {
		return nil, nil
	}

	targetPoolsModel := []targetPool{}

	diags := model.TargetPools.ElementsAs(ctx, &targetPoolsModel, false)
	if diags.HasError() {
		return nil, core.DiagsToError(diags)
	}

	if len(targetPoolsModel) == 0 {
		return nil, nil
	}

	payload := []loadbalancer.TargetPool{}
	for i := range targetPoolsModel {
		targetPoolModel := targetPoolsModel[i]

		activeHealthCheckPayload, err := toActiveHealthCheckPayload(ctx, &targetPoolModel)
		if err != nil {
			return nil, fmt.Errorf("converting index %d: converting active_health_check: %w", i, err)
		}

		sessionPersistencePayload, err := toSessionPersistencePayload(ctx, &targetPoolModel)
		if err != nil {
			return nil, fmt.Errorf("converting index %d: converting session_persistence: %w", i, err)
		}

		targetsPayload, err := toTargetsPayload(ctx, &targetPoolModel)
		if err != nil {
			return nil, fmt.Errorf("converting index %d: converting targets: %w", i, err)
		}

		payload = append(payload, loadbalancer.TargetPool{
			ActiveHealthCheck:  activeHealthCheckPayload,
			Name:               conversion.StringValueToPointer(targetPoolModel.Name),
			SessionPersistence: sessionPersistencePayload,
			TargetPort:         conversion.Int32ValueToPointer(targetPoolModel.TargetPort),
			Targets:            targetsPayload,
		})
	}

	return payload, nil
}

func toSessionPersistencePayload(ctx context.Context, tp *targetPool) (*loadbalancer.SessionPersistence, error) {
	if utils.IsUndefined(tp.SessionPersistence) {
		return nil, nil
	}

	sessionPersistenceModel := sessionPersistence{}

	diags := tp.SessionPersistence.As(ctx, &sessionPersistenceModel, basetypes.ObjectAsOptions{})
	if diags.HasError() {
		return nil, core.DiagsToError(diags)
	}

	return &loadbalancer.SessionPersistence{
		UseSourceIpAddress: conversion.BoolValueToPointer(sessionPersistenceModel.UseSourceIPAddress),
	}, nil
}

func toActiveHealthCheckPayload(ctx context.Context, tp *targetPool) (*loadbalancer.ActiveHealthCheck, error) {
	if utils.IsUndefined(tp.ActiveHealthCheck) {
		return nil, nil
	}

	activeHealthCheckModel := activeHealthCheck{}

	diags := tp.ActiveHealthCheck.As(ctx, &activeHealthCheckModel, basetypes.ObjectAsOptions{})
	if diags.HasError() {
		return nil, fmt.Errorf("converting active health check: %w", core.DiagsToError(diags))
	}

	httpHealthChecksPayload, err := toHttpHealthChecksPayload(ctx, &activeHealthCheckModel)
	if err != nil {
		return nil, fmt.Errorf("converting http health checks: %w", err)
	}

	return &loadbalancer.ActiveHealthCheck{
		AltPort:            conversion.Int32ValueToPointer(activeHealthCheckModel.AltPort),
		HealthyThreshold:   conversion.Int32ValueToPointer(activeHealthCheckModel.HealthyThreshold),
		HttpHealthChecks:   httpHealthChecksPayload,
		Interval:           conversion.StringValueToPointer(activeHealthCheckModel.Interval),
		IntervalJitter:     conversion.StringValueToPointer(activeHealthCheckModel.IntervalJitter),
		Timeout:            conversion.StringValueToPointer(activeHealthCheckModel.Timeout),
		UnhealthyThreshold: conversion.Int32ValueToPointer(activeHealthCheckModel.UnhealthyThreshold),
	}, nil
}

func toHttpHealthChecksPayload(ctx context.Context, check *activeHealthCheck) (*loadbalancer.HttpHealthChecks, error) {
	if utils.IsUndefined(check.HttpHealthChecks) {
		return nil, nil
	}

	httpHealthChecksModel := httpHealthChecks{}

	diags := check.HttpHealthChecks.As(ctx, &httpHealthChecksModel, basetypes.ObjectAsOptions{})
	if diags.HasError() {
		return nil, fmt.Errorf("converting http health checks: %w", core.DiagsToError(diags))
	}

	var okStatuses []string
	if !utils.IsUndefined(httpHealthChecksModel.OkStatus) {
		diags = httpHealthChecksModel.OkStatus.ElementsAs(ctx, &okStatuses, false)
		if diags.HasError() {
			return nil, fmt.Errorf("converting ok_status: %w", core.DiagsToError(diags))
		}
	}

	tlsPayload, err := toTlsConfigPayload(ctx, &httpHealthChecksModel)
	if err != nil {
		return nil, fmt.Errorf("converting tls config: %w", err)
	}

	return &loadbalancer.HttpHealthChecks{
		OkStatuses: okStatuses,
		Path:       conversion.StringValueToPointer(httpHealthChecksModel.Path),
		Tls:        tlsPayload,
	}, nil
}

func toTlsConfigPayload(ctx context.Context, hhc *httpHealthChecks) (*loadbalancer.TlsConfig, error) {
	if utils.IsUndefined(hhc.Tls) {
		return nil, nil
	}

	tlsConfigModel := tlsConfig{}

	diags := hhc.Tls.As(ctx, &tlsConfigModel, basetypes.ObjectAsOptions{})
	if diags.HasError() {
		return nil, fmt.Errorf("converting tls config: %w", core.DiagsToError(diags))
	}

	payload := loadbalancer.TlsConfig{
		Enabled:                   conversion.BoolValueToPointer(tlsConfigModel.Enabled),
		SkipCertificateValidation: conversion.BoolValueToPointer(tlsConfigModel.SkipCertValidation),
	}

	if !utils.IsUndefined(tlsConfigModel.CustomCA) {
		customCa := base64.StdEncoding.EncodeToString([]byte(tlsConfigModel.CustomCA.ValueString()))
		payload.CustomCa = &customCa
	}

	return &payload, nil
}

func toTargetsPayload(ctx context.Context, tp *targetPool) ([]loadbalancer.Target, error) {
	if utils.IsUndefined(tp.Targets) {
		return nil, nil
	}

	targetsModel := []target{}

	diags := tp.Targets.ElementsAs(ctx, &targetsModel, false)
	if diags.HasError() {
		return nil, fmt.Errorf("converting Targets list: %w", core.DiagsToError(diags))
	}

	if len(targetsModel) == 0 {
		return nil, nil
	}

	payload := []loadbalancer.Target{}
	for i := range targetsModel {
		targetModel := targetsModel[i]
		payload = append(payload, loadbalancer.Target{
			DisplayName: conversion.StringValueToPointer(targetModel.DisplayName),
			Ip:          conversion.StringValueToPointer(targetModel.Ip),
		})
	}

	return payload, nil
}

// mapFields and all other map functions in this file translate an API resource into a Terraform model.
func mapFields(ctx context.Context, lb *loadbalancer.LoadBalancer, m *Model, region string) error {
	if lb == nil {
		return fmt.Errorf("response input is nil")
	}

	if m == nil {
		return fmt.Errorf("model input is nil")
	}

	var name string
	if m.Name.ValueString() != "" {
		name = m.Name.ValueString()
	} else if lb.Name != nil {
		name = *lb.Name
	} else {
		return fmt.Errorf("name not present")
	}

	m.Region = types.StringValue(region)
	m.Name = types.StringValue(name)
	m.Id = utils.BuildInternalTerraformId(m.ProjectId.ValueString(), m.Region.ValueString(), name)

	m.PlanId = types.StringPointerValue(lb.PlanId)
	m.ExternalAddress = types.StringPointerValue(lb.ExternalAddress)
	m.PrivateAddress = types.StringPointerValue(lb.PrivateAddress)
	m.DisableSecurityGroupAssignment = types.BoolPointerValue(lb.DisableTargetSecurityGroupAssignment)
	m.Status = types.StringPointerValue((*string)(lb.Status))
	m.Version = types.StringPointerValue(lb.Version)

	if lb.TargetSecurityGroup != nil {
		m.SecurityGroupId = types.StringPointerValue(lb.TargetSecurityGroup.Id)
	} else {
		m.SecurityGroupId = types.StringNull()
	}

	if lb.LoadBalancerSecurityGroup != nil {
		m.LoadBalancerSecurityGroupId = types.StringPointerValue(lb.LoadBalancerSecurityGroup.Id)
	} else {
		m.LoadBalancerSecurityGroupId = types.StringNull()
	}

	err := mapErrors(lb, m)
	if err != nil {
		return fmt.Errorf("mapping errors: %w", err)
	}

	err = mapLabels(lb, m)
	if err != nil {
		return fmt.Errorf("mapping labels: %w", err)
	}

	err = mapListeners(lb, m)
	if err != nil {
		return fmt.Errorf("mapping listeners: %w", err)
	}

	err = mapNetworks(lb, m)
	if err != nil {
		return fmt.Errorf("mapping network: %w", err)
	}

	err = mapOptions(ctx, lb, m)
	if err != nil {
		return fmt.Errorf("mapping options: %w", err)
	}

	err = mapTargetPools(ctx, lb, m)
	if err != nil {
		return fmt.Errorf("mapping target pools: %w", err)
	}

	return nil
}

func mapErrors(loadBalancerResp *loadbalancer.LoadBalancer, m *Model) error {
	if loadBalancerResp.Errors == nil {
		m.Errors = types.SetNull(types.ObjectType{AttrTypes: errorsTypes})
		return nil
	}

	errorsList := []attr.Value{}
	for i, errorResp := range loadBalancerResp.Errors {
		errorMap := map[string]attr.Value{
			"description": types.StringPointerValue(errorResp.Description),
			"type":        types.StringPointerValue((*string)(errorResp.Type)),
		}

		errorTF, diags := types.ObjectValue(errorsTypes, errorMap)
		if diags.HasError() {
			return fmt.Errorf("mapping index %d: %w", i, core.DiagsToError(diags))
		}

		errorsList = append(errorsList, errorTF)
	}

	errorsTF, diags := types.SetValue(
		types.ObjectType{AttrTypes: errorsTypes},
		errorsList,
	)
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	m.Errors = errorsTF

	return nil
}

func mapLabels(loadBalancerResp *loadbalancer.LoadBalancer, m *Model) error {
	if loadBalancerResp.Labels == nil {
		m.Labels = types.MapNull(types.StringType)
		return nil
	}

	labelsMap := map[string]attr.Value{}
	for key, value := range *loadBalancerResp.Labels {
		labelsMap[key] = types.StringValue(value)
	}

	labelsTF, diags := types.MapValue(
		types.StringType,
		labelsMap,
	)
	if diags.HasError() {
		return fmt.Errorf("mapping labels: %w", core.DiagsToError(diags))
	}

	m.Labels = labelsTF

	return nil
}

func mapListeners(loadBalancerResp *loadbalancer.LoadBalancer, m *Model) error {
	if loadBalancerResp.Listeners == nil {
		m.Listeners = types.ListNull(types.ObjectType{AttrTypes: listenerTypes})
		return nil
	}

	listenersList := []attr.Value{}
	for i, listenerResp := range loadBalancerResp.Listeners {
		listenerMap := map[string]attr.Value{
			"display_name": types.StringPointerValue(listenerResp.DisplayName),
			"port":         types.Int32PointerValue(listenerResp.Port),
			"protocol":     types.StringPointerValue((*string)(listenerResp.Protocol)),
			"target_pool":  types.StringPointerValue(listenerResp.TargetPool),
		}

		err := mapServerNameIndicators(listenerResp.ServerNameIndicators, listenerMap)
		if err != nil {
			return fmt.Errorf("mapping index %d, field serverNameIndicators: %w", i, err)
		}

		err = mapTCP(listenerResp.Tcp, listenerMap)
		if err != nil {
			return fmt.Errorf("mapping index %d, field tcp: %w", i, err)
		}

		err = mapUDP(listenerResp.Udp, listenerMap)
		if err != nil {
			return fmt.Errorf("mapping index %d, field udp: %w", i, err)
		}

		listenerTF, diags := types.ObjectValue(listenerTypes, listenerMap)
		if diags.HasError() {
			return fmt.Errorf("mapping index %d: %w", i, core.DiagsToError(diags))
		}

		listenersList = append(listenersList, listenerTF)
	}

	listenersTF, diags := types.ListValue(
		types.ObjectType{AttrTypes: listenerTypes},
		listenersList,
	)
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	m.Listeners = listenersTF

	return nil
}

func mapServerNameIndicators(serverNameIndicatorsResp []loadbalancer.ServerNameIndicator, l map[string]attr.Value) error {
	if serverNameIndicatorsResp == nil {
		l["server_name_indicators"] = types.ListNull(types.ObjectType{AttrTypes: serverNameIndicatorTypes})
		return nil
	}

	serverNameIndicatorsList := []attr.Value{}
	for i, serverNameIndicatorResp := range serverNameIndicatorsResp {
		serverNameIndicatorMap := map[string]attr.Value{
			"name": types.StringPointerValue(serverNameIndicatorResp.Name),
		}

		serverNameIndicatorTF, diags := types.ObjectValue(serverNameIndicatorTypes, serverNameIndicatorMap)
		if diags.HasError() {
			return fmt.Errorf("mapping index %d: %w", i, core.DiagsToError(diags))
		}

		serverNameIndicatorsList = append(serverNameIndicatorsList, serverNameIndicatorTF)
	}

	serverNameIndicatorsTF, diags := types.ListValue(
		types.ObjectType{AttrTypes: serverNameIndicatorTypes},
		serverNameIndicatorsList,
	)
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	l["server_name_indicators"] = serverNameIndicatorsTF

	return nil
}

func mapTCP(tcp *loadbalancer.OptionsTCP, listener map[string]attr.Value) error {
	if tcp == nil || tcp.IdleTimeout == nil || *tcp.IdleTimeout == "" {
		listener["tcp"] = types.ObjectNull(tcpTypes)
		return nil
	}

	tcpAttr, diags := types.ObjectValue(tcpTypes, map[string]attr.Value{
		"idle_timeout": types.StringValue(*tcp.IdleTimeout),
	})
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	listener["tcp"] = tcpAttr

	return nil
}

func mapUDP(udp *loadbalancer.OptionsUDP, listener map[string]attr.Value) error {
	if udp == nil || udp.IdleTimeout == nil || *udp.IdleTimeout == "" {
		listener["udp"] = types.ObjectNull(udpTypes)
		return nil
	}

	udpAttr, diags := types.ObjectValue(udpTypes, map[string]attr.Value{
		"idle_timeout": types.StringValue(*udp.IdleTimeout),
	})
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	listener["udp"] = udpAttr

	return nil
}

func mapNetworks(loadBalancerResp *loadbalancer.LoadBalancer, m *Model) error {
	if loadBalancerResp.Networks == nil {
		m.Networks = types.ListNull(types.ObjectType{AttrTypes: networkTypes})
		return nil
	}

	networksList := []attr.Value{}
	for i, networkResp := range loadBalancerResp.Networks {
		networkMap := map[string]attr.Value{
			"network_id": types.StringPointerValue(networkResp.NetworkId),
			"role":       types.StringPointerValue((*string)(networkResp.Role)),
		}

		networkTF, diags := types.ObjectValue(networkTypes, networkMap)
		if diags.HasError() {
			return fmt.Errorf("mapping index %d: %w", i, core.DiagsToError(diags))
		}

		networksList = append(networksList, networkTF)
	}

	networksTF, diags := types.ListValue(
		types.ObjectType{AttrTypes: networkTypes},
		networksList,
	)
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	m.Networks = networksTF

	return nil
}

func mapOptions(ctx context.Context, loadBalancerResp *loadbalancer.LoadBalancer, m *Model) error {
	if loadBalancerResp.Options == nil {
		m.Options = types.ObjectNull(optionsTypes)
		return nil
	}

	accessLogsTF := types.BoolPointerValue(loadBalancerResp.Options.AccessLogs)
	ephemeralAddressTF := types.BoolPointerValue(loadBalancerResp.Options.EphemeralAddress)
	privateNetworkOnlyTF := types.BoolPointerValue(loadBalancerResp.Options.PrivateNetworkOnly)

	// If boolean options are nil in the response but explicitly set to false in the model,
	// set them to false in TF state to prevent an inconsistent result after apply error.
	if !utils.IsUndefined(m.Options) {
		optionsModel := options{}

		diags := m.Options.As(ctx, &optionsModel, basetypes.ObjectAsOptions{})
		if diags.HasError() {
			return fmt.Errorf("convert options: %w", core.DiagsToError(diags))
		}

		if loadBalancerResp.Options.AccessLogs == nil && !utils.IsUndefined(optionsModel.AccessLogs) && !optionsModel.AccessLogs.ValueBool() {
			accessLogsTF = types.BoolValue(false)
		}

		if loadBalancerResp.Options.EphemeralAddress == nil && !utils.IsUndefined(optionsModel.EphemeralAddress) && !optionsModel.EphemeralAddress.ValueBool() {
			ephemeralAddressTF = types.BoolValue(false)
		}

		if loadBalancerResp.Options.PrivateNetworkOnly == nil && !utils.IsUndefined(optionsModel.PrivateNetworkOnly) && !optionsModel.PrivateNetworkOnly.ValueBool() {
			privateNetworkOnlyTF = types.BoolValue(false)
		}
	}

	optionsMap := map[string]attr.Value{
		"access_logs":          accessLogsTF,
		"ephemeral_address":    ephemeralAddressTF,
		"private_network_only": privateNetworkOnlyTF,
	}

	err := mapACL(loadBalancerResp.Options.AccessControl, optionsMap)
	if err != nil {
		return fmt.Errorf("mapping field ACL: %w", err)
	}

	observabilityLogsMap := map[string]attr.Value{
		"credentials_ref": types.StringNull(),
		"push_url":        types.StringNull(),
	}
	if loadBalancerResp.Options.HasObservability() && loadBalancerResp.Options.Observability.HasLogs() {
		observabilityLogsMap["credentials_ref"] = types.StringPointerValue(loadBalancerResp.Options.Observability.Logs.CredentialsRef)
		observabilityLogsMap["push_url"] = types.StringPointerValue(loadBalancerResp.Options.Observability.Logs.PushUrl)
	}

	observabilityLogsTF, diags := types.ObjectValue(observabilityOptionTypes, observabilityLogsMap)
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	observabilityMetricsMap := map[string]attr.Value{
		"credentials_ref": types.StringNull(),
		"push_url":        types.StringNull(),
	}
	if loadBalancerResp.Options.HasObservability() && loadBalancerResp.Options.Observability.HasMetrics() {
		observabilityMetricsMap["credentials_ref"] = types.StringPointerValue(loadBalancerResp.Options.Observability.Metrics.CredentialsRef)
		observabilityMetricsMap["push_url"] = types.StringPointerValue(loadBalancerResp.Options.Observability.Metrics.PushUrl)
	}

	observabilityMetricsTF, diags := types.ObjectValue(observabilityOptionTypes, observabilityMetricsMap)
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	observabilityMap := map[string]attr.Value{
		"logs":    observabilityLogsTF,
		"metrics": observabilityMetricsTF,
	}

	observabilityTF, diags := types.ObjectValue(observabilityTypes, observabilityMap)
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	optionsMap["observability"] = observabilityTF

	if loadBalancerResp.Options.Observability == nil {
		optionsMap["observability"] = types.ObjectNull(observabilityTypes)
	}

	optionsTF, diags := types.ObjectValue(optionsTypes, optionsMap)
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	m.Options = optionsTF

	return nil
}

func mapACL(accessControlResp *loadbalancer.LoadbalancerOptionAccessControl, o map[string]attr.Value) error {
	if accessControlResp == nil || accessControlResp.AllowedSourceRanges == nil {
		o["acl"] = types.SetNull(types.StringType)
		return nil
	}

	aclList := []attr.Value{}
	for _, rangeResp := range accessControlResp.AllowedSourceRanges {
		rangeTF := types.StringValue(rangeResp)
		aclList = append(aclList, rangeTF)
	}

	aclTF, diags := types.SetValue(types.StringType, aclList)
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	o["acl"] = aclTF

	return nil
}

func mapTargetPools(ctx context.Context, loadBalancerResp *loadbalancer.LoadBalancer, m *Model) error {
	if loadBalancerResp.TargetPools == nil {
		m.TargetPools = types.ListNull(types.ObjectType{AttrTypes: targetPoolTypes})
		return nil
	}

	targetPoolsList := []attr.Value{}
	for i, targetPoolResp := range loadBalancerResp.TargetPools {
		targetPoolMap := map[string]attr.Value{
			"name":        types.StringPointerValue(targetPoolResp.Name),
			"target_port": types.Int32PointerValue(targetPoolResp.TargetPort),
		}

		err := mapActiveHealthCheck(ctx, targetPoolResp.ActiveHealthCheck, targetPoolMap)
		if err != nil {
			return fmt.Errorf("mapping index %d, field ActiveHealthCheck: %w", i, err)
		}

		err = mapTargets(targetPoolResp.Targets, targetPoolMap)
		if err != nil {
			return fmt.Errorf("mapping index %d, field Targets: %w", i, err)
		}

		err = mapSessionPersistence(targetPoolResp.SessionPersistence, targetPoolMap)
		if err != nil {
			return fmt.Errorf("mapping index %d, field SessionPersistence: %w", i, err)
		}

		targetPoolTF, diags := types.ObjectValue(targetPoolTypes, targetPoolMap)
		if diags.HasError() {
			return fmt.Errorf("mapping index %d: %w", i, core.DiagsToError(diags))
		}

		targetPoolsList = append(targetPoolsList, targetPoolTF)
	}

	targetPoolsTF, diags := types.ListValue(
		types.ObjectType{AttrTypes: targetPoolTypes},
		targetPoolsList,
	)
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	m.TargetPools = targetPoolsTF

	return nil
}

func mapActiveHealthCheck(ctx context.Context, activeHealthCheckResp *loadbalancer.ActiveHealthCheck, tp map[string]attr.Value) error {
	if activeHealthCheckResp == nil {
		tp["active_health_check"] = types.ObjectNull(activeHealthCheckTypes)
		return nil
	}

	activeHealthCheckMap := map[string]attr.Value{
		"alt_port":            types.Int32PointerValue(activeHealthCheckResp.AltPort),
		"healthy_threshold":   types.Int32PointerValue(activeHealthCheckResp.HealthyThreshold),
		"interval":            types.StringPointerValue(activeHealthCheckResp.Interval),
		"interval_jitter":     types.StringPointerValue(activeHealthCheckResp.IntervalJitter),
		"timeout":             types.StringPointerValue(activeHealthCheckResp.Timeout),
		"unhealthy_threshold": types.Int32PointerValue(activeHealthCheckResp.UnhealthyThreshold),
	}

	err := mapHttpHealthChecks(ctx, activeHealthCheckResp.HttpHealthChecks, activeHealthCheckMap)
	if err != nil {
		return fmt.Errorf("mapping http health checks: %w", err)
	}

	activeHealthCheckTF, diags := types.ObjectValue(activeHealthCheckTypes, activeHealthCheckMap)
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	tp["active_health_check"] = activeHealthCheckTF

	return nil
}

func mapHttpHealthChecks(ctx context.Context, httpHealthChecksResp *loadbalancer.HttpHealthChecks, ahc map[string]attr.Value) error {
	if httpHealthChecksResp == nil {
		ahc["http_health_checks"] = types.ObjectNull(httpHealthChecksTypes)
		return nil
	}

	okStatusesTF, diags := types.SetValueFrom(ctx, types.StringType, httpHealthChecksResp.OkStatuses)
	if diags.HasError() {
		return fmt.Errorf("mapping ok_status: %w", core.DiagsToError(diags))
	}

	httpHealthChecksMap := map[string]attr.Value{
		"ok_status": okStatusesTF,
		"path":      types.StringPointerValue(httpHealthChecksResp.Path),
	}

	err := mapTlsConfig(httpHealthChecksResp.Tls, httpHealthChecksMap)
	if err != nil {
		return fmt.Errorf("mapping tls: %w", err)
	}

	httpHealthChecksTF, diags := types.ObjectValue(httpHealthChecksTypes, httpHealthChecksMap)
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	ahc["http_health_checks"] = httpHealthChecksTF

	return nil
}

func mapTlsConfig(tlsResp *loadbalancer.TlsConfig, hhc map[string]attr.Value) error {
	if tlsResp == nil {
		hhc["tls"] = types.ObjectNull(tlsConfigTypes)
		return nil
	}

	enabled := types.BoolValue(false)
	if tlsResp.Enabled != nil && *tlsResp.Enabled {
		enabled = types.BoolValue(true)
	}

	skipCertificateValidation := types.BoolValue(false)
	if tlsResp.SkipCertificateValidation != nil && *tlsResp.SkipCertificateValidation {
		skipCertificateValidation = types.BoolValue(true)
	}

	tlsConfigMap := map[string]attr.Value{
		"custom_ca":                   types.StringNull(),
		"enabled":                     enabled,
		"skip_certificate_validation": skipCertificateValidation,
	}

	if tlsResp.CustomCa != nil {
		pemBytes, err := base64.StdEncoding.DecodeString(*tlsResp.CustomCa)
		if err != nil {
			return fmt.Errorf("base64 decoding custom_ca: %w", err)
		}

		tlsConfigMap["custom_ca"] = types.StringValue(string(pemBytes))
	}

	tlsConfigTF, diags := types.ObjectValue(tlsConfigTypes, tlsConfigMap)
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	hhc["tls"] = tlsConfigTF

	return nil
}

func mapTargets(targetsResp []loadbalancer.Target, tp map[string]attr.Value) error {
	if targetsResp == nil {
		tp["targets"] = types.ListNull(types.ObjectType{AttrTypes: targetTypes})
		return nil
	}

	targetsList := []attr.Value{}
	for i, targetResp := range targetsResp {
		targetMap := map[string]attr.Value{
			"display_name": types.StringPointerValue(targetResp.DisplayName),
			"ip":           types.StringPointerValue(targetResp.Ip),
		}

		targetTF, diags := types.ObjectValue(targetTypes, targetMap)
		if diags.HasError() {
			return fmt.Errorf("mapping index %d: %w", i, core.DiagsToError(diags))
		}

		targetsList = append(targetsList, targetTF)
	}

	targetsTF, diags := types.ListValue(
		types.ObjectType{AttrTypes: targetTypes},
		targetsList,
	)
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	tp["targets"] = targetsTF

	return nil
}

func mapSessionPersistence(sessionPersistenceResp *loadbalancer.SessionPersistence, tp map[string]attr.Value) error {
	useSourceIpAddress := false
	if sessionPersistenceResp != nil && sessionPersistenceResp.UseSourceIpAddress != nil {
		useSourceIpAddress = *sessionPersistenceResp.UseSourceIpAddress
	}

	sessionPersistenceMap := map[string]attr.Value{
		"use_source_ip_address": types.BoolValue(useSourceIpAddress),
	}

	sessionPersistenceTF, diags := types.ObjectValue(sessionPersistenceTypes, sessionPersistenceMap)
	if diags.HasError() {
		return core.DiagsToError(diags)
	}

	tp["session_persistence"] = sessionPersistenceTF

	return nil
}
