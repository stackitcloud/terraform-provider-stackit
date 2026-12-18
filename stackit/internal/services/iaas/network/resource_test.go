package network

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	iaas "github.com/stackitcloud/stackit-sdk-go/services/iaas/v2api"
)

func TestMapFields(t *testing.T) {
	const testRegion = "region"

	tests := []struct {
		description string
		state       Model
		input       *iaas.Network
		region      string
		expected    Model
		isValid     bool
	}{
		{
			description: "id_ok",
			state: Model{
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
			expected: Model{
				Id:                    types.StringValue("pid,region,nid"),
				ProjectId:             types.StringValue("pid"),
				NetworkId:             types.StringValue("nid"),
				Name:                  types.StringValue(""),
				IPv4Nameservers:       types.ListNull(types.StringType),
				IPv4PrefixLength:      types.Int64Null(),
				IPv4Gateway:           types.StringNull(),
				IPv4Prefix:            types.StringNull(),
				IPv4Prefixes:          types.ListNull(types.StringType),
				IPv6Nameservers:       types.ListNull(types.StringType),
				IPv6PrefixLength:      types.Int64Null(),
				IPv6Gateway:           types.StringNull(),
				IPv6Prefix:            types.StringNull(),
				IPv6Prefixes:          types.ListNull(types.StringType),
				PublicIP:              types.StringNull(),
				Labels:                types.MapNull(types.StringType),
				Routed:                types.BoolNull(),
				Region:                types.StringValue(testRegion),
				VPCID:                 types.StringNull(),
				IPv4VpcNetworkRangeId: types.StringNull(),
				IPv6VpcNetworkRangeId: types.StringNull(),
			},
			isValid: true,
		},
		{
			description: "values_ok",
			state: Model{
				ProjectId: types.StringValue("pid"),
				NetworkId: types.StringValue("nid"),
			},
			input: &iaas.Network{
				Id:   "nid",
				Name: "name",
				Ipv4: &iaas.NetworkIPv4{
					Nameservers: []string{"ns1", "ns2"},
					Prefixes: []string{
						"192.168.42.0/24",
						"10.100.10.0/16",
					},
					PublicIp:          new("publicIp"),
					Gateway:           *iaas.NewNullableString(new("gateway")),
					VpcNetworkRangeId: new("vpcNetworkRangeIdv4"),
				},
				Ipv6: &iaas.NetworkIPv6{
					Nameservers: []string{"ns1", "ns2"},
					Prefixes: []string{
						"fd12:3456:789a:1::/64",
						"fd12:3456:789b:1::/64",
					},
					Gateway:           *iaas.NewNullableString(new("gateway")),
					VpcNetworkRangeId: new("vpcNetworkRangeIdv6"),
				},
				Labels: map[string]any{
					"key": "value",
				},
				Routed: new(true),
				Dhcp:   new(true),
				VpcId:  new("vpcId"),
			},
			region: testRegion,
			expected: Model{
				Id:        types.StringValue("pid,region,nid"),
				ProjectId: types.StringValue("pid"),
				NetworkId: types.StringValue("nid"),
				Name:      types.StringValue("name"),
				IPv4Nameservers: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("ns1"),
					types.StringValue("ns2"),
				}),
				IPv4PrefixLength: types.Int64Value(24),
				IPv4Prefixes: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("192.168.42.0/24"),
					types.StringValue("10.100.10.0/16"),
				}),
				IPv4Prefix: types.StringValue("192.168.42.0/24"),
				IPv6Nameservers: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("ns1"),
					types.StringValue("ns2"),
				}),
				IPv6PrefixLength: types.Int64Value(64),
				IPv6Prefixes: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("fd12:3456:789a:1::/64"),
					types.StringValue("fd12:3456:789b:1::/64"),
				}),
				IPv6Prefix: types.StringValue("fd12:3456:789a:1::/64"),
				PublicIP:   types.StringValue("publicIp"),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"key": types.StringValue("value"),
				}),
				Routed:                types.BoolValue(true),
				IPv4Gateway:           types.StringValue("gateway"),
				IPv6Gateway:           types.StringValue("gateway"),
				Region:                types.StringValue(testRegion),
				DHCP:                  types.BoolValue(true),
				VPCID:                 types.StringValue("vpcId"),
				IPv4VpcNetworkRangeId: types.StringValue("vpcNetworkRangeIdv4"),
				IPv6VpcNetworkRangeId: types.StringValue("vpcNetworkRangeIdv6"),
			},
			isValid: true,
		},
		{
			description: "ipv4_nameservers_changed_outside_tf",
			state: Model{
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
			expected: Model{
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
			state: Model{
				ProjectId: types.StringValue("pid"),
				NetworkId: types.StringValue("nid"),
				Name:      types.StringValue(""),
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
			expected: Model{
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
			state: Model{
				ProjectId: types.StringValue("pid"),
				NetworkId: types.StringValue("nid"),
			},
			input: &iaas.Network{
				Id: "nid",
				Ipv4: &iaas.NetworkIPv4{
					Prefixes: []string{
						"192.168.54.0/24",
						"192.168.55.0/24",
					},
				},
			},
			region: testRegion,
			expected: Model{
				Id:               types.StringValue("pid,region,nid"),
				ProjectId:        types.StringValue("pid"),
				NetworkId:        types.StringValue("nid"),
				Name:             types.StringValue(""),
				IPv6Nameservers:  types.ListNull(types.StringType),
				IPv6PrefixLength: types.Int64Null(),
				IPv6Prefixes:     types.ListNull(types.StringType),
				Labels:           types.MapNull(types.StringType),
				IPv4Nameservers:  types.ListNull(types.StringType),
				IPv4PrefixLength: types.Int64Value(24),
				IPv4Prefix:       types.StringValue("192.168.54.0/24"),
				IPv4Prefixes: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("192.168.54.0/24"),
					types.StringValue("192.168.55.0/24"),
				}),
				Region: types.StringValue(testRegion),
			},
			isValid: true,
		},
		{
			description: "ipv6_prefixes_changed_outside_tf",
			state: Model{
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
						"fd12:3456:789a:1::/64",
						"fd12:3456:789a:2::/64",
					},
				},
			},
			region: testRegion,
			expected: Model{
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
				IPv6Prefixes: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("fd12:3456:789a:1::/64"),
					types.StringValue("fd12:3456:789a:2::/64"),
				}),
				IPv6Prefix: types.StringValue("fd12:3456:789a:1::/64"),
				Region:     types.StringValue(testRegion),
			},
			isValid: true,
		},
		{
			description: "ipv4_ipv6_gateway_nil",
			state: Model{
				ProjectId: types.StringValue("pid"),
				NetworkId: types.StringValue("nid"),
			},
			input: &iaas.Network{
				Id: "nid",
			},
			region: testRegion,
			expected: Model{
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
			state:       Model{},
			input:       nil,
			region:      testRegion,
			expected:    Model{},
			isValid:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := mapFields(context.Background(), tt.input, &tt.state, tt.region)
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

func TestToCreatePayload(t *testing.T) {
	tests := []struct {
		description string
		input       *Model
		expected    *iaas.CreateNetworkPayload
		isValid     bool
	}{
		{
			description: "default_ok",
			input: &Model{
				Name: types.StringValue("name"),
				IPv4Nameservers: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("ns1"),
					types.StringValue("ns2"),
				}),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"key": types.StringValue("value"),
				}),
				Routed:      types.BoolValue(false),
				IPv4Gateway: types.StringValue("gateway"),
				IPv4Prefix:  types.StringValue("prefix"),
				DHCP:        types.BoolValue(true),
			},
			expected: &iaas.CreateNetworkPayload{
				Name: "name",
				Ipv4: &iaas.CreateNetworkIPv4{
					CreateNetworkIPv4WithPrefix: &iaas.CreateNetworkIPv4WithPrefix{
						Gateway: *iaas.NewNullableString(new("gateway")),
						Nameservers: []string{
							"ns1",
							"ns2",
						},
						Prefix: "prefix",
					},
				},
				Labels: map[string]any{
					"key": "value",
				},
				Routed: new(false),
				Dhcp:   new(true),
			},
			isValid: true,
		},
		{
			description: "vpc set",
			input: &Model{
				VPCID:                 types.StringValue("vpcId"),
				IPv4VpcNetworkRangeId: types.StringValue("vpcNetworkRangeId"),
				IPv4Nameservers: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("ns1"),
					types.StringValue("ns2"),
				}),
				IPv4Gateway: types.StringValue("gateway"),
				IPv4Prefix:  types.StringValue("prefix"),
				Labels:      types.MapNull(types.StringType),
			},
			expected: &iaas.CreateNetworkPayload{
				VpcId:  new("vpcId"),
				Labels: map[string]any{},
				Ipv4: &iaas.CreateNetworkIPv4{
					CreateNetworkIPv4WithPrefix: &iaas.CreateNetworkIPv4WithPrefix{
						Gateway: *iaas.NewNullableString(new("gateway")),
						Nameservers: []string{
							"ns1",
							"ns2",
						},
						Prefix:            "prefix",
						VpcNetworkRangeId: new("vpcNetworkRangeId"),
					},
				},
			},
			isValid: true,
		},
		{
			description: "ipv4_nameservers_okay",
			input: &Model{
				Name: types.StringValue("name"),
				IPv4Nameservers: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("ns1"),
					types.StringValue("ns2"),
				}),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"key": types.StringValue("value"),
				}),
				Routed:      types.BoolValue(false),
				IPv4Gateway: types.StringValue("gateway"),
				IPv4Prefix:  types.StringValue("prefix"),
			},
			expected: &iaas.CreateNetworkPayload{
				Name: "name",
				Ipv4: &iaas.CreateNetworkIPv4{
					CreateNetworkIPv4WithPrefix: &iaas.CreateNetworkIPv4WithPrefix{
						Gateway: *iaas.NewNullableString(new("gateway")),
						Nameservers: []string{
							"ns1",
							"ns2",
						},
						Prefix: "prefix",
					},
				},
				Labels: map[string]any{
					"key": "value",
				},
				Routed: new(false),
			},
			isValid: true,
		},
		{
			description: "ipv4_nameservers_null",
			input: &Model{
				Name:            types.StringValue("name"),
				IPv4Nameservers: types.ListNull(types.StringType),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"key": types.StringValue("value"),
				}),
				Routed:      types.BoolValue(false),
				IPv4Gateway: types.StringValue("gateway"),
				IPv4Prefix:  types.StringValue("prefix"),
			},
			expected: &iaas.CreateNetworkPayload{
				Name: "name",
				Ipv4: &iaas.CreateNetworkIPv4{
					CreateNetworkIPv4WithPrefix: &iaas.CreateNetworkIPv4WithPrefix{
						Gateway:     *iaas.NewNullableString(new("gateway")),
						Nameservers: nil,
						Prefix:      "prefix",
					},
				},
				Labels: map[string]any{
					"key": "value",
				},
				Routed: new(false),
			},
			isValid: true,
		},
		{
			description: "ipv4_nameservers_empty_slice",
			input: &Model{
				Name:            types.StringValue("name"),
				IPv4Nameservers: types.ListValueMust(types.StringType, []attr.Value{}),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"key": types.StringValue("value"),
				}),
				Routed:      types.BoolValue(false),
				IPv4Gateway: types.StringValue("gateway"),
				IPv4Prefix:  types.StringValue("prefix"),
			},
			expected: &iaas.CreateNetworkPayload{
				Name: "name",
				Ipv4: &iaas.CreateNetworkIPv4{
					CreateNetworkIPv4WithPrefix: &iaas.CreateNetworkIPv4WithPrefix{
						Gateway:     *iaas.NewNullableString(new("gateway")),
						Nameservers: []string{},
						Prefix:      "prefix",
					},
				},
				Labels: map[string]any{
					"key": "value",
				},
				Routed: new(false),
			},
			isValid: true,
		},
		{
			description: "ipv6_default_ok",
			input: &Model{
				Name: types.StringValue("name"),
				IPv6Nameservers: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("ns1"),
					types.StringValue("ns2"),
				}),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"key": types.StringValue("value"),
				}),
				Routed:      types.BoolValue(false),
				IPv6Gateway: types.StringValue("gateway"),
				IPv6Prefix:  types.StringValue("prefix"),
			},
			expected: &iaas.CreateNetworkPayload{
				Name: "name",
				Ipv6: &iaas.CreateNetworkIPv6{
					CreateNetworkIPv6WithPrefix: &iaas.CreateNetworkIPv6WithPrefix{
						Gateway: *iaas.NewNullableString(new("gateway")),
						Nameservers: []string{
							"ns1",
							"ns2",
						},
						Prefix: "prefix",
					},
				},
				Labels: map[string]any{
					"key": "value",
				},
				Routed: new(false),
			},
			isValid: true,
		},
		{
			description: "ipv6_nameserver_null",
			input: &Model{
				Name:            types.StringValue("name"),
				IPv6Nameservers: types.ListNull(types.StringType),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"key": types.StringValue("value"),
				}),
				Routed:      types.BoolValue(false),
				IPv6Gateway: types.StringValue("gateway"),
				IPv6Prefix:  types.StringValue("prefix"),
			},
			expected: &iaas.CreateNetworkPayload{
				Name: "name",
				Ipv6: &iaas.CreateNetworkIPv6{
					CreateNetworkIPv6WithPrefix: &iaas.CreateNetworkIPv6WithPrefix{
						Nameservers: nil,
						Gateway:     *iaas.NewNullableString(new("gateway")),
						Prefix:      "prefix",
					},
				},
				Labels: map[string]any{
					"key": "value",
				},
				Routed: new(false),
			},
			isValid: true,
		},
		{
			description: "ipv6_nameserver_empty_list",
			input: &Model{
				Name:            types.StringValue("name"),
				IPv6Nameservers: types.ListValueMust(types.StringType, []attr.Value{}),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"key": types.StringValue("value"),
				}),
				Routed:      types.BoolValue(false),
				IPv6Gateway: types.StringValue("gateway"),
				IPv6Prefix:  types.StringValue("prefix"),
			},
			expected: &iaas.CreateNetworkPayload{
				Name: "name",
				Ipv6: &iaas.CreateNetworkIPv6{
					CreateNetworkIPv6WithPrefix: &iaas.CreateNetworkIPv6WithPrefix{
						Nameservers: []string{},
						Gateway:     *iaas.NewNullableString(new("gateway")),
						Prefix:      "prefix",
					},
				},
				Labels: map[string]any{
					"key": "value",
				},
				Routed: new(false),
			},
			isValid: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			output, err := toCreatePayload(context.Background(), tt.input)
			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}

			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}

			if tt.isValid {
				diff := cmp.Diff(output, tt.expected, cmp.AllowUnexported(iaas.NullableString{}))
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
		state       Model
		expected    *iaas.PartialUpdateNetworkPayload
		isValid     bool
	}{
		{
			description: "default_ok",
			input: &Model{
				Name: types.StringValue("name"),
				IPv4Nameservers: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("ns1"),
					types.StringValue("ns2"),
				}),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"key": types.StringValue("value"),
				}),
				Routed:      types.BoolValue(true),
				IPv4Gateway: types.StringValue("gateway"),
				DHCP:        types.BoolValue(true),
			},
			state: Model{
				ProjectId: types.StringValue("pid"),
				NetworkId: types.StringValue("nid"),
				Labels:    types.MapNull(types.StringType),
			},
			expected: &iaas.PartialUpdateNetworkPayload{
				Name: new("name"),
				Ipv4: &iaas.UpdateNetworkIPv4Body{
					Gateway: *iaas.NewNullableString(new("gateway")),
					Nameservers: []string{
						"ns1",
						"ns2",
					},
				},
				Labels: map[string]any{
					"key": "value",
				},
				Dhcp: new(true),
			},
			isValid: true,
		},
		{
			description: "ipv4_nameservers_okay",
			input: &Model{
				Name: types.StringValue("name"),
				IPv4Nameservers: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("ns1"),
					types.StringValue("ns2"),
				}),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"key": types.StringValue("value"),
				}),
				Routed:      types.BoolValue(true),
				IPv4Gateway: types.StringValue("gateway"),
			},
			state: Model{
				ProjectId: types.StringValue("pid"),
				NetworkId: types.StringValue("nid"),
				Labels:    types.MapNull(types.StringType),
			},
			expected: &iaas.PartialUpdateNetworkPayload{
				Name: new("name"),
				Ipv4: &iaas.UpdateNetworkIPv4Body{
					Gateway: *iaas.NewNullableString(new("gateway")),
					Nameservers: []string{
						"ns1",
						"ns2",
					},
				},
				Labels: map[string]any{
					"key": "value",
				},
			},
			isValid: true,
		},
		{
			description: "ipv4_gateway_nil",
			input: &Model{
				Name: types.StringValue("name"),
				IPv4Nameservers: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("ns1"),
					types.StringValue("ns2"),
				}),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"key": types.StringValue("value"),
				}),
				Routed: types.BoolValue(true),
			},
			state: Model{
				ProjectId: types.StringValue("pid"),
				NetworkId: types.StringValue("nid"),
				Labels:    types.MapNull(types.StringType),
			},
			expected: &iaas.PartialUpdateNetworkPayload{
				Name: new("name"),
				Ipv4: &iaas.UpdateNetworkIPv4Body{
					Nameservers: []string{
						"ns1",
						"ns2",
					},
				},
				Labels: map[string]any{
					"key": "value",
				},
			},
			isValid: true,
		},
		{
			description: "ipv4_nameservers_null",
			input: &Model{
				Name:            types.StringValue("name"),
				IPv4Nameservers: types.ListNull(types.StringType),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"key": types.StringValue("value"),
				}),
				Routed: types.BoolValue(true),
			},
			state: Model{
				ProjectId: types.StringValue("pid"),
				NetworkId: types.StringValue("nid"),
				Labels:    types.MapNull(types.StringType),
			},
			expected: &iaas.PartialUpdateNetworkPayload{
				Name: new("name"),
				Ipv4: nil,
				Labels: map[string]any{
					"key": "value",
				},
			},
			isValid: true,
		},
		{
			description: "ipv4_nameservers_null_and_gateway_set",
			input: &Model{
				Name:            types.StringValue("name"),
				IPv4Nameservers: types.ListNull(types.StringType),
				IPv4Gateway:     types.StringValue("gateway"),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"key": types.StringValue("value"),
				}),
				Routed: types.BoolValue(true),
			},
			state: Model{
				ProjectId: types.StringValue("pid"),
				NetworkId: types.StringValue("nid"),
				Labels:    types.MapNull(types.StringType),
			},
			expected: &iaas.PartialUpdateNetworkPayload{
				Name: new("name"),
				Ipv4: &iaas.UpdateNetworkIPv4Body{
					Gateway: *iaas.NewNullableString(new("gateway")),
				},
				Labels: map[string]any{
					"key": "value",
				},
			},
			isValid: true,
		},
		{
			description: "ipv6_default_ok",
			input: &Model{
				Name: types.StringValue("name"),
				IPv6Nameservers: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("ns1"),
					types.StringValue("ns2"),
				}),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"key": types.StringValue("value"),
				}),
				Routed:      types.BoolValue(true),
				IPv6Gateway: types.StringValue("gateway"),
			},
			state: Model{
				ProjectId: types.StringValue("pid"),
				NetworkId: types.StringValue("nid"),
				Labels:    types.MapNull(types.StringType),
			},
			expected: &iaas.PartialUpdateNetworkPayload{
				Name: new("name"),
				Ipv6: &iaas.UpdateNetworkIPv6Body{
					Gateway: *iaas.NewNullableString(new("gateway")),
					Nameservers: []string{
						"ns1",
						"ns2",
					},
				},
				Labels: map[string]any{
					"key": "value",
				},
			},
			isValid: true,
		},
		{
			description: "ipv6_gateway_nil",
			input: &Model{
				Name: types.StringValue("name"),
				IPv6Nameservers: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("ns1"),
					types.StringValue("ns2"),
				}),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"key": types.StringValue("value"),
				}),
				Routed: types.BoolValue(true),
			},
			state: Model{
				ProjectId: types.StringValue("pid"),
				NetworkId: types.StringValue("nid"),
				Labels:    types.MapNull(types.StringType),
			},
			expected: &iaas.PartialUpdateNetworkPayload{
				Name: new("name"),
				Ipv6: &iaas.UpdateNetworkIPv6Body{
					Nameservers: []string{
						"ns1",
						"ns2",
					},
				},
				Labels: map[string]any{
					"key": "value",
				},
			},
			isValid: true,
		},
		{
			description: "ipv6_nameserver_null",
			input: &Model{
				Name:            types.StringValue("name"),
				IPv6Nameservers: types.ListNull(types.StringType),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"key": types.StringValue("value"),
				}),
				Routed:      types.BoolValue(true),
				IPv6Gateway: types.StringValue("gateway"),
			},
			state: Model{
				ProjectId: types.StringValue("pid"),
				NetworkId: types.StringValue("nid"),
				Labels:    types.MapNull(types.StringType),
			},
			expected: &iaas.PartialUpdateNetworkPayload{
				Name: new("name"),
				Ipv6: &iaas.UpdateNetworkIPv6Body{
					Nameservers: nil,
					Gateway:     *iaas.NewNullableString(new("gateway")),
				},
				Labels: map[string]any{
					"key": "value",
				},
			},
			isValid: true,
		},
		{
			description: "ipv6_nameserver_empty_list",
			input: &Model{
				Name:            types.StringValue("name"),
				IPv6Nameservers: types.ListValueMust(types.StringType, []attr.Value{}),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"key": types.StringValue("value"),
				}),
				Routed:      types.BoolValue(true),
				IPv6Gateway: types.StringValue("gateway"),
			},
			state: Model{
				ProjectId: types.StringValue("pid"),
				NetworkId: types.StringValue("nid"),
				Labels:    types.MapNull(types.StringType),
			},
			expected: &iaas.PartialUpdateNetworkPayload{
				Name: new("name"),
				Ipv6: &iaas.UpdateNetworkIPv6Body{
					Nameservers: []string{},
					Gateway:     *iaas.NewNullableString(new("gateway")),
				},
				Labels: map[string]any{
					"key": "value",
				},
			},
			isValid: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			output, err := toUpdatePayload(context.Background(), tt.input, &tt.state)
			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}

			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}

			if tt.isValid {
				diff := cmp.Diff(output, tt.expected, cmp.AllowUnexported(iaas.NullableString{}))
				if diff != "" {
					t.Fatalf("Data does not match: %s", diff)
				}
			}
		})
	}
}

