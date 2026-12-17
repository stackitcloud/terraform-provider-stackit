package enable

import (
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/stackitcloud/stackit-sdk-go/core/utils"
	serverupdate "github.com/stackitcloud/stackit-sdk-go/services/serverupdate/v2api"
)

func TestMapFields(t *testing.T) {
	const testRegion = "eu01"

	id := fmt.Sprintf("%s,%s,%s", "pid", "sid", testRegion)

	tests := []struct {
		description string
		input       *serverupdate.GetUpdateServiceResponse
		expected    Model
		isValid     bool
	}{
		{
			description: "default_values",
			input:       &serverupdate.GetUpdateServiceResponse{},
			expected: Model{
				Id:        types.StringValue(id),
				ProjectId: types.StringValue("pid"),
				ServerId:  types.StringValue("sid"),
				Region:    types.StringValue("eu01"),
			},
			isValid: true,
		},
		{
			description: "simple_values",
			input: &serverupdate.GetUpdateServiceResponse{
				Enabled: utils.Ptr(true),
			},
			expected: Model{
				Id:        types.StringValue(id),
				ProjectId: types.StringValue("pid"),
				ServerId:  types.StringValue("sid"),
				Region:    types.StringValue("eu01"),
				Enabled:   types.BoolValue(true),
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
			model := &Model{
				ProjectId: tt.expected.ProjectId,
				ServerId:  tt.expected.ServerId,
			}

			err := mapFields(tt.input, model, "eu01")
			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}

			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}

			if tt.isValid {
				diff := cmp.Diff(model, &tt.expected)
				if diff != "" {
					t.Fatalf("Data does not match: %s", diff)
				}
			}
		})
	}
}
