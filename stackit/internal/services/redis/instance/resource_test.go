package redis

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	redis "github.com/stackitcloud/stackit-sdk-go/services/redis/v2api"
)

var fixtureModelParameters = types.ObjectValueMust(parametersTypes, map[string]attr.Value{
	"sgw_acl":                 types.StringValue("acl"),
	"down_after_milliseconds": types.Int32Value(10),
	"enable_monitoring":       types.BoolValue(true),
	"failover_timeout":        types.Int32Value(10),
	"graphite":                types.StringValue("1.1.1.1:91"),
	"lazyfree_lazy_eviction":  types.StringValue("no"),
	"lazyfree_lazy_expire":    types.StringValue("no"),
	"lua_time_limit":          types.Int32Value(10),
	"max_disk_threshold":      types.Int32Value(100),
	"maxclients":              types.Int32Value(10),
	"maxmemory_policy":        types.StringValue("volatile-lru"),
	"maxmemory_samples":       types.Int32Value(10),
	"metrics_frequency":       types.Int32Value(10),
	"metrics_prefix":          types.StringValue("prefix"),
	"min_replicas_max_lag":    types.Int32Value(10),
	"monitoring_instance_id":  types.StringValue("mid"),
	"notify_keyspace_events":  types.StringValue("events"),
	"snapshot":                types.StringValue("snapshot"),
	"syslog": types.ListValueMust(types.StringType, []attr.Value{
		types.StringValue("syslog"),
		types.StringValue("syslog2"),
	}),
	"tls_ciphers": types.ListValueMust(types.StringType, []attr.Value{
		types.StringValue("ciphers1"),
		types.StringValue("ciphers2"),
	}),
	"tls_ciphersuites": types.StringValue("ciphersuites"),
	"tls_protocols":    types.StringValue("TLSv1.2"),
})

var fixtureInstanceParameters = redis.InstanceParameters{
	SgwAcl:                new("acl"),
	DownAfterMilliseconds: new(int32(10)),
	EnableMonitoring:      new(true),
	FailoverTimeout:       new(int32(10)),
	Graphite:              new("1.1.1.1:91"),
	LazyfreeLazyEviction:  new(redis.INSTANCEPARAMETERSLAZYFREELAZYEVICTION_NO),
	LazyfreeLazyExpire:    new(redis.INSTANCEPARAMETERSLAZYFREELAZYEXPIRE_NO),
	LuaTimeLimit:          new(int32(10)),
	MaxDiskThreshold:      new(int32(100)),
	Maxclients:            new(int32(10)),
	MaxmemoryPolicy:       new(redis.INSTANCEPARAMETERSMAXMEMORYPOLICY_VOLATILE_LRU),
	MaxmemorySamples:      new(int32(10)),
	MetricsFrequency:      new(int32(10)),
	MetricsPrefix:         new("prefix"),
	MinReplicasMaxLag:     new(int32(10)),
	MonitoringInstanceId:  new("mid"),
	NotifyKeyspaceEvents:  new("events"),
	Snapshot:              new("snapshot"),
	Syslog:                []string{"syslog", "syslog2"},
	TlsCiphers:            []string{"ciphers1", "ciphers2"},
	TlsCiphersuites:       new("ciphersuites"),
	TlsProtocols:          new(redis.INSTANCEPARAMETERSTLSPROTOCOLS_TLSV1_2),
}

