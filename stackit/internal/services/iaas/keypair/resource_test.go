package keypair

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	iaas "github.com/stackitcloud/stackit-sdk-go/services/iaas/v2api"
)

func TestMapFields(t *testing.T) {
	tests := []struct {
		description string
		state       Model
		input       *iaas.Keypair
		expected    Model
		isValid     bool
	}{
		{
			description: "default_values",
			state: Model{
				Name: types.StringValue("name"),
			},
			input: &iaas.Keypair{
				Name: new("name"),
			},
			expected: Model{
				Id:          types.StringValue("name"),
				Name:        types.StringValue("name"),
				PublicKey:   types.StringValue(""),
				Fingerprint: types.StringNull(),
				Labels:      types.MapNull(types.StringType),
			},
			isValid: true,
		},
		{
			description: "simple_values",
			state: Model{
				Name: types.StringValue("name"),
			},
			input: &iaas.Keypair{
				Name:        new("name"),
				PublicKey:   "public_key",
				Fingerprint: new("fingerprint"),
				Labels: map[string]any{
					"key": "value",
				},
			},
			expected: Model{
				Id:          types.StringValue("name"),
				Name:        types.StringValue("name"),
				PublicKey:   types.StringValue("public_key"),
				Fingerprint: types.StringValue("fingerprint"),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"key": types.StringValue("value"),
				}),
			},
			isValid: true,
		},
		{
			description: "empty_labels",
			state: Model{
				Name: types.StringValue("name"),
			},
			input: &iaas.Keypair{
				Name:        new("name"),
				PublicKey:   "public_key",
				Fingerprint: new("fingerprint"),
				Labels:      map[string]any{},
			},
			expected: Model{
				Id:          types.StringValue("name"),
				Name:        types.StringValue("name"),
				PublicKey:   types.StringValue("public_key"),
				Fingerprint: types.StringValue("fingerprint"),
				Labels:      types.MapNull(types.StringType),
			},
			isValid: true,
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
			state:       Model{},
			input: &iaas.Keypair{
				PublicKey:   "public_key",
				Fingerprint: new("fingerprint"),
				Labels:      map[string]any{},
			},
			expected: Model{},
			isValid:  false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := mapFields(context.Background(), tt.input, &tt.state)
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
		expected    *iaas.CreateKeyPairPayload
		isValid     bool
	}{
		{
			description: "default_ok",
			input: &Model{
				Name:      types.StringValue("name"),
				PublicKey: types.StringValue("public_key"),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"key1": types.StringValue("value1"),
					"key2": types.StringValue("value2"),
				}),
			},
			expected: &iaas.CreateKeyPairPayload{
				Name:      new("name"),
				PublicKey: "public_key",
				Labels: map[string]any{
					"key1": "value1",
					"key2": "value2",
				},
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
				diff := cmp.Diff(output, tt.expected, cmp.AllowUnexported(iaas.NullableString{}))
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
		expected    *iaas.UpdateKeyPairPayload
		isValid     bool
	}{
		{
			description: "default_ok",
			input: &Model{
				Name:      types.StringValue("name"),
				PublicKey: types.StringValue("public_key"),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"key1": types.StringValue("value1"),
					"key2": types.StringValue("value2"),
				}),
			},
			expected: &iaas.UpdateKeyPairPayload{
				Labels: map[string]any{
					"key1": "value1",
					"key2": "value2",
				},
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
