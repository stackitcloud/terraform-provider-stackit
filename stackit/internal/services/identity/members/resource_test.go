package members

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/types"
	identity "github.com/stackitcloud/stackit-sdk-go/services/identity/v1api"
)

func TestToUpdatePayload(t *testing.T) {
	tests := []struct {
		description string
		input       []MemberItem
		expected    identity.UpdateGroupMembersPayload
	}{
		{
			description: "default_values",
			input: []MemberItem{
				{
					Id:   types.StringValue("user-id-123"),
					Type: types.StringValue("user"),
				},
				{
					Id:   types.StringValue("sa-id-456"),
					Type: types.StringValue("service_account"),
				},
			},
			expected: identity.UpdateGroupMembersPayload{
				Members: []identity.UpdateMemberRequest{
					{
						Id:   "user-id-123",
						Type: identity.UpdateMemberRequestType("user"),
					},
					{
						Id:   "sa-id-456",
						Type: identity.UpdateMemberRequestType("service_account"),
					},
				},
			},
		},
		{
			description: "empty_members",
			input:       []MemberItem{},
			expected: identity.UpdateGroupMembersPayload{
				Members: []identity.UpdateMemberRequest{},
			},
		},
		{
			description: "nil_input",
			input:       nil,
			expected: identity.UpdateGroupMembersPayload{
				Members: []identity.UpdateMemberRequest{},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			output := toUpdatePayload(tt.input)
			diff := cmp.Diff(output, tt.expected)
			if diff != "" {
				t.Fatalf("Data does not match: %s", diff)
			}
		})
	}
}

func TestMapMembersResponse(t *testing.T) {
	userId := "user-id-123"
	userType := identity.MemberType("user")

	saId := "sa-id-456"
	saType := identity.MemberType("service_account")

	tests := []struct {
		description string
		input       *identity.ListMembersResponse
		expected    Model
		isValid     bool
	}{
		{
			description: "default_values",
			input: &identity.ListMembersResponse{
				Members: []identity.Member{
					{
						Id:   &userId,
						Type: &userType,
					},
					{
						Id:   &saId,
						Type: &saType,
					},
				},
			},
			expected: Model{
				Members: []MemberItem{
					{
						Id:   types.StringValue(userId),
						Type: types.StringValue(string(userType)),
					},
					{
						Id:   types.StringValue(saId),
						Type: types.StringValue(string(saType)),
					},
				},
			},
			isValid: true,
		},
		{
			description: "empty_members",
			input: &identity.ListMembersResponse{
				Members: []identity.Member{},
			},
			expected: Model{
				Members: []MemberItem{},
			},
			isValid: true,
		},
		{
			description: "nil_response",
			input:       nil,
			expected:    Model{},
			isValid:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			if !tt.isValid && tt.input == nil {
				return
			}

			state := &Model{}
			mapMembersResponse(tt.input, state)

			diff := cmp.Diff(*state, tt.expected, cmp.AllowUnexported(types.String{}))
			if diff != "" {
				t.Fatalf("Data does not match: %s", diff)
			}
		})
	}
}
