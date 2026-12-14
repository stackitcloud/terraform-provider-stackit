package enable

import (
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/types"
	serverbackup "github.com/stackitcloud/stackit-sdk-go/services/serverbackup/v2api"
)

func TestDataMapFields(t *testing.T) {
	const testRegion = "eu01"

	id := fmt.Sprintf("%s,%s,%s", "pid", "sid", testRegion)

	tests := []struct {
		description string
		input       *serverbackup.GetBackupServiceResponse
		expected    DataModel
		isValid     bool
	}{
		{
			description: "default_values",
			input:       &serverbackup.GetBackupServiceResponse{},
			expected: DataModel{
				Id:        types.StringValue(id),
				ProjectId: types.StringValue("pid"),
				ServerId:  types.StringValue("sid"),
				Region:    types.StringValue("eu01"),
			},
			isValid: true,
		},
		{
			description: "simple_values",
			input: &serverbackup.GetBackupServiceResponse{
				Enabled: new(true),
			},
			expected: DataModel{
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
			expected:    DataModel{},
			isValid:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			model := &DataModel{
				ProjectId: tt.expected.ProjectId,
				ServerId:  tt.expected.ServerId,
			}

			err := mapDataFields(tt.input, model, "eu01")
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
