package network

import (
	"context"
	"testing"

	iaas "github.com/stackitcloud/stackit-sdk-go/services/iaas/v2api"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	testRegion = "region"
)

func TestMapDataSourceFields(t *testing.T) {
	tests := []struct {
		description string
		state       DataSourceModel
		input       *iaas.Network
		region      string
		expected    DataSourceModel
		isValid     bool
	}{
		{
			description: "id_ok",
			state: DataSourceModel{
				ProjectId: types.StringValue("pid"),
				NetworkId: types.StringValue("nid"),
			},
			input: &iaas.Network{
				Id: "nid",
				Ipv4: &iaas.NetworkIPv4{
					Gateway: *iaas.NewNullableString(nil),
				},
			},
			region: testRegion,
			expected: DataSourceModel{
				Id:               types.StringValue("pid,region,nid"),
				ProjectId:        types.StringValue("pid"),
				NetworkId:        types.StringValue("nid"),
				Name:             types.StringValue(""),
				IPv4Nameservers:  types.ListNull(types.StringType),
				IPv4PrefixLength: types.Int64Null(),
				IPv4Gateway:      types.StringNull(),
				IPv4Prefix:       types.StringNull(),
				IPv4Prefixes:     types.ListNull(types.StringType),
				IPv6Nameservers:  types.ListNull(types.StringType),
				IPv6PrefixLength: types.Int64Null(),
				IPv6Gateway:      types.StringNull(),
				IPv6Prefix:       types.StringNull(),
				IPv6Prefixes:     types.ListNull(types.StringType),
				PublicIP:         types.StringNull(),
				Labels:           types.MapNull(types.StringType),
				Routed:           types.BoolNull(),
				Region:           types.StringValue(testRegion),
				VPCID:            types.StringNull(),
			},
			isValid: true,
		},
		{
			description: "values_ok",
			state: DataSourceModel{
				ProjectId: types.StringValue("pid"),
				NetworkId: types.StringValue("nid"),
			},
			input: &iaas.Network{
				Id:   "nid",
				Name: "name",
				Ipv4: &iaas.NetworkIPv4{
					Nameservers: []string{
						"ns1",
						"ns2",
					},
					Prefixes: []string{
						"192.168.42.0/24",
						"10.100.10.0/16",
					},
					PublicIp: new("publicIp"),
					Gateway:  *iaas.NewNullableString(new("gateway")),
				},
				Ipv6: &iaas.NetworkIPv6{
					Nameservers: []string{
						"ns1",
						"ns2",
					},
					Prefixes: []string{
						"fd12:3456:789a:1::/64",
						"fd12:3456:789a:2::/64",
					},
					Gateway: *iaas.NewNullableString(new("gateway")),
				},
				Labels: map[string]any{
					"key": "value",
				},
				Routed: new(true),
				Dhcp:   new(true),
				VpcId:  new("vpcId"),
			},
			region: testRegion,
			expected: DataSourceModel{
				Id:        types.StringValue("pid,region,nid"),
				ProjectId: types.StringValue("pid"),
				NetworkId: types.StringValue("nid"),
				Name:      types.StringValue("name"),
				IPv4Nameservers: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("ns1"),
					types.StringValue("ns2"),
				}),
				IPv4PrefixLength: types.Int64Value(24),
				IPv4Prefix:       types.StringValue("192.168.42.0/24"),
				IPv4Prefixes: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("192.168.42.0/24"),
					types.StringValue("10.100.10.0/16"),
				}),
				IPv6Nameservers: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("ns1"),
					types.StringValue("ns2"),
				}),
				IPv6PrefixLength: types.Int64Value(64),
				IPv6Prefix:       types.StringValue("fd12:3456:789a:1::/64"),
				IPv6Prefixes: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("fd12:3456:789a:1::/64"),
					types.StringValue("fd12:3456:789a:2::/64"),
				}),
				PublicIP: types.StringValue("publicIp"),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"key": types.StringValue("value"),
				}),
				Routed:      types.BoolValue(true),
				IPv4Gateway: types.StringValue("gateway"),
				IPv6Gateway: types.StringValue("gateway"),
				Region:      types.StringValue(testRegion),
				DHCP:        types.BoolValue(true),
				VPCID:       types.StringValue("vpcId"),
			},
			isValid: true,
		},
		{
			description: "ipv4_nameservers_changed_outside_tf",
			state: DataSourceModel{
				ProjectId: types.StringValue("pid"),
				NetworkId: types.StringValue("nid"),
				IPv4Nameservers: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("ns1"),
					types.StringValue("ns2"),
				}),
			},
			input: &iaas.Network{
				Id: "nid",
				Ipv4: &iaas.NetworkIPv4{
					Nameservers: []string{
						"ns2",
						"ns3",
					},
				},
			},
			region: testRegion,
			expected: DataSourceModel{
				Id:              types.StringValue("pid,region,nid"),
				ProjectId:       types.StringValue("pid"),
				NetworkId:       types.StringValue("nid"),
				Name:            types.StringValue(""),
				IPv6Prefixes:    types.ListNull(types.StringType),
				IPv6Nameservers: types.ListNull(types.StringType),
				IPv4Prefixes:    types.ListNull(types.StringType),
				IPv4Nameservers: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("ns2"),
					types.StringValue("ns3"),
				}),
				Labels: types.MapNull(types.StringType),
				Region: types.StringValue(testRegion),
			},
			isValid: true,
		},
		{
			description: "ipv6_nameservers_changed_outside_tf",
			state: DataSourceModel{
				ProjectId: types.StringValue("pid"),
				NetworkId: types.StringValue("nid"),
				IPv6Nameservers: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("ns1"),
					types.StringValue("ns2"),
				}),
			},
			input: &iaas.Network{
				Id: "nid",
				Ipv6: &iaas.NetworkIPv6{
					Nameservers: []string{
						"ns2",
						"ns3",
					},
				},
			},
			region: testRegion,
			expected: DataSourceModel{
				Id:              types.StringValue("pid,region,nid"),
				ProjectId:       types.StringValue("pid"),
				NetworkId:       types.StringValue("nid"),
				Name:            types.StringValue(""),
				IPv6Prefixes:    types.ListNull(types.StringType),
				IPv4Nameservers: types.ListNull(types.StringType),
				IPv4Prefixes:    types.ListNull(types.StringType),
				IPv6Nameservers: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("ns2"),
					types.StringValue("ns3"),
				}),
				Labels: types.MapNull(types.StringType),
				Region: types.StringValue(testRegion),
			},
			isValid: true,
		},
		{
			description: "ipv4_prefixes_changed_outside_tf",
			state: DataSourceModel{
				ProjectId: types.StringValue("pid"),
				NetworkId: types.StringValue("nid"),
			},
			input: &iaas.Network{
				Id: "nid",
				Ipv4: &iaas.NetworkIPv4{
					Prefixes: []string{
						"10.100.20.0/16",
						"10.100.10.0/16",
					},
				},
			},
			region: testRegion,
			expected: DataSourceModel{
				Id:               types.StringValue("pid,region,nid"),
				ProjectId:        types.StringValue("pid"),
				NetworkId:        types.StringValue("nid"),
				Name:             types.StringValue(""),
				IPv6Nameservers:  types.ListNull(types.StringType),
				IPv6PrefixLength: types.Int64Null(),
				IPv6Prefixes:     types.ListNull(types.StringType),
				Labels:           types.MapNull(types.StringType),
				IPv4Nameservers:  types.ListNull(types.StringType),
				IPv4PrefixLength: types.Int64Value(16),
				IPv4Prefix:       types.StringValue("10.100.20.0/16"),
				IPv4Prefixes: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("10.100.20.0/16"),
					types.StringValue("10.100.10.0/16"),
				}),
				Region: types.StringValue(testRegion),
			},
			isValid: true,
		},
		{
			description: "ipv6_prefixes_changed_outside_tf",
			state: DataSourceModel{
				ProjectId: types.StringValue("pid"),
				NetworkId: types.StringValue("nid"),
				IPv6Prefixes: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("fd12:3456:789a:1::/64"),
					types.StringValue("fd12:3456:789a:2::/64"),
				}),
			},
			input: &iaas.Network{
				Id: "nid",
				Ipv6: &iaas.NetworkIPv6{
					Prefixes: []string{
						"fd12:3456:789a:3::/64",
						"fd12:3456:789a:4::/64",
					},
				},
			},
			region: testRegion,
			expected: DataSourceModel{
				Id:               types.StringValue("pid,region,nid"),
				ProjectId:        types.StringValue("pid"),
				NetworkId:        types.StringValue("nid"),
				Name:             types.StringValue(""),
				IPv4Nameservers:  types.ListNull(types.StringType),
				IPv4PrefixLength: types.Int64Null(),
				IPv4Prefixes:     types.ListNull(types.StringType),
				Labels:           types.MapNull(types.StringType),
				IPv6Nameservers:  types.ListNull(types.StringType),
				IPv6PrefixLength: types.Int64Value(64),
				IPv6Prefix:       types.StringValue("fd12:3456:789a:3::/64"),
				IPv6Prefixes: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("fd12:3456:789a:3::/64"),
					types.StringValue("fd12:3456:789a:4::/64"),
				}),
				Region: types.StringValue(testRegion),
			},
			isValid: true,
		},
		{
			description: "ipv4_ipv6_gateway_nil",
			state: DataSourceModel{
				ProjectId: types.StringValue("pid"),
				NetworkId: types.StringValue("nid"),
			},
			input: &iaas.Network{
				Id: "nid",
			},
			region: testRegion,
			expected: DataSourceModel{
				Id:               types.StringValue("pid,region,nid"),
				ProjectId:        types.StringValue("pid"),
				NetworkId:        types.StringValue("nid"),
				Name:             types.StringValue(""),
				IPv4Nameservers:  types.ListNull(types.StringType),
				IPv4PrefixLength: types.Int64Null(),
				IPv4Gateway:      types.StringNull(),
				IPv4Prefixes:     types.ListNull(types.StringType),
				IPv6Nameservers:  types.ListNull(types.StringType),
				IPv6PrefixLength: types.Int64Null(),
				IPv6Gateway:      types.StringNull(),
				IPv6Prefixes:     types.ListNull(types.StringType),
				PublicIP:         types.StringNull(),
				Labels:           types.MapNull(types.StringType),
				Routed:           types.BoolNull(),
				Region:           types.StringValue(testRegion),
			},
			isValid: true,
		},
		{
			description: "response_nil_fail",
			state:       DataSourceModel{},
			input:       nil,
			region:      testRegion,
			expected:    DataSourceModel{},
			isValid:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := mapDataSourceFields(context.Background(), tt.input, &tt.state, tt.region)
			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}

			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}

			if tt.isValid {
				diff := cmp.Diff(tt.state, tt.expected)
				if diff != "" {
					t.Fatalf("Data does not match: %s", diff)
				}
			}
		})
	}
}
