package instance

import (
	"fmt"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/types"
	edge "github.com/stackitcloud/stackit-sdk-go/services/edge/v1beta1api"
)

func TestMapFields(t *testing.T) {
	testTime, _ := time.Parse(time.RFC3339, "2023-09-04T10:00:00Z")
	uuidString := uuid.NewString()
	tests := []struct {
		description string
		input       *edge.Instance
		model       *Model
		expected    Model
		isValid     bool
	}{
		{
			description: "all_parameter_set",
			input: &edge.Instance{
				Id:          "iid-123",
				Created:     testTime,
				DisplayName: "test-instance",
				Description: new("Test description"),
				PlanId:      uuidString,
				Status:      "CREATING",
				FrontendUrl: "https://iid-123.example.com",
			},
			model: &Model{
				ProjectId: types.StringValue(uuidString),
				Region:    types.StringValue("eu01"),
			},
			expected: Model{
				Id:          types.StringValue(fmt.Sprintf("%s,eu01,iid-123", uuidString)),
				ProjectId:   types.StringValue(uuidString),
				Region:      types.StringValue("eu01"),
				InstanceId:  types.StringValue("iid-123"),
				Created:     types.StringValue("2023-09-04 10:00:00 +0000 UTC"),
				DisplayName: types.StringValue("test-instance"),
				Description: types.StringValue("Test description"),
				PlanID:      types.StringValue(uuidString),
				Status:      types.StringValue("CREATING"),
				FrontendUrl: types.StringValue("https://iid-123.example.com"),
			},
			isValid: true,
		},
		{
			description: "empty_description",
			input: &edge.Instance{
				Id:          "iid-123",
				Created:     testTime,
				DisplayName: "test-instance",
				Description: new(""),
				PlanId:      uuidString,
				Status:      "ACTIVE",
				FrontendUrl: "https://iid-123.example.com",
			},
			model: &Model{
				ProjectId: types.StringValue(uuidString),
				Region:    types.StringValue("eu01"),
			},
			expected: Model{
				Id:          types.StringValue(fmt.Sprintf("%s,eu01,iid-123", uuidString)),
				ProjectId:   types.StringValue(uuidString),
				Region:      types.StringValue("eu01"),
				InstanceId:  types.StringValue("iid-123"),
				Created:     types.StringValue("2023-09-04 10:00:00 +0000 UTC"),
				DisplayName: types.StringValue("test-instance"),
				Description: types.StringValue(""),
				PlanID:      types.StringValue(uuidString),
				Status:      types.StringValue("ACTIVE"),
				FrontendUrl: types.StringValue("https://iid-123.example.com"),
			},
			isValid: true,
		},
		{
			description: "nil_response",
			input:       nil,
			model:       &Model{},
			expected:    Model{},
			isValid:     false,
		},
		{
			description: "nil_model",
			input:       &edge.Instance{},
			model:       nil,
			expected:    Model{},
			isValid:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := mapFields(tt.input, tt.model)
			if !tt.isValid {
				if err == nil {
					t.Fatalf("Should have failed")
				}
				return
			}

			if err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}

			diff := cmp.Diff(tt.model, &tt.expected)
			if diff != "" {
				t.Errorf("Data does not match: %s", diff)
			}
		})
	}
}

func TestToCreatePayload(t *testing.T) {
	uuidString := uuid.NewString()
	tests := []struct {
		description string
		input       *Model
		expected    edge.CreateInstancePayload
		isValid     bool
	}{
		{
			description: "all_parameter_set",
			input: &Model{
				DisplayName: types.StringValue("new-instance"),
				Description: types.StringValue("A new test instance"),
				PlanID:      types.StringValue(uuidString),
			},
			expected: edge.CreateInstancePayload{
				DisplayName: "new-instance",
				Description: new("A new test instance"),
				PlanId:      uuidString,
			},
			isValid: true,
		},
		{
			description: "no_description",
			input: &Model{
				DisplayName: types.StringValue("new-instance"),
				Description: types.StringNull(),
				PlanID:      types.StringValue(uuidString),
			},
			expected: edge.CreateInstancePayload{
				DisplayName: "new-instance",
				Description: nil,
				PlanId:      uuidString,
			},
			isValid: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			payload := toCreatePayload(tt.input)

			diff := cmp.Diff(payload, tt.expected)
			if diff != "" {
				t.Errorf("Payload does not match: %s", diff)
			}
		})
	}
}

func TestToUpdatePayload(t *testing.T) {
	var uuidOne = uuid.NewString()

	tests := []struct {
		description string
		input       *Model
		expected    edge.UpdateInstancePayload
		isValid     bool
	}{
		{
			description: "all_updatable_parameter_set",
			input: &Model{
				Description: types.StringValue("Updated description"),
				PlanID:      types.StringValue(uuidOne),
			},
			expected: edge.UpdateInstancePayload{
				Description: new("Updated description"),
				PlanId:      new(uuidOne),
			},
			isValid: true,
		},
		{
			description: "description_null_plan_updated",
			input: &Model{
				Description: types.StringNull(),
				PlanID:      types.StringValue(uuidOne),
			},
			expected: edge.UpdateInstancePayload{
				Description: nil,
				PlanId:      new(uuidOne),
			},
			isValid: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			payload := toUpdatePayload(tt.input)

			diff := cmp.Diff(payload, tt.expected)
			if diff != "" {
				t.Errorf("Payload does not match: %s", diff)
			}
		})
	}
}
