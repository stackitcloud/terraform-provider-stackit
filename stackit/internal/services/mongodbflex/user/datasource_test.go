package mongodbflex

import (
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	mongodbflex "github.com/stackitcloud/stackit-sdk-go/services/mongodbflex/v2api"
)

func TestMapDataSourceFields(t *testing.T) {
	tests := []struct {
		description string
		input       *mongodbflex.GetUserResponse
		region      string
		expected    DataSourceModel
		isValid     bool
	}{
		{
			description: "default_values",
			input: &mongodbflex.GetUserResponse{
				Item: &mongodbflex.InstanceResponseUser{},
			},
			region: testRegion,
			expected: DataSourceModel{
				Id:         types.StringValue(fmt.Sprintf("%s,%s,%s,%s", projectId, testRegion, instanceId, userId)),
				UserId:     types.StringValue(userId),
				InstanceId: types.StringValue(instanceId),
				ProjectId:  types.StringValue(projectId),
				Username:   types.StringNull(),
				Database:   types.StringNull(),
				Roles:      types.SetNull(types.StringType),
				Host:       types.StringNull(),
				Port:       types.Int64Null(),
			},
			isValid: true,
		},
		{
			description: "simple_values",
			input: &mongodbflex.GetUserResponse{
				Item: &mongodbflex.InstanceResponseUser{
					Roles: []string{
						"role_1",
						"role_2",
						"",
					},
					Username: new("username"),
					Database: new("database"),
					Host:     new("host"),
					Port:     new(int64(1234)),
				},
			},
			region: testRegion,
			expected: DataSourceModel{
				Id:         types.StringValue(fmt.Sprintf("%s,%s,%s,%s", projectId, testRegion, instanceId, userId)),
				UserId:     types.StringValue(userId),
				InstanceId: types.StringValue(instanceId),
				ProjectId:  types.StringValue(projectId),
				Username:   types.StringValue("username"),
				Database:   types.StringValue("database"),
				Roles: types.SetValueMust(types.StringType, []attr.Value{
					types.StringValue("role_1"),
					types.StringValue("role_2"),
					types.StringValue(""),
				}),
				Host: types.StringValue("host"),
				Port: types.Int64Value(1234),
			},
			isValid: true,
		},
		{
			description: "null_fields_and_int_conversions",
			input: &mongodbflex.GetUserResponse{
				Item: &mongodbflex.InstanceResponseUser{
					Id:       new(userId),
					Roles:    []string{},
					Username: nil,
					Database: nil,
					Host:     nil,
					Port:     new(int64(2123456789)),
				},
			},
			region: testRegion,
			expected: DataSourceModel{
				Id:         types.StringValue(fmt.Sprintf("%s,%s,%s,%s", projectId, testRegion, instanceId, userId)),
				UserId:     types.StringValue(userId),
				InstanceId: types.StringValue(instanceId),
				ProjectId:  types.StringValue(projectId),
				Username:   types.StringNull(),
				Database:   types.StringNull(),
				Roles:      types.SetValueMust(types.StringType, []attr.Value{}),
				Host:       types.StringNull(),
				Port:       types.Int64Value(2123456789),
			},
			isValid: true,
		},
		{
			description: "nil_response",
			input:       nil,
			region:      testRegion,
			expected:    DataSourceModel{},
			isValid:     false,
		},
		{
			description: "nil_response_2",
			input:       &mongodbflex.GetUserResponse{},
			region:      testRegion,
			expected:    DataSourceModel{},
			isValid:     false,
		},
		{
			description: "no_resource_id",
			input: &mongodbflex.GetUserResponse{
				Item: &mongodbflex.InstanceResponseUser{},
			},
			region:   testRegion,
			expected: DataSourceModel{},
			isValid:  false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			state := &DataSourceModel{
				ProjectId:  tt.expected.ProjectId,
				InstanceId: tt.expected.InstanceId,
				UserId:     tt.expected.UserId,
			}

			err := mapDataSourceFields(tt.input, state, tt.region)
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
