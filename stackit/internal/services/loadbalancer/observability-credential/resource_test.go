package loadbalancer

import (
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/types"
	loadbalancer "github.com/stackitcloud/stackit-sdk-go/services/loadbalancer/v2api"
)

func TestToCreatePayload(t *testing.T) {
	tests := []struct {
		description string
		input       *Model
		expected    *loadbalancer.CreateCredentialsPayload
		isValid     bool
	}{
		{
			description: "default_values_ok",
			input:       &Model{},
			expected: &loadbalancer.CreateCredentialsPayload{
				DisplayName: nil,
				Username:    nil,
				Password:    nil,
			},
			isValid: true,
		},
		{
			description: "simple_values_ok",
			input: &Model{
				DisplayName: types.StringValue("display_name"),
				Username:    types.StringValue("username"),
				Password:    types.StringValue("password"),
			},
			expected: &loadbalancer.CreateCredentialsPayload{
				DisplayName: new("display_name"),
				Username:    new("username"),
				Password:    new("password"),
			},
			isValid: true,
		},
		{
			description: "nil_model",
			input:       nil,
			expected:    nil,
			isValid:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			output, err := toCreatePayload(tt.input)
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

func TestMapFields(t *testing.T) {
	const testRegion = "eu01"

	id := fmt.Sprintf("%s,%s,%s", "pid", testRegion, "credentials_ref")

	tests := []struct {
		description string
		input       *loadbalancer.CredentialsResponse
		region      string
		expected    *Model
		isValid     bool
	}{
		{
			description: "default_values_ok",
			input: &loadbalancer.CredentialsResponse{
				CredentialsRef: new("credentials_ref"),
				Username:       new("username"),
			},
			region: testRegion,
			expected: &Model{
				Id:             types.StringValue(id),
				ProjectId:      types.StringValue("pid"),
				CredentialsRef: types.StringValue("credentials_ref"),
				Username:       types.StringValue("username"),
				Region:         types.StringValue(testRegion),
			},
			isValid: true,
		},

		{
			description: "simple_values_ok",
			input: &loadbalancer.CredentialsResponse{
				CredentialsRef: new("credentials_ref"),
				DisplayName:    new("display_name"),
				Username:       new("username"),
			},
			region: testRegion,
			expected: &Model{
				Id:             types.StringValue(id),
				ProjectId:      types.StringValue("pid"),
				CredentialsRef: types.StringValue("credentials_ref"),
				DisplayName:    types.StringValue("display_name"),
				Username:       types.StringValue("username"),
				Region:         types.StringValue(testRegion),
			},
			isValid: true,
		},
		{
			description: "nil_response",
			input:       nil,
			region:      testRegion,
			expected:    &Model{},
			isValid:     false,
		},
		{
			description: "no_username",
			input: &loadbalancer.CredentialsResponse{
				CredentialsRef: new("credentials_ref"),
				DisplayName:    new("display_name"),
			},
			region:   testRegion,
			expected: &Model{},
			isValid:  false,
		},
		{
			description: "no_credentials_ref",
			input: &loadbalancer.CredentialsResponse{
				DisplayName: new("display_name"),
				Username:    new("username"),
			},
			region:   testRegion,
			expected: &Model{},
			isValid:  false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			model := &Model{
				ProjectId: tt.expected.ProjectId,
			}

			err := mapFields(tt.input, model, tt.region)
			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}

			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}

			if tt.isValid {
				diff := cmp.Diff(model, tt.expected)
				if diff != "" {
					t.Fatalf("Data does not match: %s", diff)
				}
			}
		})
	}
}
