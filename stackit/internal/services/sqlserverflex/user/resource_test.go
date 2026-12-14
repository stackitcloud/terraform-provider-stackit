package sqlserverflex

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	sqlserverflex "github.com/stackitcloud/stackit-sdk-go/services/sqlserverflex/v3api"
)

func TestMapFieldsCreate(t *testing.T) {
	const testRegion = "region"

	tests := []struct {
		description string
		input       *sqlserverflex.CreateUserResponse
		region      string
		expected    Model
		isValid     bool
	}{
		{
			description: "default_values",
			input: &sqlserverflex.CreateUserResponse{
				Id:       1,
				Password: "secret",
			},
			region: testRegion,
			expected: Model{
				Id:                types.StringValue("pid,region,iid,1"),
				UserId:            types.StringValue("1"),
				InstanceId:        types.StringValue("iid"),
				ProjectId:         types.StringValue("pid"),
				Username:          types.StringValue(""),
				Roles:             types.SetNull(types.StringType),
				Password:          types.StringValue("secret"),
				Host:              types.StringValue(""),
				Port:              types.Int32Value(0),
				Region:            types.StringValue(testRegion),
				RotateWhenChanged: types.MapNull(types.StringType),
			},
			isValid: true,
		},
		{
			description: "simple_values",
			input: &sqlserverflex.CreateUserResponse{
				Id: 1,
				Roles: []string{
					"role_1",
					"role_2",
					"",
				},
				Username: "username",
				Password: "password",
				Host:     "host",
				Port:     1234,
			},
			region: testRegion,
			expected: Model{
				Id:         types.StringValue("pid,region,iid,1"),
				UserId:     types.StringValue("1"),
				InstanceId: types.StringValue("iid"),
				ProjectId:  types.StringValue("pid"),
				Username:   types.StringValue("username"),
				Roles: types.SetValueMust(types.StringType, []attr.Value{
					types.StringValue("role_1"),
					types.StringValue("role_2"),
					types.StringValue(""),
				}),
				Password:          types.StringValue("password"),
				Host:              types.StringValue("host"),
				Port:              types.Int32Value(1234),
				Region:            types.StringValue(testRegion),
				RotateWhenChanged: types.MapNull(types.StringType),
			},
			isValid: true,
		},
		{
			description: "null_fields_and_int_conversions",
			input: &sqlserverflex.CreateUserResponse{
				Id:       1,
				Roles:    []string{},
				Password: "",
				Port:     2123456789,
			},
			region: testRegion,
			expected: Model{
				Id:                types.StringValue("pid,region,iid,1"),
				UserId:            types.StringValue("1"),
				InstanceId:        types.StringValue("iid"),
				ProjectId:         types.StringValue("pid"),
				Username:          types.StringValue(""),
				Roles:             types.SetValueMust(types.StringType, []attr.Value{}),
				Password:          types.StringValue(""),
				Host:              types.StringValue(""),
				Port:              types.Int32Value(2123456789),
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
			input:       &sqlserverflex.CreateUserResponse{},
			region:      testRegion,
			expected:    Model{},
			isValid:     false,
		},
		{
			description: "no_resource_id",
			input:       &sqlserverflex.CreateUserResponse{},
			region:      testRegion,
			expected:    Model{},
			isValid:     false,
		},
		{
			description: "no_password",
			input:       &sqlserverflex.CreateUserResponse{},
			region:      testRegion,
			expected:    Model{},
			isValid:     false,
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
	const testRegion = "region"

	tests := []struct {
		description string
		input       *sqlserverflex.GetUserResponse
		region      string
		expected    Model
		isValid     bool
	}{
		{
			description: "default_values",
			input:       &sqlserverflex.GetUserResponse{},
			region:      testRegion,
			expected: Model{
				Id:                types.StringValue("pid,region,iid,uid"),
				UserId:            types.StringValue("uid"),
				InstanceId:        types.StringValue("iid"),
				ProjectId:         types.StringValue("pid"),
				Username:          types.StringValue(""),
				Roles:             types.SetNull(types.StringType),
				Host:              types.StringValue(""),
				Port:              types.Int32Value(0),
				Region:            types.StringValue(testRegion),
				RotateWhenChanged: types.MapNull(types.StringType),
			},
			isValid: true,
		},
		{
			description: "simple_values",
			input: &sqlserverflex.GetUserResponse{
				Roles: []string{
					"role_1",
					"role_2",
					"",
				},
				Username: "username",
				Host:     "host",
				Port:     1234,
			},
			region: testRegion,
			expected: Model{
				Id:         types.StringValue("pid,region,iid,uid"),
				UserId:     types.StringValue("uid"),
				InstanceId: types.StringValue("iid"),
				ProjectId:  types.StringValue("pid"),
				Username:   types.StringValue("username"),
				Roles: types.SetValueMust(types.StringType, []attr.Value{
					types.StringValue("role_1"),
					types.StringValue("role_2"),
					types.StringValue(""),
				}),
				Host:              types.StringValue("host"),
				Port:              types.Int32Value(1234),
				Region:            types.StringValue(testRegion),
				RotateWhenChanged: types.MapNull(types.StringType),
			},
			isValid: true,
		},
		{
			description: "null_fields_and_int_conversions",
			input: &sqlserverflex.GetUserResponse{
				Id:    1,
				Roles: []string{},
				Port:  2123456789,
			},
			region: testRegion,
			expected: Model{
				Id:                types.StringValue("pid,region,iid,1"),
				UserId:            types.StringValue("1"),
				InstanceId:        types.StringValue("iid"),
				ProjectId:         types.StringValue("pid"),
				Username:          types.StringValue(""),
				Roles:             types.SetValueMust(types.StringType, []attr.Value{}),
				Host:              types.StringValue(""),
				Port:              types.Int32Value(2123456789),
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
			input:       &sqlserverflex.GetUserResponse{},
			region:      testRegion,
			expected:    Model{},
			isValid:     false,
		},
		{
			description: "no_resource_id",
			input:       &sqlserverflex.GetUserResponse{},
			region:      testRegion,
			expected:    Model{},
			isValid:     false,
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
		expected    *sqlserverflex.CreateUserPayload
		isValid     bool
	}{
		{
			description: "default_values",
			input:       &Model{},
			inputRoles:  []string{},
			expected: &sqlserverflex.CreateUserPayload{
				Roles:    []string{},
				Username: "",
			},
			isValid: true,
		},
		{
			description: "default_values",
			input: &Model{
				Username: types.StringValue("username"),
			},
			inputRoles: []string{
				"role_1",
				"role_2",
			},
			expected: &sqlserverflex.CreateUserPayload{
				Roles: []string{
					"role_1",
					"role_2",
				},
				Username: "username",
			},
			isValid: true,
		},
		{
			description: "null_fields_and_int_conversions",
			input: &Model{
				Username: types.StringNull(),
			},
			inputRoles: []string{
				"",
			},
			expected: &sqlserverflex.CreateUserPayload{
				Roles: []string{
					"",
				},
				Username: "",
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
			input: &Model{
				Username: types.StringValue("username"),
			},
			inputRoles: []string{},
			expected: &sqlserverflex.CreateUserPayload{
				Roles:    []string{},
				Username: "username",
			},
			isValid: true,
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
