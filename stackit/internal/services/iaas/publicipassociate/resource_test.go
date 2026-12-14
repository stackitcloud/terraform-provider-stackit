package publicipassociate

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/types"
	iaas "github.com/stackitcloud/stackit-sdk-go/services/iaas/v2api"
)

func TestMapFields(t *testing.T) {
	type args struct {
		state  Model
		input  *iaas.PublicIp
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
					ProjectId:          types.StringValue("pid"),
					PublicIpId:         types.StringValue("pipid"),
					NetworkInterfaceId: types.StringValue("nicid"),
				},
				input: &iaas.PublicIp{
					Id:               new("pipid"),
					NetworkInterface: *iaas.NewNullableString(new("nicid")),
				},
				region: "eu01",
			},
			expected: Model{
				Id:                 types.StringValue("pid,eu01,pipid,nicid"),
				ProjectId:          types.StringValue("pid"),
				PublicIpId:         types.StringValue("pipid"),
				Ip:                 types.StringNull(),
				NetworkInterfaceId: types.StringValue("nicid"),
				Region:             types.StringValue("eu01"),
			},
			isValid: true,
		},
		{
			description: "simple_values",
			args: args{
				state: Model{
					ProjectId:          types.StringValue("pid"),
					PublicIpId:         types.StringValue("pipid"),
					NetworkInterfaceId: types.StringValue("nicid"),
				},
				input: &iaas.PublicIp{
					Id:               new("pipid"),
					Ip:               new("ip"),
					NetworkInterface: *iaas.NewNullableString(new("nicid")),
				},
				region: "eu02",
			},
			expected: Model{
				Id:                 types.StringValue("pid,eu02,pipid,nicid"),
				ProjectId:          types.StringValue("pid"),
				PublicIpId:         types.StringValue("pipid"),
				Ip:                 types.StringValue("ip"),
				NetworkInterfaceId: types.StringValue("nicid"),
				Region:             types.StringValue("eu02"),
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
					ProjectId: types.StringValue("pid"),
				},
				input: &iaas.PublicIp{},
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
		expected    *iaas.UpdatePublicIPPayload
		isValid     bool
	}{
		{
			description: "default_ok",
			input: &Model{
				NetworkInterfaceId: types.StringValue("interface"),
			},
			expected: &iaas.UpdatePublicIPPayload{
				NetworkInterface: *iaas.NewNullableString(new("interface")),
			},
			isValid: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			output, err := toCreatePayload(tt.input)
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