func TestModelIsIPv4ConfigSet(t *testing.T) {
	tests := []struct {
		name  string
		model Model
		want  bool
	}{
		{
			name: "no ipv4 field is set",
			model: Model{
				IPv4Nameservers: types.List{},
				IPv4Gateway:     types.String{},
				NoIPv4Gateway:   types.Bool{},
			},
			want: false,
		},
		{
			name: "ipv4 fields are set to null",
			model: Model{
				IPv4Nameservers: types.ListNull(types.StringType),
				IPv4Gateway:     types.StringNull(),
				NoIPv4Gateway:   types.BoolNull(),
			},
			want: false,
		},
		{
			name: "no ipv4 gateway is true",
			model: Model{
				IPv4Nameservers: types.ListNull(types.StringType),
				IPv4Gateway:     types.StringNull(),
				NoIPv4Gateway:   types.BoolValue(true),
			},
			want: true,
		},
		{
			name: "ipv4 nameserver is set",
			model: Model{
				IPv4Nameservers: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("ns1"),
					types.StringValue("ns2"),
				}),
				IPv4Gateway:   types.StringNull(),
				NoIPv4Gateway: types.BoolNull(),
			},
			want: true,
		},
		{
			name: "ipv4 gateway is set",
			model: Model{
				IPv4Nameservers: types.ListNull(types.StringType),
				IPv4Gateway:     types.StringValue("gateway"),
				NoIPv4Gateway:   types.BoolNull(),
			},
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.model.isIPv4UpdateConfigSet(); got != tt.want {
				t.Errorf("isIPv4ConfigSet() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValidateConfig(t *testing.T) {
	tests := []struct {
		name    string
		model   Model
		wantErr bool
	}{
		{
			name: "happy case: IPv4 only with prefix",
			model: Model{
				IPv4Prefix:  types.StringValue("192.168.0.0/24"),
				IPv4Gateway: types.StringValue("192.168.0.1"),
			},
			wantErr: false,
		},
		{
			name: "happy case: IPv4 only with prefix_length",
			model: Model{
				IPv4PrefixLength: types.Int64Value(24),
				NoIPv4Gateway:    types.BoolValue(true),
			},
			wantErr: false,
		},
		{
			name: "happy case: IPv6 only with prefix",
			model: Model{
				IPv6Prefix:  types.StringValue("2001:db8::/64"),
				IPv6Gateway: types.StringValue("2001:db8::1"),
			},
			wantErr: false,
		},
		{
			name: "happy case: IPv6 only with prefix_length",
			model: Model{
				IPv6PrefixLength: types.Int64Value(64),
				NoIPv6Gateway:    types.BoolValue(true),
			},
			wantErr: false,
		},
		{
			name: "happy case: both IPv4 and IPv6 configured correctly",
			model: Model{
				IPv4Prefix:    types.StringValue("192.168.0.0/24"),
				NoIPv4Gateway: types.BoolValue(true),
				IPv6Prefix:    types.StringValue("2001:db8::/64"),
				NoIPv6Gateway: types.BoolValue(true),
			},
			wantErr: false,
		},
		{
			name: "happy case: only IPv4 prefix",
			model: Model{
				IPv4Prefix: types.StringValue("192.168.0.0/24"),
			},
			wantErr: false,
		},
		{
			name: "happy case: only IPv6 prefix",
			model: Model{
				IPv6Prefix: types.StringValue("2001:db8::/64"),
			},
			wantErr: false,
		},
		{
			name: "happy case: only IPv4 prefix_length",
			model: Model{
				IPv4PrefixLength: types.Int64Value(24),
			},
			wantErr: false,
		},
		{
			name: "happy case: only IPv6 prefix_length",
			model: Model{
				IPv6PrefixLength: types.Int64Value(64),
			},
			wantErr: false,
		},
		{
			name: "error case: IPv4 active via gateway but missing prefix and prefix_length",
			model: Model{
				IPv4Gateway: types.StringValue("192.168.0.1"),
			},
			wantErr: true,
		},
		{
			name: "error case: IPv6 active via no_gateway but missing prefix and prefix_length",
			model: Model{
				NoIPv6Gateway: types.BoolValue(true),
			},
			wantErr: true,
		},
		{
			name: "error case: IPv4 active via nameservers but missing prefix and prefix_length",
			model: Model{
				IPv4Nameservers: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("1.1.1.1"),
				}),
			},
			wantErr: true,
		},
		{
			name: "error case: IPv6 active via nameservers but missing prefix and prefix_length",
			model: Model{
				IPv6Nameservers: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("2606:4700:4700::1111"),
				}),
			},
			wantErr: true,
		},
		{
			name: "error case: dual-stack failure (both active via nameservers, both missing prefixes)",
			model: Model{
				IPv4Nameservers: types.ListValueMust(types.StringType, []attr.Value{types.StringValue("8.8.8.8")}),
				IPv6Nameservers: types.ListValueMust(types.StringType, []attr.Value{types.StringValue("2001:4860:4860::8888")}),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			diags := diag.Diagnostics{}

			validateConfig(ctx, &diags, &tt.model)

			if diags.HasError() != tt.wantErr {
				t.Errorf("validateConfig() error = %v, wantErr %v. Diagnostics: %v", diags.HasError(), tt.wantErr, diags)
			}
		})
	}
}
