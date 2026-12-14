package tables

import (
	"context"
	"fmt"
	"testing"
	"time"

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
	organizationId       = uuid.New()
	networkAreaId        = uuid.New()
	routingTableId       = uuid.New()
	secondRoutingTableId = uuid.New()
)

func TestMapDataFields(t *testing.T) {
	terraformId := fmt.Sprintf("%s,%s,%s", organizationId.String(), testRegion, networkAreaId.String())
	createdAt := time.Now()
	updatedAt := time.Now().Add(5 * time.Minute)

	tests := []struct {
		description string
		state       DataSourceModelTables
		input       *iaas.RoutingTableListResponse
		expected    DataSourceModelTables
		isValid     bool
	}{
		{
			description: "default_values",
			state: DataSourceModelTables{
				OrganizationId: types.StringValue(organizationId.String()),
				NetworkAreaId:  types.StringValue(networkAreaId.String()),
				Region:         types.StringValue(testRegion),
			},
			input: &iaas.RoutingTableListResponse{
				Items: []iaas.RoutingTable{
					{
						Id:            new(routingTableId.String()),
						Name:          "test",
						Description:   new("description"),
						Default:       new(true),
						CreatedAt:     &createdAt,
						UpdatedAt:     &updatedAt,
						SystemRoutes:  new(false),
						DynamicRoutes: new(false),
					},
				},
			},
			expected: DataSourceModelTables{
				Id:             types.StringValue(terraformId),
				OrganizationId: types.StringValue(organizationId.String()),
				NetworkAreaId:  types.StringValue(networkAreaId.String()),
				Region:         types.StringValue(testRegion),
				Items: types.ListValueMust(types.ObjectType{AttrTypes: shared.RoutingTableReadModelTypes()}, []attr.Value{
					types.ObjectValueMust(shared.RoutingTableReadModelTypes(), map[string]attr.Value{
						"routing_table_id": types.StringValue(routingTableId.String()),
						"name":             types.StringValue("test"),
						"description":      types.StringValue("description"),
						"default":          types.BoolValue(true),
						"system_routes":    types.BoolValue(false),
						"dynamic_routes":   types.BoolValue(false),
						"created_at":       types.StringValue(createdAt.Format(time.RFC3339)),
						"updated_at":       types.StringValue(updatedAt.Format(time.RFC3339)),
						"labels":           types.MapNull(types.StringType),
					}),
				}),
			},
			isValid: true,
		},
		{
			description: "two routing tables",
			state: DataSourceModelTables{
				OrganizationId: types.StringValue(organizationId.String()),
				NetworkAreaId:  types.StringValue(networkAreaId.String()),
				Region:         types.StringValue(testRegion),
			},
			input: &iaas.RoutingTableListResponse{
				Items: []iaas.RoutingTable{
					{
						Id:            new(routingTableId.String()),
						Name:          "test",
						Description:   new("description"),
						Default:       new(true),
						CreatedAt:     &createdAt,
						UpdatedAt:     &updatedAt,
						SystemRoutes:  new(false),
						DynamicRoutes: new(false),
					},
					{
						Id:            new(secondRoutingTableId.String()),
						Name:          "test2",
						Description:   new("description2"),
						Default:       new(false),
						CreatedAt:     &createdAt,
						UpdatedAt:     &updatedAt,
						SystemRoutes:  new(false),
						DynamicRoutes: new(false),
					},
				},
			},
			expected: DataSourceModelTables{
				Id:             types.StringValue(terraformId),
				OrganizationId: types.StringValue(organizationId.String()),
				NetworkAreaId:  types.StringValue(networkAreaId.String()),
				Region:         types.StringValue(testRegion),
				Items: types.ListValueMust(types.ObjectType{AttrTypes: shared.RoutingTableReadModelTypes()}, []attr.Value{
					types.ObjectValueMust(shared.RoutingTableReadModelTypes(), map[string]attr.Value{
						"routing_table_id": types.StringValue(routingTableId.String()),
						"name":             types.StringValue("test"),
						"description":      types.StringValue("description"),
						"default":          types.BoolValue(true),
						"system_routes":    types.BoolValue(false),
						"dynamic_routes":   types.BoolValue(false),
						"created_at":       types.StringValue(createdAt.Format(time.RFC3339)),
						"updated_at":       types.StringValue(updatedAt.Format(time.RFC3339)),
						"labels":           types.MapNull(types.StringType),
					}),
					types.ObjectValueMust(shared.RoutingTableReadModelTypes(), map[string]attr.Value{
						"routing_table_id": types.StringValue(secondRoutingTableId.String()),
						"name":             types.StringValue("test2"),
						"description":      types.StringValue("description2"),
						"default":          types.BoolValue(false),
						"system_routes":    types.BoolValue(false),
						"dynamic_routes":   types.BoolValue(false),
						"created_at":       types.StringValue(createdAt.Format(time.RFC3339)),
						"updated_at":       types.StringValue(updatedAt.Format(time.RFC3339)),
						"labels":           types.MapNull(types.StringType),
					}),
				}),
			},
			isValid: true,
		},
		{
			description: "response_fields_items_nil_fail",
			state:       DataSourceModelTables{},
			input: &iaas.RoutingTableListResponse{
				Items: nil,
			},
			expected: DataSourceModelTables{},
			isValid:  false,
		},
		{
			description: "response_nil_fail",
			state:       DataSourceModelTables{},
			input:       nil,
			expected:    DataSourceModelTables{},
			isValid:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := mapDataSourceRoutingTables(context.Background(), tt.input, &tt.state, testRegion)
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
