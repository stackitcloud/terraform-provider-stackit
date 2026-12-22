package group

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/types"
	identity "github.com/stackitcloud/stackit-sdk-go/services/identity/v1api"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/core"
)

func TestToCreatePayload(t *testing.T) {
	tests := []struct {
		description string
		input       *Model
		expected    identity.CreateGroupPayload
		isValid     bool
	}{
		{
			description: "default_values_null_description",
			input: &Model{
				DisplayName: types.StringValue("example-group"),
				Description: types.StringNull(),
			},
			expected: identity.CreateGroupPayload{
				DisplayName: "example-group",
				Description: nil,
			},
			isValid: true,
		},
		{
			description: "with_description",
			input: &Model{
				DisplayName: types.StringValue("example-group"),
				Description: types.StringValue("example description"),
			},
			expected: identity.CreateGroupPayload{
				DisplayName: "example-group",
				Description: new("example description"),
			},
			isValid: true,
		},
		{
			description: "with_empty_description",
			input: &Model{
				DisplayName: types.StringValue("example-group"),
				Description: types.StringValue(""),
			},
			expected: identity.CreateGroupPayload{
				DisplayName: "example-group",
				Description: new(""),
			},
			isValid: true,
		},
		{
			description: "nil_model",
			input:       nil,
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
		expected    identity.UpdateGroupPayload
		isValid     bool
	}{
		{
			description: "default_values_null_description",
			input: &Model{
				DisplayName: types.StringValue("updated-group"),
				Description: types.StringNull(),
			},
			expected: identity.UpdateGroupPayload{
				DisplayName: "updated-group",
				Description: nil,
			},
			isValid: true,
		},
		{
			description: "with_description",
			input: &Model{
				DisplayName: types.StringValue("updated-group"),
				Description: types.StringValue("updated description"),
			},
			expected: identity.UpdateGroupPayload{
				DisplayName: "updated-group",
				Description: new("updated description"),
			},
			isValid: true,
		},
		{
			description: "nil_model",
			input:       nil,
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

func TestMapCreateFields(t *testing.T) {
	const (
		orgId   = "org-id-123"
		groupId = "550e8400-e29b-41d4-a716-446655440000"
	)

	tests := []struct {
		description   string
		input         *identity.CreateGroupResponse
		initialModel  *Model
		expectedModel Model
		isValid       bool
	}{
		{
			description: "with_all_fields",
			input: &identity.CreateGroupResponse{
				Id:          new(groupId),
				DisplayName: new("example-group"),
				Description: new("example description"),
			},
			initialModel: &Model{
				OrganizationId: types.StringValue(orgId),
			},
			expectedModel: Model{
				Id:             types.StringValue(orgId + core.Separator + groupId),
				OrganizationId: types.StringValue(orgId),
				GroupId:        types.StringValue(groupId),
				DisplayName:    types.StringValue("example-group"),
				Description:    types.StringValue("example description"),
			},
			isValid: true,
		},
		{
			description: "nil_description",
			input: &identity.CreateGroupResponse{
				Id:          new(groupId),
				DisplayName: new("example-group"),
				Description: nil,
			},
			initialModel: &Model{
				OrganizationId: types.StringValue(orgId),
			},
			expectedModel: Model{
				Id:             types.StringValue(orgId + core.Separator + groupId),
				OrganizationId: types.StringValue(orgId),
				GroupId:        types.StringValue(groupId),
				DisplayName:    types.StringValue("example-group"),
				Description:    types.StringNull(),
			},
			isValid: true,
		},
		{
			description:  "nil_response",
			input:        nil,
			initialModel: &Model{OrganizationId: types.StringValue(orgId)},
			isValid:      false,
		},
		{
			description: "nil_response_id",
			input: &identity.CreateGroupResponse{
				Id:          nil,
				DisplayName: new("example-group"),
			},
			initialModel: &Model{OrganizationId: types.StringValue(orgId)},
			isValid:      false,
		},
		{
			description:  "nil_model",
			input:        &identity.CreateGroupResponse{Id: new(groupId)},
			initialModel: nil,
			isValid:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := mapCreateFields(tt.input, tt.initialModel)
			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}
			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}
			if tt.isValid {
				diff := cmp.Diff(*tt.initialModel, tt.expectedModel, cmp.AllowUnexported(types.String{}))
				if diff != "" {
					t.Fatalf("Data does not match: %s", diff)
				}
			}
		})
	}
}

func TestMapFields(t *testing.T) {
	const (
		orgId   = "org-id-123"
		groupId = "550e8400-e29b-41d4-a716-446655440000"
	)

	tests := []struct {
		description   string
		input         *identity.Group
		initialModel  *Model
		expectedModel Model
		isValid       bool
	}{
		{
			description: "with_description",
			input: &identity.Group{
				Id:          groupId,
				DisplayName: "example-group",
				Description: "example description",
			},
			initialModel: &Model{
				OrganizationId: types.StringValue(orgId),
			},
			expectedModel: Model{
				Id:             types.StringValue(orgId + core.Separator + groupId),
				OrganizationId: types.StringValue(orgId),
				GroupId:        types.StringValue(groupId),
				DisplayName:    types.StringValue("example-group"),
				Description:    types.StringValue("example description"),
			},
			isValid: true,
		},
		{
			description: "empty_description",
			input: &identity.Group{
				Id:          groupId,
				DisplayName: "example-group",
				Description: "",
			},
			initialModel: &Model{
				OrganizationId: types.StringValue(orgId),
			},
			expectedModel: Model{
				Id:             types.StringValue(orgId + core.Separator + groupId),
				OrganizationId: types.StringValue(orgId),
				GroupId:        types.StringValue(groupId),
				DisplayName:    types.StringValue("example-group"),
				Description:    types.StringValue(""),
			},
			isValid: true,
		},
		{
			description:  "nil_response",
			input:        nil,
			initialModel: &Model{OrganizationId: types.StringValue(orgId)},
			isValid:      false,
		},
		{
			description:  "nil_model",
			input:        &identity.Group{Id: groupId},
			initialModel: nil,
			isValid:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := mapFields(tt.input, tt.initialModel)
			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}
			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}
			if tt.isValid {
				diff := cmp.Diff(*tt.initialModel, tt.expectedModel, cmp.AllowUnexported(types.String{}))
				if diff != "" {
					t.Fatalf("Data does not match: %s", diff)
				}
			}
		})
	}
}