func TestMapFields(t *testing.T) {
	const testRegion = "eu01"

	tests := []struct {
		description string
		input       *redis.Instance
		expected    Model
		isValid     bool
	}{
		{
			description: "default_values",
			input:       &redis.Instance{},
			expected: Model{
				Id:                 types.StringValue(fmt.Sprintf("pid,%s,iid", testRegion)),
				InstanceId:         types.StringValue("iid"),
				ProjectId:          types.StringValue("pid"),
				Region:             types.StringValue(testRegion),
				PlanId:             types.StringValue(""),
				Name:               types.StringValue(""),
				CfGuid:             types.StringValue(""),
				CfSpaceGuid:        types.StringValue(""),
				DashboardUrl:       types.StringValue(""),
				ImageUrl:           types.StringValue(""),
				CfOrganizationGuid: types.StringValue(""),
				Parameters:         types.ObjectNull(parametersTypes),
			},
			isValid: true,
		},
		{
			description: "simple_values",
			input: &redis.Instance{
				PlanId:             "plan",
				CfGuid:             "cf",
				CfSpaceGuid:        "space",
				DashboardUrl:       "dashboard",
				ImageUrl:           "image",
				InstanceId:         new("iid"),
				Name:               "name",
				CfOrganizationGuid: "org",
				Parameters: map[string]any{
					"sgw_acl":                 "acl",
					"down-after-milliseconds": int32(10),
					"enable_monitoring":       true,
					"failover-timeout":        int32(10),
					"graphite":                "1.1.1.1:91",
					"lazyfree-lazy-eviction":  "no",
					"lazyfree-lazy-expire":    "no",
					"lua-time-limit":          int32(10),
					"max_disk_threshold":      int32(100),
					"maxclients":              int32(10),
					"maxmemory-policy":        "volatile-lru",
					"maxmemory-samples":       int32(10),
					"metrics_frequency":       int32(10),
					"metrics_prefix":          "prefix",
					"min_replicas_max_lag":    int32(10),
					"monitoring_instance_id":  "mid",
					"notify-keyspace-events":  "events",
					"snapshot":                "snapshot",
					"syslog":                  []string{"syslog", "syslog2"},
					"tls-ciphers":             []string{"ciphers1", "ciphers2"},
					"tls-ciphersuites":        "ciphersuites",
					"tls-protocols":           "TLSv1.2",
				},
			},
			expected: Model{
				Id:                 types.StringValue(fmt.Sprintf("pid,%s,iid", testRegion)),
				InstanceId:         types.StringValue("iid"),
				ProjectId:          types.StringValue("pid"),
				Region:             types.StringValue(testRegion),
				PlanId:             types.StringValue("plan"),
				Name:               types.StringValue("name"),
				CfGuid:             types.StringValue("cf"),
				CfSpaceGuid:        types.StringValue("space"),
				DashboardUrl:       types.StringValue("dashboard"),
				ImageUrl:           types.StringValue("image"),
				CfOrganizationGuid: types.StringValue("org"),
				Parameters:         fixtureModelParameters,
			},
			isValid: true,
		},
		{
			description: "nil_response",
			input:       nil,
			expected:    Model{},
			isValid:     false,
		},
		{
			description: "no_resource_id",
			input:       &redis.Instance{},
			expected:    Model{},
			isValid:     false,
		},
		{
			description: "wrong_param_types_1",
			input: &redis.Instance{
				Parameters: map[string]any{
					"sgw_acl": true,
				},
			},
			expected: Model{},
			isValid:  false,
		},
		{
			description: "wrong_param_types_2",
			input: &redis.Instance{
				Parameters: map[string]any{
					"sgw_acl": 1,
				},
			},
			expected: Model{},
			isValid:  false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			state := &Model{
				ProjectId:  tt.expected.ProjectId,
				InstanceId: tt.expected.InstanceId,
			}

			err := mapFields(tt.input, state, testRegion)
			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}

			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}

			if tt.isValid {
				diff := cmp.Diff(state, &tt.expected)
				if diff != "" {
					t.Fatalf("Data does not match: %s", diff)
				}
			}
		})
	}
}

