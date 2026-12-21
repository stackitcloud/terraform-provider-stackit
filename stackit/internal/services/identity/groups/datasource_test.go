package groups

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/types"
	identity "github.com/stackitcloud/stackit-sdk-go/services/identity/v1api"
)

func TestMapGroupsDataSourceFields(t *testing.T) {
	const orgId = "test-org-id"

	tests := []struct {
		description   string
		apiItems      []identity.Group
		initialModel  Model
		expectedModel Model
		isValid       bool
	}{
		{
			description: "map_multiple_groups",
			apiItems: []identity.Group{
				{Id: "uuid-1", DisplayName: "group-a", Description: "Description A"},
				{Id: "uuid-2", DisplayName: "group-b", Description: "Description B"},
				{Id: "uuid-3", DisplayName: "group-c", Description: ""},
			},
			initialModel: Model{
				OrganizationId: types.StringValue(orgId),
				SortAscending:  types.BoolNull(),
			},
			expectedModel: Model{
				Id:             types.StringValue(orgId),
				OrganizationId: types.StringValue(orgId),
				SortAscending:  types.BoolNull(),
				Items: []GroupItem{
					{GroupId: types.StringValue("uuid-1"), DisplayName: types.StringValue("group-a"), Description: types.StringValue("Description A")},
					{GroupId: types.StringValue("uuid-2"), DisplayName: types.StringValue("group-b"), Description: types.StringValue("Description B")},
					{GroupId: types.StringValue("uuid-3"), DisplayName: types.StringValue("group-c"), Description: types.StringValue("")},
				},
			},
			isValid: true,
		},
		{
			description: "empty_api_items",
			apiItems:    []identity.Group{},
			initialModel: Model{
				OrganizationId: types.StringValue(orgId),
				SortAscending:  types.BoolNull(),
			},
			expectedModel: Model{
				Id:             types.StringValue(orgId),
				OrganizationId: types.StringValue(orgId),
				SortAscending:  types.BoolNull(),
				Items:          []GroupItem{},
			},
			isValid: true,
		},
		{
			description:  "nil_model",
			apiItems:     []identity.Group{},
			initialModel: Model{},
			isValid:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			var modelPtr *Model
			if tt.description != "nil_model" {
				modelCopy := tt.initialModel
				modelPtr = &modelCopy
			}

			err := mapGroupsDataSourceFields(tt.apiItems, modelPtr)

			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}
			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}

			if tt.isValid {
				diff := cmp.Diff(*modelPtr, tt.expectedModel, cmp.AllowUnexported(types.String{}, types.Bool{}))
				if diff != "" {
					t.Fatalf("Data does not match: %s", diff)
				}
			}
		})
	}
}
