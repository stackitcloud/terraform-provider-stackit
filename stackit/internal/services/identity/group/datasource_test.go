package group

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/types"
	identity "github.com/stackitcloud/stackit-sdk-go/services/identity/v1api"
)

func TestMapDataSourceFields(t *testing.T) {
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
				GroupId:        types.StringValue(groupId),
			},
			expectedModel: Model{
				Id:             types.StringValue(orgId + "," + groupId),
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
				GroupId:        types.StringValue(groupId),
			},
			expectedModel: Model{
				Id:             types.StringValue(orgId + "," + groupId),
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
			input:        &identity.Group{Id: groupId, DisplayName: "example-group"},
			initialModel: nil,
			isValid:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := mapGroupDataSourceFields(tt.input, tt.initialModel)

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
