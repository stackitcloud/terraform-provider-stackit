package rabbitmq

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	rabbitmq "github.com/stackitcloud/stackit-sdk-go/services/rabbitmq/v2api"
)

var fixtureModelParameters = types.ObjectValueMust(parametersTypes, map[string]attr.Value{
	"sgw_acl":                types.StringValue("acl"),
	"consumer_timeout":       types.Int32Value(10),
	"enable_monitoring":      types.BoolValue(true),
	"graphite":               types.StringValue("1.1.1.1:91"),
	"max_disk_threshold":     types.Int32Value(100),
	"metrics_frequency":      types.Int32Value(10),
	"metrics_prefix":         types.StringValue("prefix"),
	"monitoring_instance_id": types.StringValue("mid"),
	"plugins": types.ListValueMust(types.StringType, []attr.Value{
		types.StringValue("plugin1"),
		types.StringValue("plugin2"),
	}),
	"roles": types.ListValueMust(types.StringType, []attr.Value{
		types.StringValue("role1"),
		types.StringValue("role2"),
	}),
	"syslog": types.ListValueMust(types.StringType, []attr.Value{
		types.StringValue("syslog"),
		types.StringValue("syslog2"),
	}),
	"tls_ciphers": types.ListValueMust(types.StringType, []attr.Value{
		types.StringValue("ciphers1"),
		types.StringValue("ciphers2"),
	}),
	"tls_protocols": types.ListValueMust(types.StringType, []attr.Value{
		types.StringValue("tlsv1.2"),
		types.StringValue("tlsv1.3"),
	}),
})

var fixtureInstanceParameters = rabbitmq.InstanceParameters{
	SgwAcl:               new("acl"),
	ConsumerTimeout:      new(int32(10)),
	EnableMonitoring:     new(true),
	Graphite:             new("1.1.1.1:91"),
	MaxDiskThreshold:     new(int32(100)),
	MetricsFrequency:     new(int32(10)),
	MetricsPrefix:        new("prefix"),
	MonitoringInstanceId: new("mid"),
	Plugins:              []rabbitmq.InstanceParametersPluginsInner{"plugin1", "plugin2"},
	Roles:                []string{"role1", "role2"},
	Syslog:               []string{"syslog", "syslog2"},
	TlsCiphers:           []string{"ciphers1", "ciphers2"},
	TlsProtocols:         []rabbitmq.InstanceParametersTlsProtocolsInner{"tlsv1.2", "tlsv1.3"},
}

func TestMapFields(t *testing.T) {
	const testRegion = "eu01"

	tests := []struct {
		description string
		input       *rabbitmq.Instance
		expected    Model
		isValid     bool
	}{
		{
			description: "default_values",
			input:       &rabbitmq.Instance{},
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
			input: &rabbitmq.Instance{
				PlanId:             "plan",
				CfGuid:             "cf",
				CfSpaceGuid:        "space",
				DashboardUrl:       "dashboard",
				ImageUrl:           "image",
				InstanceId:         new("iid"),
				Name:               "name",
				CfOrganizationGuid: "org",
				Parameters: map[string]any{
					"sgw_acl":                "acl",
					"consumer_timeout":       int32(10),
					"enable_monitoring":      true,
					"graphite":               "1.1.1.1:91",
					"max_disk_threshold":     int32(100),
					"metrics_frequency":      int32(10),
					"metrics_prefix":         "prefix",
					"monitoring_instance_id": "mid",
					"plugins":                []string{"plugin1", "plugin2"},
					"roles":                  []string{"role1", "role2"},
					"syslog":                 []string{"syslog", "syslog2"},
					"tls-ciphers":            []string{"ciphers1", "ciphers2"},
					"tls-protocols":          []string{"tlsv1.2", "tlsv1.3"},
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
			input:       &rabbitmq.Instance{},
			expected:    Model{},
			isValid:     false,
		},
		{
			description: "wrong_param_types_1",
			input: &rabbitmq.Instance{
				Parameters: map[string]any{
					"sgw_acl": true,
				},
			},
			expected: Model{},
			isValid:  false,
		},
		{
			description: "wrong_param_types_2",
			input: &rabbitmq.Instance{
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
		expected    *rabbitmq.CreateInstancePayload
		isValid     bool
	}{
		{
			description: "default_values",
			input:       &Model{},
			expected:    &rabbitmq.CreateInstancePayload{},
			isValid:     true,
		},
		{
			description: "simple_values",
			input: &Model{
				Name:       types.StringValue("name"),
				PlanId:     types.StringValue("plan"),
				Parameters: fixtureModelParameters,
			},
			expected: &rabbitmq.CreateInstancePayload{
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
			expected: &rabbitmq.CreateInstancePayload{
				InstanceName: "",
				PlanId:       "",
				Parameters:   &fixtureInstanceParameters,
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
			expected: &rabbitmq.CreateInstancePayload{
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
		expected    *rabbitmq.PartialUpdateInstancePayload
		isValid     bool
	}{
		{
			description: "default_values",
			input:       &Model{},
			expected:    &rabbitmq.PartialUpdateInstancePayload{},
			isValid:     true,
		},
		{
			description: "simple_values",
			input: &Model{
				Name:       types.StringValue("name"),
				PlanId:     types.StringValue("plan"),
				Parameters: fixtureModelParameters,
			},
			expected: &rabbitmq.PartialUpdateInstancePayload{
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
			expected: &rabbitmq.PartialUpdateInstancePayload{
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
			expected: &rabbitmq.PartialUpdateInstancePayload{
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
