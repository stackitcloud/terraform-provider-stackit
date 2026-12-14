package securitygrouprule

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	iaas "github.com/stackitcloud/stackit-sdk-go/services/iaas/v2api"
)

var fixtureModelIcmpParameters = types.ObjectValueMust(icmpParametersTypes, map[string]attr.Value{
	"code": types.Int64Value(1),
	"type": types.Int64Value(2),
})

var fixtureIcmpParameters = iaas.ICMPParameters{
	Code: int64(1),
	Type: int64(2),
}

var fixtureModelPortRange = types.ObjectValueMust(portRangeTypes, map[string]attr.Value{
	"max": types.Int64Value(2),
	"min": types.Int64Value(1),
})

var fixturePortRange = iaas.PortRange{
	Max: int64(2),
	Min: int64(1),
}

var fixtureModelProtocol = types.ObjectValueMust(protocolTypes, map[string]attr.Value{
	"name":   types.StringValue("name"),
	"number": types.Int64Value(1),
})

var fixtureProtocol = iaas.Protocol{
	Name:   new("name"),
	Number: new(int64(1)),
}

var fixtureModelCreateProtocol = types.ObjectValueMust(protocolTypes, map[string]attr.Value{
	"name":   types.StringValue("name"),
	"number": types.Int64Null(),
})

var fixtureCreateProtocol = iaas.CreateProtocol{
	String: new("name"),
}