func TestMapUpdateFields(t *testing.T) {
	const (
		orgId   = "org-id-123"
		groupId = "550e8400-e29b-41d4-a716-446655440000"
	)

	tests := []struct {
		description   string
		input         *identity.UpdateGroupResponse
		initialModel  *Model
		expectedModel Model
		isValid       bool
	}{
		{
			description: "with_all_fields",
			input: &identity.UpdateGroupResponse{
				DisplayName: new("updated-group"),
				Description: new("updated description"),
			},
			initialModel: &Model{
				Id:             types.StringValue(orgId + core.Separator + groupId),
				OrganizationId: types.StringValue(orgId),
				GroupId:        types.StringValue(groupId),
			},
			expectedModel: Model{
				Id:             types.StringValue(orgId + core.Separator + groupId),
				OrganizationId: types.StringValue(orgId),
				GroupId:        types.StringValue(groupId),
				DisplayName:    types.StringValue("updated-group"),
				Description:    types.StringValue("updated description"),
			},
			isValid: true,
		},
		{
			description: "nil_description",
			input: &identity.UpdateGroupResponse{
				DisplayName: new("updated-group"),
				Description: nil,
			},
			initialModel: &Model{
				Id:             types.StringValue(orgId + core.Separator + groupId),
				OrganizationId: types.StringValue(orgId),
				GroupId:        types.StringValue(groupId),
			},
			expectedModel: Model{
				Id:             types.StringValue(orgId + core.Separator + groupId),
				OrganizationId: types.StringValue(orgId),
				GroupId:        types.StringValue(groupId),
				DisplayName:    types.StringValue("updated-group"),
				Description:    types.StringNull(),
			},
			isValid: true,
		},
		{
			description:  "nil_response",
			input:        nil,
			initialModel: &Model{OrganizationId: types.StringValue(orgId)},
			isValid:      false,
		},
		{
			description:  "nil_model",
			input:        &identity.UpdateGroupResponse{DisplayName: new("updated-group")},
			initialModel: nil,
			isValid:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := mapUpdateFields(tt.input, tt.initialModel)
			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}
			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}
			if tt.isValid {
				diff := cmp.Diff(*tt.initialModel, tt.expectedModel, cmp.AllowUnexported(types.String{}))
				if diff != "" {
					t.Fatalf("Data does not match: %s", diff)
				}
			}
		})
	}
}
