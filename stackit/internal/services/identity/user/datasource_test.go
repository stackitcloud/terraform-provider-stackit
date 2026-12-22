package user

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/types"
	identity "github.com/stackitcloud/stackit-sdk-go/services/identity/v1api"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/core"
)

func TestMapUserDataSourceFields(t *testing.T) {
	const (
		orgId  = "org-id-123"
		userId = "432ef2f1-0988-46fb-8e8d-7e1ecb13b519"
	)

	tests := []struct {
		description   string
		input         *identity.User
		initialModel  *Model
		expectedModel Model
		isValid       bool
	}{
		{
			description: "all_fields",
			input: &identity.User{
				Id:          userId,
				Email:       "ken@go.dev",
				DisplayName: "Ken",
				Origin:      "STACKIT",
				CreatedAt:   "2026-01-15T10:00:00Z",
			},
			initialModel: &Model{
				OrganizationId: types.StringValue(orgId),
				UserId:         types.StringValue(userId),
			},
			expectedModel: Model{
				Id:             types.StringValue(orgId + core.Separator + userId),
				OrganizationId: types.StringValue(orgId),
				UserId:         types.StringValue(userId),
				Email:          types.StringValue("ken@go.dev"),
				DisplayName:    types.StringValue("Ken"),
				Origin:         types.StringValue("STACKIT"),
				CreatedAt:      types.StringValue("2026-01-15T10:00:00Z"),
			},
			isValid: true,
		},
		{
			description: "empty_optional_fields",
			input: &identity.User{
				Id:          userId,
				Email:       "ken@go.dev",
				DisplayName: "",
				Origin:      "",
				CreatedAt:   "",
			},
			initialModel: &Model{
				OrganizationId: types.StringValue(orgId),
				UserId:         types.StringValue(userId),
			},
			expectedModel: Model{
				Id:             types.StringValue(orgId + core.Separator + userId),
				OrganizationId: types.StringValue(orgId),
				UserId:         types.StringValue(userId),
				Email:          types.StringValue("ken@go.dev"),
				DisplayName:    types.StringValue(""),
				Origin:         types.StringValue(""),
				CreatedAt:      types.StringValue(""),
			},
			isValid: true,
		},
		{
			description:  "nil_response",
			input:        nil,
			initialModel: &Model{OrganizationId: types.StringValue(orgId), UserId: types.StringValue(userId)},
			isValid:      false,
		},
		{
			description:  "nil_model",
			input:        &identity.User{Id: userId, Email: "rob@go.dev"},
			initialModel: nil,
			isValid:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := mapUserDataSourceFields(tt.input, tt.initialModel)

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
