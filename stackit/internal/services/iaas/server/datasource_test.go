package server

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	iaas "github.com/stackitcloud/stackit-sdk-go/services/iaas/v2api"
)

var expectedNullAgentData = types.ObjectValueMust(agentDataTypes, map[string]attr.Value{
	"provisioned": types.BoolNull(),
})

func TestMapDataSourceFields(t *testing.T) {
	type args struct {
		state  DataSourceModel
		input  *iaas.Server
		region string
	}

	tests := []struct {
		description string
		args        args
		expected    DataSourceModel
		isValid     bool
	}{
		{
			description: "default_values",
			args: args{
				state: DataSourceModel{
					ProjectId: types.StringValue("pid"),
					ServerId:  types.StringValue("sid"),
				},
				input: &iaas.Server{
					Id: new("sid"),
				},
				region: "eu01",
			},
			expected: DataSourceModel{
				Id:                types.StringValue("pid,eu01,sid"),
				ProjectId:         types.StringValue("pid"),
				ServerId:          types.StringValue("sid"),
				Name:              types.StringValue(""),
				AvailabilityZone:  types.StringNull(),
				Agent:             expectedNullAgentData,
				Labels:            types.MapNull(types.StringType),
				ImageId:           types.StringNull(),
				NetworkInterfaces: types.ListNull(types.StringType),
				KeypairName:       types.StringNull(),
				AffinityGroup:     types.StringNull(),
				ConfigDrive:       types.BoolValue(false),
				UserData:          types.StringNull(),
				CreatedAt:         types.StringNull(),
				UpdatedAt:         types.StringNull(),
				LaunchedAt:        types.StringNull(),
				Region:            types.StringValue("eu01"),
				MachineType:       types.StringValue(""),
			},
			isValid: true,
		},
		{
			description: "simple_values",
			args: args{
				state: DataSourceModel{
					ProjectId: types.StringValue("pid"),
					ServerId:  types.StringValue("sid"),
					Region:    types.StringValue("eu01"),
				},
				input: &iaas.Server{
					Id:               new("sid"),
					Name:             "name",
					AvailabilityZone: new("zone"),
					Labels: map[string]any{
						"key": "value",
					},
					ImageId: new("image_id"),
					Nics: []iaas.ServerNetwork{
						{
							NicId: "nic1",
						},
						{
							NicId: "nic2",
						},
					},
					KeypairName: new("keypair_name"),
					Agent: &iaas.ServerAgent{
						Provisioned: new(true),
					},
					AffinityGroup: new("group_id"),
					ConfigDrive:   new(true),
					CreatedAt:     new(testTimestamp()),
					UpdatedAt:     new(testTimestamp()),
					LaunchedAt:    new(testTimestamp()),
					Status:        new("active"),
					UserData:      new(base64EncodedUserData),
				},
				region: "eu02",
			},
			expected: DataSourceModel{
				Id:               types.StringValue("pid,eu02,sid"),
				ProjectId:        types.StringValue("pid"),
				ServerId:         types.StringValue("sid"),
				Name:             types.StringValue("name"),
				AvailabilityZone: types.StringValue("zone"),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"key": types.StringValue("value"),
				}),
				ImageId: types.StringValue("image_id"),
				NetworkInterfaces: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("nic1"),
					types.StringValue("nic2"),
				}),
				KeypairName: types.StringValue("keypair_name"),
				Agent: types.ObjectValueMust(agentDataTypes, map[string]attr.Value{
					"provisioned": types.BoolValue(true),
				}),
				AffinityGroup: types.StringValue("group_id"),
				ConfigDrive:   types.BoolValue(true),
				CreatedAt:     types.StringValue(testTimestampValue),
				UpdatedAt:     types.StringValue(testTimestampValue),
				LaunchedAt:    types.StringValue(testTimestampValue),
				Region:        types.StringValue("eu02"),
				MachineType:   types.StringValue(""),
				UserData:      types.StringValue(userData),
			},
			isValid: true,
		},
		{
			description: "empty_labels",
			args: args{
				state: DataSourceModel{
					ProjectId: types.StringValue("pid"),
					ServerId:  types.StringValue("sid"),
					Labels:    types.MapValueMust(types.StringType, map[string]attr.Value{}),
				},
				input: &iaas.Server{
					Id: new("sid"),
				},
				region: "eu01",
			},
			expected: DataSourceModel{
				Id:                types.StringValue("pid,eu01,sid"),
				ProjectId:         types.StringValue("pid"),
				ServerId:          types.StringValue("sid"),
				Name:              types.StringValue(""),
				AvailabilityZone:  types.StringNull(),
				Labels:            types.MapValueMust(types.StringType, map[string]attr.Value{}),
				ImageId:           types.StringNull(),
				NetworkInterfaces: types.ListNull(types.StringType),
				Agent:             expectedNullAgentData,
				KeypairName:       types.StringNull(),
				AffinityGroup:     types.StringNull(),
				ConfigDrive:       types.BoolValue(false),
				UserData:          types.StringNull(),
				CreatedAt:         types.StringNull(),
				UpdatedAt:         types.StringNull(),
				LaunchedAt:        types.StringNull(),
				Region:            types.StringValue("eu01"),
				MachineType:       types.StringValue(""),
			},
			isValid: true,
		},
		{
			description: "response_nil_fail",
		},
		{
			description: "no_resource_id",
			args: args{
				state: DataSourceModel{
					ProjectId: types.StringValue("pid"),
				},
				input: &iaas.Server{},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := mapDataSourceFields(context.Background(), tt.args.input, &tt.args.state, tt.args.region)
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
