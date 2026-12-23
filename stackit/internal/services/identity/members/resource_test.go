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
			description: "multiple_members",
			input: []MemberItem{
				{
					Id:   types.StringValue("user-id-1"),
					Type: types.StringValue("user"),
				},
				{
					Id:   types.StringValue("sa-id-2"),
					Type: types.StringValue("service_account"),
				},
				{
					Id:   types.StringValue("group-id-3"),
					Type: types.StringValue("group"),
				},
			},
			expected: identity.UpdateGroupMembersPayload{
				Members: []identity.UpdateMemberRequest{
					{
						Id:   "user-id-1",
						Type: identity.UpdateMemberRequestType("user"),
					},
					{
						Id:   "sa-id-2",
						Type: identity.UpdateMemberRequestType("service_account"),
					},
					{
						Id:   "group-id-3",
						Type: identity.UpdateMemberRequestType("group"),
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
			description: "nil_members",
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

func TestMapFields(t *testing.T) {
	const (
		orgId   = "org-id-123"
		groupId = "f350ee31-e483-4709-8276-f90ed226a31e"
	)

	userType := identity.MemberType("user")
	serviceAccountType := identity.MemberType("service_account")

	tests := []struct {
		description   string
		input         *identity.ListMembersResponse
		initialModel  *Model
		expectedModel Model
	}{
		{
			description: "multiple_members",
			input: &identity.ListMembersResponse{
				Members: []identity.Member{
					{
						Id:   new("user-id-1"),
						Type: &userType,
					},
					{
						Id:   new("sa-id-2"),
						Type: &serviceAccountType,
					},
				},
			},
			initialModel: &Model{
				OrganizationId: types.StringValue(orgId),
				GroupId:        types.StringValue(groupId),
			},
			expectedModel: Model{
				OrganizationId: types.StringValue(orgId),
				GroupId:        types.StringValue(groupId),
				Members: []MemberItem{
					{
						Id:   types.StringValue("user-id-1"),
						Type: types.StringValue("user"),
					},
					{
						Id:   types.StringValue("sa-id-2"),
						Type: types.StringValue("service_account"),
					},
				},
			},
		},
		{
			description: "empty_members_list",
			input: &identity.ListMembersResponse{
				Members: []identity.Member{},
			},
			initialModel: &Model{
				OrganizationId: types.StringValue(orgId),
				GroupId:        types.StringValue(groupId),
			},
			expectedModel: Model{
				OrganizationId: types.StringValue(orgId),
				GroupId:        types.StringValue(groupId),
				Members:        []MemberItem{},
			},
		},
		{
			description: "member_with_nil_fields",
			input: &identity.ListMembersResponse{
				Members: []identity.Member{
					{
						Id:   nil,
						Type: nil,
					},
				},
			},
			initialModel: &Model{
				OrganizationId: types.StringValue(orgId),
				GroupId:        types.StringValue(groupId),
			},
			expectedModel: Model{
				OrganizationId: types.StringValue(orgId),
				GroupId:        types.StringValue(groupId),
				Members: []MemberItem{
					{
						Id:   types.StringNull(),
						Type: types.StringNull(),
					},
				},
			},
		},
		{
			description: "nil_response",
			input:       nil,
			initialModel: &Model{
				OrganizationId: types.StringValue(orgId),
				GroupId:        types.StringValue(groupId),
			},
			expectedModel: Model{
				OrganizationId: types.StringValue(orgId),
				GroupId:        types.StringValue(groupId),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			mapFields(tt.input, tt.initialModel)
			diff := cmp.Diff(*tt.initialModel, tt.expectedModel, cmp.AllowUnexported(types.String{}))
			if diff != "" {
				t.Fatalf("Data does not match: %s", diff)
			}
		})
	}
}
