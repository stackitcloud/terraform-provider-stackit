package table

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	iaas "github.com/stackitcloud/stackit-sdk-go/services/iaas/v2api"
)

func TestMapFields(t *testing.T) {
	const testRegion = "eu01"

	id := fmt.Sprintf("%s,%s,%s,%s", "oid", testRegion, "aid", "rtid")

	tests := []struct {
		description string
		state       Model
		input       *iaas.RoutingTable
		expected    Model
		isValid     bool
	}{
		{
			description: "default_values",
			state: Model{
				OrganizationId: types.StringValue("oid"),
				NetworkAreaId:  types.StringValue("aid"),
			},
			input: &iaas.RoutingTable{
				Id:   new("rtid"),
				Name: "default_values",
			},
			expected: Model{
				Id:             types.StringValue(id),
				OrganizationId: types.StringValue("oid"),
				RoutingTableId: types.StringValue("rtid"),
				Name:           types.StringValue("default_values"),
				NetworkAreaId:  types.StringValue("aid"),
				Labels:         types.MapNull(types.StringType),
				Region:         types.StringValue(testRegion),
			},
			isValid: true,
		},
		{
			description: "values_ok",
			state: Model{
				OrganizationId: types.StringValue("oid"),
				NetworkAreaId:  types.StringValue("aid"),
			},
			input: &iaas.RoutingTable{
				Id:          new("rtid"),
				Name:        "values_ok",
				Description: new("Description"),
				Labels: map[string]any{
					"key": "value",
				},
			},
			expected: Model{
				Id:             types.StringValue(id),
				OrganizationId: types.StringValue("oid"),
				RoutingTableId: types.StringValue("rtid"),
				Name:           types.StringValue("values_ok"),
				Description:    types.StringValue("Description"),
				NetworkAreaId:  types.StringValue("aid"),
				Region:         types.StringValue(testRegion),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"key": types.StringValue("value"),
				}),
			},
			isValid: true,
		},
		{
			description: "response_fields_nil_fail",
			state:       Model{},
			input: &iaas.RoutingTable{
				Id: nil,
			},
			expected: Model{},
			isValid:  false,
		},
		{
			description: "response_nil_fail",
			state:       Model{},
			input:       nil,
			expected:    Model{},
			isValid:     false,
		},
		{
			description: "no_resource_id",
			state: Model{
				OrganizationId: types.StringValue("oid"),
				NetworkAreaId:  types.StringValue("naid"),
			},
			input:    &iaas.RoutingTable{},
			expected: Model{},
			isValid:  false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := mapFields(context.Background(), tt.input, &tt.state, testRegion)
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

func TestToCreatePayload(t *testing.T) {
	tests := []struct {
		description string
		input       *Model
		expected    *iaas.AddRoutingTableToAreaPayload
		isValid     bool
	}{
		{
			description: "default_ok",
			input: &Model{
				Description: types.StringValue("Description"),
				Name:        types.StringValue("default_ok"),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"key": types.StringValue("value"),
				}),
				SystemRoutes:  types.BoolValue(true),
				DynamicRoutes: types.BoolValue(true),
			},
			expected: &iaas.AddRoutingTableToAreaPayload{
				Description: new("Description"),
				Name:        "default_ok",
				Labels: map[string]any{
					"key": "value",
				},
				SystemRoutes:  new(true),
				DynamicRoutes: new(true),
			},
			isValid: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			output, err := toCreatePayload(context.Background(), tt.input)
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
		expected    *iaas.UpdateRoutingTableOfAreaPayload
		isValid     bool
	}{
		{
			description: "default_ok",
			input: &Model{
				Description: types.StringValue("Description"),
				Name:        types.StringValue("default_ok"),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"key1": types.StringValue("value1"),
					"key2": types.StringValue("value2"),
				}),
				DynamicRoutes: types.BoolValue(false),
				SystemRoutes:  types.BoolValue(false),
			},
			expected: &iaas.UpdateRoutingTableOfAreaPayload{
				Description: new("Description"),
				Name:        new("default_ok"),
				Labels: map[string]any{
					"key1": "value1",
					"key2": "value2",
				},
				DynamicRoutes: new(false),
				SystemRoutes:  new(false),
			},
			isValid: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			output, err := toUpdatePayload(context.Background(), tt.input, types.MapNull(types.StringType))
			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}

			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}

			if tt.isValid {
				diff := cmp.Diff(output, tt.expected, cmp.AllowUnexported(iaas.NullableString{}))
				if diff != "" {
					t.Fatalf("Data does not match: %s", diff)
				}
			}
		})
	}
}
