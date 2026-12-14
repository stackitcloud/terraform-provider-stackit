package table

import (
	"context"
	"fmt"
	"testing"

	iaas "github.com/stackitcloud/stackit-sdk-go/services/iaas/v2api"

	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/services/iaas/routingtable/shared"

	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	testRegion = "eu01"
)

var (
	organizationId = uuid.New()
	networkAreaId  = uuid.New()
	routingTableId = uuid.New()
)

func Test_mapDatasourceFields(t *testing.T) {
	id := fmt.Sprintf("%s,%s,%s,%s", organizationId.String(), testRegion, networkAreaId.String(), routingTableId.String())

	tests := []struct {
		description string
		state       shared.RoutingTableDataSourceModel
		input       *iaas.RoutingTable
		expected    shared.RoutingTableDataSourceModel
		isValid     bool
	}{
		{
			description: "default_values",
			state: shared.RoutingTableDataSourceModel{
				OrganizationId: types.StringValue(organizationId.String()),
				NetworkAreaId:  types.StringValue(networkAreaId.String()),
			},
			input: &iaas.RoutingTable{
				Id:   new(routingTableId.String()),
				Name: "default_values",
			},
			expected: shared.RoutingTableDataSourceModel{
				Id:             types.StringValue(id),
				OrganizationId: types.StringValue(organizationId.String()),
				NetworkAreaId:  types.StringValue(networkAreaId.String()),
				Region:         types.StringValue(testRegion),
				RoutingTableReadModel: shared.RoutingTableReadModel{
					RoutingTableId: types.StringValue(routingTableId.String()),
					Name:           types.StringValue("default_values"),
					Labels:         types.MapNull(types.StringType),
				},
			},
			isValid: true,
		},
		{
			description: "values_ok",
			state: shared.RoutingTableDataSourceModel{
				OrganizationId:        types.StringValue(organizationId.String()),
				NetworkAreaId:         types.StringValue(networkAreaId.String()),
				RoutingTableReadModel: shared.RoutingTableReadModel{},
			},
			input: &iaas.RoutingTable{
				Id:          new(routingTableId.String()),
				Name:        "values_ok",
				Description: new("Description"),
				Labels: map[string]any{
					"key": "value",
				},
			},
			expected: shared.RoutingTableDataSourceModel{
				Id:             types.StringValue(id),
				OrganizationId: types.StringValue(organizationId.String()),
				NetworkAreaId:  types.StringValue(networkAreaId.String()),
				Region:         types.StringValue(testRegion),
				RoutingTableReadModel: shared.RoutingTableReadModel{
					RoutingTableId: types.StringValue(routingTableId.String()),
					Name:           types.StringValue("values_ok"),
					Description:    types.StringValue("Description"),
					Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
						"key": types.StringValue("value"),
					}),
				},
			},
			isValid: true,
		},
		{
			description: "response_fields_nil_fail",
			state:       shared.RoutingTableDataSourceModel{},
			input: &iaas.RoutingTable{
				Id: nil,
			},
			expected: shared.RoutingTableDataSourceModel{},
			isValid:  false,
		},
		{
			description: "response_nil_fail",
			state:       shared.RoutingTableDataSourceModel{},
			input:       nil,
			expected:    shared.RoutingTableDataSourceModel{},
			isValid:     false,
		},
		{
			description: "no_resource_id",
			state: shared.RoutingTableDataSourceModel{
				OrganizationId: types.StringValue("oid"),
				NetworkAreaId:  types.StringValue("naid"),
			},
			input:    &iaas.RoutingTable{},
			expected: shared.RoutingTableDataSourceModel{},
			isValid:  false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := mapDatasourceFields(context.Background(), tt.input, &tt.state, testRegion)
			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}

			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}

			if tt.isValid {
				diff := cmp.Diff(tt.state, tt.expected)
				if diff != "" {
					t.Fatalf("Data does not match: %s", diff)
				}
			}
		})
	}
}
