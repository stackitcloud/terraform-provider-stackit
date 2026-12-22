package members

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/types"
	identity "github.com/stackitcloud/stackit-sdk-go/services/identity/v1api"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/core"
)

func TestMapMembersDataSourceFields(t *testing.T) {
	const (
		orgId   = "org-id-123"
		groupId = "f350ee31-e483-4709-8276-f90ed226a31e"
	)

	userType := identity.MemberType("user")
	serviceAccountType := identity.MemberType("service_account")

	tests := []struct {
		description   string
		input         []identity.Member
		initialModel  *Model
		expectedModel Model
		isValid       bool
	}{
		{
			description: "multiple_members",
			input: []identity.Member{
				{
					Id:   new("user-id-1"),
					Type: &userType,
				},
				{
					Id:   new("sa-id-2"),
					Type: &serviceAccountType,
				},
			},
			initialModel: &Model{
				OrganizationId: types.StringValue(orgId),
				GroupId:        types.StringValue(groupId),
			},
			expectedModel: Model{
				Id:             types.StringValue(orgId + core.Separator + groupId),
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
			isValid: true,
		},
		{
			description: "empty_members_list",
			input:       []identity.Member{},
			initialModel: &Model{
				OrganizationId: types.StringValue(orgId),
				GroupId:        types.StringValue(groupId),
			},
			expectedModel: Model{
				Id:             types.StringValue(orgId + core.Separator + groupId),
				OrganizationId: types.StringValue(orgId),
				GroupId:        types.StringValue(groupId),
				Members:        []MemberItem{},
			},
			isValid: true,
		},
		{
			description: "member_with_nil_fields",
			input: []identity.Member{
				{
					Id:   nil,
					Type: nil,
				},
			},
			initialModel: &Model{
				OrganizationId: types.StringValue(orgId),
				GroupId:        types.StringValue(groupId),
			},
			expectedModel: Model{
				Id:             types.StringValue(orgId + core.Separator + groupId),
				OrganizationId: types.StringValue(orgId),
				GroupId:        types.StringValue(groupId),
				Members: []MemberItem{
					{
						Id:   types.StringNull(),
						Type: types.StringNull(),
					},
				},
			},
			isValid: true,
		},
		{
			description:  "nil_model",
			input:        []identity.Member{},
			initialModel: nil,
			isValid:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := mapMembersDataSourceFields(tt.input, tt.initialModel)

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
