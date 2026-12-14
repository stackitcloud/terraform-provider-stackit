package validate

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestLabelValidators(t *testing.T) {
	tests := []struct {
		description string
		input       map[string]attr.Value
		isValid     bool
	}{
		{
			description: "ok",
			input: map[string]attr.Value{
				"foo": types.StringValue("bar"),
			},
			isValid: true,
		},
		{
			description: "all valid characters",
			input: map[string]attr.Value{
				"abcdefghijklmnopqrstuvwxyz-_.0123456789": types.StringValue("abcdefghijklmnopqrstuvwxyz-_.0123456789"),
			},
			isValid: true,
		},
		{
			description: "invalid character in key",
			input: map[string]attr.Value{
				"foo!1": types.StringValue("bar"),
			},
			isValid: false,
		},
		{
			description: "invalid start in key",
			input: map[string]attr.Value{
				"_foo": types.StringValue("bar"),
			},
			isValid: false,
		},
		{
			description: "invalid end in key",
			input: map[string]attr.Value{
				"foo_": types.StringValue("bar"),
			},
			isValid: false,
		},
		{
			description: "invalid character in value",
			input: map[string]attr.Value{
				"foo": types.StringValue("bar!1"),
			},
			isValid: false,
		},
		{
			description: "invalid start in value",
			input: map[string]attr.Value{
				"foo": types.StringValue("_bar"),
			},
			isValid: false,
		},
		{
			description: "invalid end in value",
			input: map[string]attr.Value{
				"foo": types.StringValue("bar_"),
			},
			isValid: false,
		},
		{
			description: "Max key length",
			input: map[string]attr.Value{
				"123456789012345678901234567890123456789012345678901234567890123": types.StringValue("bar"),
			},
			isValid: true,
		},
		{
			description: "Min key length",
			input: map[string]attr.Value{
				"1": types.StringValue("bar"),
			},
			isValid: true,
		},
		{
			description: "Key too long",
			input: map[string]attr.Value{
				"1234567890123456789012345678901234567890123456789012345678901234": types.StringValue("bar"),
			},
			isValid: false,
		},
		{
			description: "Key too short",
			input: map[string]attr.Value{
				"": types.StringValue("bar"),
			},
			isValid: false,
		},
		{
			description: "Max value length",
			input: map[string]attr.Value{
				"foo": types.StringValue("123456789012345678901234567890123456789012345678901234567890123"),
			},
			isValid: true,
		},
		{
			description: "Empty value",
			input: map[string]attr.Value{
				"foo": types.StringValue(""),
			},
			isValid: true,
		},
		{
			description: "Value too long",
			input: map[string]attr.Value{
				"foo": types.StringValue("1234567890123456789012345678901234567890123456789012345678901234"),
			},
			isValid: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			r := validator.MapResponse{}

			value, _ := types.MapValue(types.StringType, tt.input)

			for _, LabelValidator := range LabelValidators() {
				LabelValidator.ValidateMap(context.Background(), validator.MapRequest{
					ConfigValue: value,
				}, &r)
			}

			if !tt.isValid && !r.Diagnostics.HasError() {
				t.Fatalf("Should have failed")
			}

			if tt.isValid && r.Diagnostics.HasError() {
				t.Fatalf("Should not have failed: %v", r.Diagnostics.Errors())
			}
		})
	}
}