func TestToCreatePayload(t *testing.T) {
	tests := []struct {
		description string
		input       *Model
		expected    *redis.CreateInstancePayload
		isValid     bool
	}{
		{
			description: "default_values",
			input:       &Model{},
			expected:    &redis.CreateInstancePayload{},
			isValid:     true,
		},
		{
			description: "simple_values",
			input: &Model{
				Name:       types.StringValue("name"),
				PlanId:     types.StringValue("plan"),
				Parameters: fixtureModelParameters,
			},
			expected: &redis.CreateInstancePayload{
				InstanceName: "name",
				Parameters:   &fixtureInstanceParameters,
				PlanId:       "plan",
			},
			isValid: true,
		},
		{
			description: "null_fields_and_int_conversions",
			input: &Model{
				Name:       types.StringValue(""),
				PlanId:     types.StringValue(""),
				Parameters: fixtureModelParameters,
			},
			expected: &redis.CreateInstancePayload{
				InstanceName: "",
				Parameters:   &fixtureInstanceParameters,
				PlanId:       "",
			},
			isValid: true,
		},
		{
			description: "nil_model",
			input:       nil,
			expected:    nil,
			isValid:     false,
		},
		{
			description: "nil_parameters",
			input: &Model{
				Name:   types.StringValue("name"),
				PlanId: types.StringValue("plan"),
			},
			expected: &redis.CreateInstancePayload{
				InstanceName: "name",
				PlanId:       "plan",
			},
			isValid: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			var parameters *parametersModel
			if tt.input != nil {
				if !(tt.input.Parameters.IsNull() || tt.input.Parameters.IsUnknown()) {
					parameters = &parametersModel{}

					diags := tt.input.Parameters.As(context.Background(), parameters, basetypes.ObjectAsOptions{})
					if diags.HasError() {
						t.Fatalf("Error converting parameters: %v", diags.Errors())
					}
				}
			}

			output, err := toCreatePayload(tt.input, parameters)
			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}

			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}

			if tt.isValid {
				diff := cmp.Diff(output, tt.expected)
				if diff != "" {
					t.Fatalf("Data does not match: %s", diff)
				}
			}
		})
	}
}

func TestToUpdatePayload(t *testing.T) {
	tests := []struct {
		description string
		input       *Model
		expected    *redis.PartialUpdateInstancePayload
		isValid     bool
	}{
		{
			description: "default_values",
			input:       &Model{},
			expected:    &redis.PartialUpdateInstancePayload{},
			isValid:     true,
		},
		{
			description: "simple_values",
			input: &Model{
				PlanId:     types.StringValue("plan"),
				Parameters: fixtureModelParameters,
			},
			expected: &redis.PartialUpdateInstancePayload{
				Parameters: &fixtureInstanceParameters,
				PlanId:     new("plan"),
			},
			isValid: true,
		},
		{
			description: "null_fields_and_int_conversions",
			input: &Model{
				PlanId:     types.StringValue(""),
				Parameters: fixtureModelParameters,
			},
			expected: &redis.PartialUpdateInstancePayload{
				Parameters: &fixtureInstanceParameters,
				PlanId:     new(""),
			},
			isValid: true,
		},
		{
			description: "nil_model",
			input:       nil,
			expected:    nil,
			isValid:     false,
		},
		{
			description: "nil_parameters",
			input: &Model{
				PlanId: types.StringValue("plan"),
			},
			expected: &redis.PartialUpdateInstancePayload{
				PlanId: new("plan"),
			},
			isValid: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			var parameters *parametersModel
			if tt.input != nil {
				if !(tt.input.Parameters.IsNull() || tt.input.Parameters.IsUnknown()) {
					parameters = &parametersModel{}

					diags := tt.input.Parameters.As(context.Background(), parameters, basetypes.ObjectAsOptions{})
					if diags.HasError() {
						t.Fatalf("Error converting parameters: %v", diags.Errors())
					}
				}
			}

			output, err := toUpdatePayload(tt.input, parameters)
			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}

			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}

			if tt.isValid {
				diff := cmp.Diff(output, tt.expected)
				if diff != "" {
					t.Fatalf("Data does not match: %s", diff)
				}
			}
		})
	}
}