func TestMapFields(t *testing.T) {
	type args struct {
		state  Model
		input  *iaas.SecurityGroupRule
		region string
	}

	tests := []struct {
		description string
		args        args
		expected    Model
		isValid     bool
	}{
		{
			description: "default_values",
			args: args{
				state: Model{
					ProjectId:           types.StringValue("pid"),
					SecurityGroupId:     types.StringValue("sgid"),
					SecurityGroupRuleId: types.StringValue("sgrid"),
				},
				input: &iaas.SecurityGroupRule{
					Id: new("sgrid"),
				},
				region: "eu01",
			},
			expected: Model{
				Id:                    types.StringValue("pid,eu01,sgid,sgrid"),
				ProjectId:             types.StringValue("pid"),
				SecurityGroupId:       types.StringValue("sgid"),
				SecurityGroupRuleId:   types.StringValue("sgrid"),
				Direction:             types.StringValue(""),
				Description:           types.StringNull(),
				EtherType:             types.StringNull(),
				IpRange:               types.StringNull(),
				RemoteSecurityGroupId: types.StringNull(),
				IcmpParameters:        types.ObjectNull(icmpParametersTypes),
				PortRange:             types.ObjectNull(portRangeTypes),
				Protocol:              types.ObjectNull(protocolTypes),
				Region:                types.StringValue("eu01"),
			},
			isValid: true,
		},
		{
			description: "simple_values",
			args: args{
				state: Model{
					ProjectId:           types.StringValue("pid"),
					SecurityGroupId:     types.StringValue("sgid"),
					SecurityGroupRuleId: types.StringValue("sgrid"),
					Region:              types.StringValue("eu01"),
				},
				input: &iaas.SecurityGroupRule{
					Id:                    new("sgrid"),
					Description:           new("desc"),
					Direction:             "ingress",
					Ethertype:             new("ether"),
					IpRange:               new("iprange"),
					RemoteSecurityGroupId: new("remote"),
					IcmpParameters:        &fixtureIcmpParameters,
					PortRange:             &fixturePortRange,
					Protocol:              &fixtureProtocol,
				},
				region: "eu02",
			},
			expected: Model{
				Id:                    types.StringValue("pid,eu02,sgid,sgrid"),
				ProjectId:             types.StringValue("pid"),
				SecurityGroupId:       types.StringValue("sgid"),
				SecurityGroupRuleId:   types.StringValue("sgrid"),
				Direction:             types.StringValue("ingress"),
				Description:           types.StringValue("desc"),
				EtherType:             types.StringValue("ether"),
				IpRange:               types.StringValue("iprange"),
				RemoteSecurityGroupId: types.StringValue("remote"),
				IcmpParameters:        fixtureModelIcmpParameters,
				PortRange:             fixtureModelPortRange,
				Protocol:              fixtureModelProtocol,
				Region:                types.StringValue("eu02"),
			},
			isValid: true,
		},
		{
			description: "protocol_only_with_name",
			args: args{
				state: Model{
					ProjectId:           types.StringValue("pid"),
					SecurityGroupId:     types.StringValue("sgid"),
					SecurityGroupRuleId: types.StringValue("sgrid"),
					Protocol: types.ObjectValueMust(protocolTypes, map[string]attr.Value{
						"name":   types.StringValue("name"),
						"number": types.Int64Null(),
					}),
				},
				input: &iaas.SecurityGroupRule{
					Id:       new("sgrid"),
					Protocol: &fixtureProtocol,
				},
				region: "eu01",
			},
			expected: Model{
				Id:                    types.StringValue("pid,eu01,sgid,sgrid"),
				ProjectId:             types.StringValue("pid"),
				SecurityGroupId:       types.StringValue("sgid"),
				SecurityGroupRuleId:   types.StringValue("sgrid"),
				Direction:             types.StringValue(""),
				Description:           types.StringNull(),
				EtherType:             types.StringNull(),
				IpRange:               types.StringNull(),
				RemoteSecurityGroupId: types.StringNull(),
				IcmpParameters:        types.ObjectNull(icmpParametersTypes),
				PortRange:             types.ObjectNull(portRangeTypes),
				Protocol:              fixtureModelProtocol,
				Region:                types.StringValue("eu01"),
			},
			isValid: true,
		},
		{
			description: "protocol_only_with_number",
			args: args{
				state: Model{
					ProjectId:           types.StringValue("pid"),
					SecurityGroupId:     types.StringValue("sgid"),
					SecurityGroupRuleId: types.StringValue("sgrid"),
					Protocol: types.ObjectValueMust(protocolTypes, map[string]attr.Value{
						"name":   types.StringNull(),
						"number": types.Int64Value(1),
					}),
				},
				input: &iaas.SecurityGroupRule{
					Id:       new("sgrid"),
					Protocol: &fixtureProtocol,
				},
				region: "eu01",
			},
			expected: Model{
				Id:                    types.StringValue("pid,eu01,sgid,sgrid"),
				ProjectId:             types.StringValue("pid"),
				SecurityGroupId:       types.StringValue("sgid"),
				SecurityGroupRuleId:   types.StringValue("sgrid"),
				Direction:             types.StringValue(""),
				Description:           types.StringNull(),
				EtherType:             types.StringNull(),
				IpRange:               types.StringNull(),
				RemoteSecurityGroupId: types.StringNull(),
				IcmpParameters:        types.ObjectNull(icmpParametersTypes),
				PortRange:             types.ObjectNull(portRangeTypes),
				Protocol:              fixtureModelProtocol,
				Region:                types.StringValue("eu01"),
			},
			isValid: true,
		},
		{
			description: "port range in model defined, but in response null",
			args: args{
				state: Model{
					ProjectId:           types.StringValue("pid"),
					SecurityGroupId:     types.StringValue("sgid"),
					SecurityGroupRuleId: types.StringValue("sgrid"),
					Region:              types.StringValue("eu01"),
					PortRange:           fixtureModelPortRange,
				},
				input: &iaas.SecurityGroupRule{
					Id:                    new("sgrid"),
					Description:           new("desc"),
					Direction:             "ingress",
					Ethertype:             new("ether"),
					IpRange:               new("iprange"),
					RemoteSecurityGroupId: new("remote"),
					PortRange:             nil,
					Protocol:              &fixtureProtocol,
				},
				region: "eu02",
			},
			expected: Model{
				Id:                    types.StringValue("pid,eu02,sgid,sgrid"),
				ProjectId:             types.StringValue("pid"),
				SecurityGroupId:       types.StringValue("sgid"),
				SecurityGroupRuleId:   types.StringValue("sgrid"),
				Direction:             types.StringValue("ingress"),
				Description:           types.StringValue("desc"),
				EtherType:             types.StringValue("ether"),
				IpRange:               types.StringValue("iprange"),
				RemoteSecurityGroupId: types.StringValue("remote"),
				IcmpParameters:        types.ObjectNull(icmpParametersTypes),
				PortRange:             fixtureModelPortRange,
				Protocol:              fixtureModelProtocol,
				Region:                types.StringValue("eu02"),
			},
			isValid: true,
		},
		{
			description: "icmp parameters in model defined, but in response null",
			args: args{
				state: Model{
					ProjectId:           types.StringValue("pid"),
					SecurityGroupId:     types.StringValue("sgid"),
					SecurityGroupRuleId: types.StringValue("sgrid"),
					Region:              types.StringValue("eu01"),
					IcmpParameters:      fixtureModelIcmpParameters,
				},
				input: &iaas.SecurityGroupRule{
					Id:                    new("sgrid"),
					Description:           new("desc"),
					Direction:             "ingress",
					Ethertype:             new("ether"),
					IpRange:               new("iprange"),
					RemoteSecurityGroupId: new("remote"),
					IcmpParameters:        nil,
					Protocol:              &fixtureProtocol,
				},
				region: "eu02",
			},
			expected: Model{
				Id:                    types.StringValue("pid,eu02,sgid,sgrid"),
				ProjectId:             types.StringValue("pid"),
				SecurityGroupId:       types.StringValue("sgid"),
				SecurityGroupRuleId:   types.StringValue("sgrid"),
				Direction:             types.StringValue("ingress"),
				Description:           types.StringValue("desc"),
				EtherType:             types.StringValue("ether"),
				IpRange:               types.StringValue("iprange"),
				RemoteSecurityGroupId: types.StringValue("remote"),
				IcmpParameters:        fixtureModelIcmpParameters,
				PortRange:             types.ObjectNull(portRangeTypes),
				Protocol:              fixtureModelProtocol,
				Region:                types.StringValue("eu02"),
			},
			isValid: true,
		},
		{
			description: "response_nil_fail",
		},
		{
			description: "no_resource_id",
			args: args{
				state: Model{
					ProjectId:       types.StringValue("pid"),
					SecurityGroupId: types.StringValue("sgid"),
				},
				input: &iaas.SecurityGroupRule{},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := mapFields(tt.args.input, &tt.args.state, tt.args.region)
			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}

			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}

			if tt.isValid {
				diff := cmp.Diff(tt.args.state, tt.expected)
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
		expected    *iaas.CreateSecurityGroupRulePayload
		isValid     bool
	}{
		{
			description: "default_values",
			input:       &Model{},
			expected:    &iaas.CreateSecurityGroupRulePayload{},
			isValid:     true,
		},
		{
			description: "default_ok",
			input: &Model{
				Description:    types.StringValue("desc"),
				Direction:      types.StringValue("ingress"),
				IcmpParameters: fixtureModelIcmpParameters,
				PortRange:      fixtureModelPortRange,
				Protocol:       fixtureModelCreateProtocol,
			},
			expected: &iaas.CreateSecurityGroupRulePayload{
				Description:    new("desc"),
				Direction:      "ingress",
				IcmpParameters: &fixtureIcmpParameters,
				PortRange:      &fixturePortRange,
				Protocol:       &fixtureCreateProtocol,
			},
			isValid: true,
		},
		{
			description: "nil_model",
			input:       nil,
			expected:    nil,
			isValid:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			var (
				icmpParameters *icmpParametersModel
				portRange      *portRangeModel
				protocol       *protocolModel
			)
			if tt.input != nil {
				if !(tt.input.IcmpParameters.IsNull() || tt.input.IcmpParameters.IsUnknown()) {
					icmpParameters = &icmpParametersModel{}

					diags := tt.input.IcmpParameters.As(context.Background(), icmpParameters, basetypes.ObjectAsOptions{})
					if diags.HasError() {
						t.Fatalf("Error converting icmp parameters: %v", diags.Errors())
					}
				}

				if !(tt.input.PortRange.IsNull() || tt.input.PortRange.IsUnknown()) {
					portRange = &portRangeModel{}

					diags := tt.input.PortRange.As(context.Background(), portRange, basetypes.ObjectAsOptions{})
					if diags.HasError() {
						t.Fatalf("Error converting port range: %v", diags.Errors())
					}
				}

				if !(tt.input.Protocol.IsNull() || tt.input.Protocol.IsUnknown()) {
					protocol = &protocolModel{}

					diags := tt.input.Protocol.As(context.Background(), protocol, basetypes.ObjectAsOptions{})
					if diags.HasError() {
						t.Fatalf("Error converting protocol: %v", diags.Errors())
					}
				}
			}

			output, err := toCreatePayload(tt.input, icmpParameters, portRange, protocol)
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
