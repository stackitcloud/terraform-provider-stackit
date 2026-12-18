package secretsmanager

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/types"
	secretsmanager "github.com/stackitcloud/stackit-sdk-go/services/secretsmanager/v1api"
)

func TestMapFields(t *testing.T) {
	tests := []struct {
		description   string
		input         *secretsmanager.User
		modelPassword *string
		expected      Model
		isValid       bool
	}{
		{
			description: "default_values",
			input: &secretsmanager.User{
				Id: "uid",
			},
			modelPassword: nil,
			expected: Model{
				Id:                types.StringValue("pid,iid,uid"),
				UserId:            types.StringValue("uid"),
				InstanceId:        types.StringValue("iid"),
				ProjectId:         types.StringValue("pid"),
				Description:       types.StringValue(""),
				WriteEnabled:      types.BoolValue(false),
				Username:          types.StringValue(""),
				Password:          types.StringNull(),
				RotateWhenChanged: types.MapNull(types.StringType),
			},
			isValid: true,
		},
		{
			description: "simple_values",
			input: &secretsmanager.User{
				Id:          "uid",
				Description: "description",
				Write:       false,
				Username:    "username",
				Password:    "password",
			},
			modelPassword: nil,
			expected: Model{
				Id:                types.StringValue("pid,iid,uid"),
				UserId:            types.StringValue("uid"),
				InstanceId:        types.StringValue("iid"),
				ProjectId:         types.StringValue("pid"),
				Description:       types.StringValue("description"),
				WriteEnabled:      types.BoolValue(false),
				Username:          types.StringValue("username"),
				Password:          types.StringValue("password"),
				RotateWhenChanged: types.MapNull(types.StringType),
			},
			isValid: true,
		},
		{
			description:   "nil_response",
			input:         nil,
			modelPassword: nil,
			expected:      Model{},
			isValid:       false,
		},
		{
			description:   "no_resource_id",
			input:         &secretsmanager.User{},
			modelPassword: nil,
			expected:      Model{},
			isValid:       false,
		},
		{
			description: "no_password_in_response_1",
			input: &secretsmanager.User{
				Id:          "uid",
				Description: "description",
				Write:       false,
				Username:    "username",
			},
			modelPassword: new("password"),
			expected: Model{
				Id:                types.StringValue("pid,iid,uid"),
				UserId:            types.StringValue("uid"),
				InstanceId:        types.StringValue("iid"),
				ProjectId:         types.StringValue("pid"),
				Description:       types.StringValue("description"),
				WriteEnabled:      types.BoolValue(false),
				Username:          types.StringValue("username"),
				Password:          types.StringValue("password"),
				RotateWhenChanged: types.MapNull(types.StringType),
			},
			isValid: true,
		},
		{
			description: "no_password_in_response_2",
			input: &secretsmanager.User{
				Id:          "uid",
				Description: "description",
				Write:       false,
				Username:    "username",
				Password:    "",
			},
			modelPassword: new("password"),
			expected: Model{
				Id:                types.StringValue("pid,iid,uid"),
				UserId:            types.StringValue("uid"),
				InstanceId:        types.StringValue("iid"),
				ProjectId:         types.StringValue("pid"),
				Description:       types.StringValue("description"),
				WriteEnabled:      types.BoolValue(false),
				Username:          types.StringValue("username"),
				Password:          types.StringValue("password"),
				RotateWhenChanged: types.MapNull(types.StringType),
			},
			isValid: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			state := &Model{
				ProjectId:         tt.expected.ProjectId,
				InstanceId:        tt.expected.InstanceId,
				RotateWhenChanged: types.MapNull(types.StringType),
			}
			if tt.modelPassword != nil {
				state.Password = types.StringPointerValue(tt.modelPassword)
			}

			err := mapFields(tt.input, state)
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
		expected    *secretsmanager.CreateUserPayload
		isValid     bool
	}{
		{
			description: "default_values",
			input:       &Model{},
			expected: &secretsmanager.CreateUserPayload{
				Description: "",
				Write:       false,
			},
			isValid: true,
		},
		{
			description: "simple_values",
			input: &Model{
				Description:  types.StringValue("description"),
				WriteEnabled: types.BoolValue(false),
			},
			expected: &secretsmanager.CreateUserPayload{
				Description: "description",
				Write:       false,
			},
			isValid: true,
		},
		{
			description: "null_fields",
			input: &Model{
				Description:  types.StringNull(),
				WriteEnabled: types.BoolNull(),
			},
			expected: &secretsmanager.CreateUserPayload{
				Description: "",
				Write:       false,
			},
			isValid: true,
		},
		{
			description: "empty_fields",
			input: &Model{
				Description:  types.StringValue(""),
				WriteEnabled: types.BoolNull(),
			},
			expected: &secretsmanager.CreateUserPayload{
				Description: "",
				Write:       false,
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
			output, err := toCreatePayload(tt.input)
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
		expected    *secretsmanager.UpdateUserPayload
		isValid     bool
	}{
		{
			description: "default_values",
			input:       &Model{},
			expected: &secretsmanager.UpdateUserPayload{
				Description: nil,
				Write:       nil,
			},
			isValid: true,
		},
		{
			description: "simple_values",
			input: &Model{
				Description:  types.StringValue(""),
				WriteEnabled: types.BoolValue(false),
			},
			expected: &secretsmanager.UpdateUserPayload{
				Description: new(""),
				Write:       new(false),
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
			output, err := toUpdatePayload(tt.input)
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
