package mongodbflex

import (
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	mongodbflex "github.com/stackitcloud/stackit-sdk-go/services/mongodbflex/v2api"
)

const (
	testRegion = "eu02"
)

var (
	projectId  = uuid.NewString()
	instanceId = uuid.NewString()
	userId     = uuid.NewString()
)

func TestMapFieldsCreate(t *testing.T) {
	tests := []struct {
		description string
		input       *mongodbflex.CreateUserResponse
		region      string
		expected    Model
		isValid     bool
	}{
		{
			description: "default_values",
			input: &mongodbflex.CreateUserResponse{
				Item: &mongodbflex.User{
					Id:       new(userId),
					Password: new(""),
				},
			},
			region: testRegion,
			expected: Model{
				Id:                types.StringValue(fmt.Sprintf("%s,%s,%s,%s", projectId, testRegion, instanceId, userId)),
				UserId:            types.StringValue(userId),
				InstanceId:        types.StringValue(instanceId),
				ProjectId:         types.StringValue(projectId),
				Username:          types.StringNull(),
				Database:          types.StringNull(),
				Roles:             types.SetNull(types.StringType),
				Password:          types.StringValue(""),
				Host:              types.StringNull(),
				Port:              types.Int64Null(),
				Uri:               types.StringNull(),
				Region:            types.StringValue(testRegion),
				RotateWhenChanged: types.MapNull(types.StringType),
			},
			isValid: true,
		},
		{
			description: "simple_values",
			input: &mongodbflex.CreateUserResponse{
				Item: &mongodbflex.User{
					Id: new(userId),
					Roles: []string{
						"role_1",
						"role_2",
						"",
					},
					Username: new("username"),
					Database: new("database"),
					Password: new("password"),
					Host:     new("host"),
					Port:     new(int64(1234)),
					Uri:      new("uri"),
				},
			},
			region: testRegion,
			expected: Model{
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
				Password:          types.StringValue("password"),
				Host:              types.StringValue("host"),
				Port:              types.Int64Value(1234),
				Uri:               types.StringValue("uri"),
				Region:            types.StringValue(testRegion),
				RotateWhenChanged: types.MapNull(types.StringType),
			},
			isValid: true,
		},
		{
			description: "null_fields_and_int_conversions",
			input: &mongodbflex.CreateUserResponse{
				Item: &mongodbflex.User{
					Id:       new(userId),
					Roles:    []string{},
					Username: nil,
					Database: nil,
					Password: new(""),
					Host:     nil,
					Port:     new(int64(2123456789)),
					Uri:      nil,
				},
			},
			region: testRegion,
			expected: Model{
				Id:                types.StringValue(fmt.Sprintf("%s,%s,%s,%s", projectId, testRegion, instanceId, userId)),
				UserId:            types.StringValue(userId),
				InstanceId:        types.StringValue(instanceId),
				ProjectId:         types.StringValue(projectId),
				Username:          types.StringNull(),
				Database:          types.StringNull(),
				Roles:             types.SetValueMust(types.StringType, []attr.Value{}),
				Password:          types.StringValue(""),
				Host:              types.StringNull(),
				Port:              types.Int64Value(2123456789),
				Uri:               types.StringNull(),
				Region:            types.StringValue(testRegion),
				RotateWhenChanged: types.MapNull(types.StringType),
			},
			isValid: true,
		},
		{
			description: "nil_response",
			input:       nil,
			region:      testRegion,
			expected:    Model{},
			isValid:     false,
		},
		{
			description: "nil_response_2",
			input:       &mongodbflex.CreateUserResponse{},
			region:      testRegion,
			expected:    Model{},
			isValid:     false,
		},
		{
			description: "no_resource_id",
			input: &mongodbflex.CreateUserResponse{
				Item: &mongodbflex.User{},
			},
			region:   testRegion,
			expected: Model{},
			isValid:  false,
		},
		{
			description: "no_password",
			input: &mongodbflex.CreateUserResponse{
				Item: &mongodbflex.User{
					Id: new(userId),
				},
			},
			region:   testRegion,
			expected: Model{},
			isValid:  false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			state := &Model{
				ProjectId:         tt.expected.ProjectId,
				InstanceId:        tt.expected.InstanceId,
				RotateWhenChanged: types.MapNull(types.StringType),
			}

			err := mapFieldsCreate(tt.input, state, tt.region)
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

func TestMapFields(t *testing.T) {
	tests := []struct {
		description string
		input       *mongodbflex.GetUserResponse
		region      string
		expected    Model
		isValid     bool
	}{
		{
			description: "default_values",
			input: &mongodbflex.GetUserResponse{
				Item: &mongodbflex.InstanceResponseUser{},
			},
			region: testRegion,
			expected: Model{
				Id:                types.StringValue(fmt.Sprintf("%s,%s,%s,%s", projectId, testRegion, instanceId, userId)),
				UserId:            types.StringValue(userId),
				InstanceId:        types.StringValue(instanceId),
				ProjectId:         types.StringValue(projectId),
				Username:          types.StringNull(),
				Database:          types.StringNull(),
				Roles:             types.SetNull(types.StringType),
				Host:              types.StringNull(),
				Port:              types.Int64Null(),
				Region:            types.StringValue(testRegion),
				RotateWhenChanged: types.MapNull(types.StringType),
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
			expected: Model{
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
				Host:              types.StringValue("host"),
				Port:              types.Int64Value(1234),
				Region:            types.StringValue(testRegion),
				RotateWhenChanged: types.MapNull(types.StringType),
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
			expected: Model{
				Id:                types.StringValue(fmt.Sprintf("%s,%s,%s,%s", projectId, testRegion, instanceId, userId)),
				UserId:            types.StringValue(userId),
				InstanceId:        types.StringValue(instanceId),
				ProjectId:         types.StringValue(projectId),
				Username:          types.StringNull(),
				Database:          types.StringNull(),
				Roles:             types.SetValueMust(types.StringType, []attr.Value{}),
				Host:              types.StringNull(),
				Port:              types.Int64Value(2123456789),
				Region:            types.StringValue(testRegion),
				RotateWhenChanged: types.MapNull(types.StringType),
			},
			isValid: true,
		},
		{
			description: "nil_response",
			input:       nil,
			region:      testRegion,
			expected:    Model{},
			isValid:     false,
		},
		{
			description: "nil_response_2",
			input:       &mongodbflex.GetUserResponse{},
			region:      testRegion,
			expected:    Model{},
			isValid:     false,
		},
		{
			description: "no_resource_id",
			input: &mongodbflex.GetUserResponse{
				Item: &mongodbflex.InstanceResponseUser{},
			},
			region:   testRegion,
			expected: Model{},
			isValid:  false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			state := &Model{
				ProjectId:         tt.expected.ProjectId,
				InstanceId:        tt.expected.InstanceId,
				UserId:            tt.expected.UserId,
				RotateWhenChanged: types.MapNull(types.StringType),
			}

			err := mapFields(tt.input, state, tt.region)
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
		inputRoles  []string
		expected    *mongodbflex.CreateUserPayload
		isValid     bool
	}{
		{
			description: "default_values",
			input:       &Model{},
			inputRoles:  []string{},
			expected: &mongodbflex.CreateUserPayload{
				Roles:    []string{},
				Username: nil,
				Database: "",
			},
			isValid: true,
		},
		{
			description: "default_values",
			input: &Model{
				Username: types.StringValue("username"),
				Database: types.StringValue("database"),
			},
			inputRoles: []string{
				"role_1",
				"role_2",
			},
			expected: &mongodbflex.CreateUserPayload{
				Roles: []string{
					"role_1",
					"role_2",
				},
				Username: new("username"),
				Database: "database",
			},
			isValid: true,
		},
		{
			description: "null_fields_and_int_conversions",
			input: &Model{
				Username: types.StringNull(),
				Database: types.StringNull(),
			},
			inputRoles: []string{
				"",
			},
			expected: &mongodbflex.CreateUserPayload{
				Roles: []string{
					"",
				},
				Username: nil,
				Database: "",
			},
			isValid: true,
		},
		{
			description: "nil_model",
			input:       nil,
			inputRoles:  []string{},
			expected:    nil,
			isValid:     false,
		},
		{
			description: "nil_roles",
			input:       &Model{},
			inputRoles:  nil,
			expected:    nil,
			isValid:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			output, err := toCreatePayload(tt.input, tt.inputRoles)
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
		inputRoles  []string
		expected    *mongodbflex.UpdateUserPayload
		isValid     bool
	}{
		{
			description: "default_values",
			input:       &Model{},
			inputRoles:  []string{},
			expected: &mongodbflex.UpdateUserPayload{
				Roles:    []string{},
				Database: "",
			},
			isValid: true,
		},
		{
			description: "simple values",
			input: &Model{
				Username: types.StringValue("username"),
				Database: types.StringValue("database"),
			},
			inputRoles: []string{
				"role_1",
				"role_2",
			},
			expected: &mongodbflex.UpdateUserPayload{
				Roles: []string{
					"role_1",
					"role_2",
				},
				Database: "database",
			},
			isValid: true,
		},
		{
			description: "null_fields",
			input: &Model{
				Username: types.StringNull(),
				Database: types.StringNull(),
			},
			inputRoles: []string{
				"",
			},
			expected: &mongodbflex.UpdateUserPayload{
				Roles: []string{
					"",
				},
				Database: "",
			},
			isValid: true,
		},
		{
			description: "nil_model",
			input:       nil,
			inputRoles:  []string{},
			expected:    nil,
			isValid:     false,
		},
		{
			description: "nil_roles",
			input:       &Model{},
			inputRoles:  nil,
			expected:    nil,
			isValid:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			output, err := toUpdatePayload(tt.input, tt.inputRoles)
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
