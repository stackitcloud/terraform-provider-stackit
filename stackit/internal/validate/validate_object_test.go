package validate

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestTLSCustomCA(t *testing.T) {
	tlsTypes := map[string]attr.Type{
		"custom_ca":                   types.StringType,
		"enabled":                     types.BoolType,
		"skip_certificate_validation": types.BoolType,
	}

	tests := []struct {
		description string
		value       types.Object
		isValid     bool
	}{
		{
			description: "null object",
			value:       types.ObjectNull(tlsTypes),
			isValid:     true,
		},
		{
			description: "unknown object",
			value:       types.ObjectUnknown(tlsTypes),
			isValid:     true,
		},
		{
			description: "no custom CA",
			value: types.ObjectValueMust(tlsTypes, map[string]attr.Value{
				"custom_ca":                   types.StringNull(),
				"enabled":                     types.BoolNull(),
				"skip_certificate_validation": types.BoolValue(true),
			}),
			isValid: true,
		},
		{
			description: "custom CA with verified TLS",
			value: types.ObjectValueMust(tlsTypes, map[string]attr.Value{
				"custom_ca":                   types.StringValue("pem"),
				"enabled":                     types.BoolValue(true),
				"skip_certificate_validation": types.BoolNull(),
			}),
			isValid: true,
		},
		{
			description: "custom CA with verified TLS, skip explicitly false",
			value: types.ObjectValueMust(tlsTypes, map[string]attr.Value{
				"custom_ca":                   types.StringValue("pem"),
				"enabled":                     types.BoolValue(true),
				"skip_certificate_validation": types.BoolValue(false),
			}),
			isValid: true,
		},
		{
			description: "custom CA, enabled not set",
			value: types.ObjectValueMust(tlsTypes, map[string]attr.Value{
				"custom_ca":                   types.StringValue("pem"),
				"enabled":                     types.BoolNull(),
				"skip_certificate_validation": types.BoolNull(),
			}),
			isValid: false,
		},
		{
			description: "custom CA, enabled false",
			value: types.ObjectValueMust(tlsTypes, map[string]attr.Value{
				"custom_ca":                   types.StringValue("pem"),
				"enabled":                     types.BoolValue(false),
				"skip_certificate_validation": types.BoolNull(),
			}),
			isValid: false,
		},
		{
			description: "custom CA, skip certificate validation",
			value: types.ObjectValueMust(tlsTypes, map[string]attr.Value{
				"custom_ca":                   types.StringValue("pem"),
				"enabled":                     types.BoolValue(true),
				"skip_certificate_validation": types.BoolValue(true),
			}),
			isValid: false,
		},
		{
			description: "custom CA unknown",
			value: types.ObjectValueMust(tlsTypes, map[string]attr.Value{
				"custom_ca":                   types.StringUnknown(),
				"enabled":                     types.BoolNull(),
				"skip_certificate_validation": types.BoolNull(),
			}),
			isValid: true,
		},
		{
			description: "custom CA, enabled unknown",
			value: types.ObjectValueMust(tlsTypes, map[string]attr.Value{
				"custom_ca":                   types.StringValue("pem"),
				"enabled":                     types.BoolUnknown(),
				"skip_certificate_validation": types.BoolNull(),
			}),
			isValid: true,
		},
		{
			description: "custom CA, skip certificate validation unknown",
			value: types.ObjectValueMust(tlsTypes, map[string]attr.Value{
				"custom_ca":                   types.StringValue("pem"),
				"enabled":                     types.BoolValue(true),
				"skip_certificate_validation": types.BoolUnknown(),
			}),
			isValid: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			r := validator.ObjectResponse{}
			TLSCustomCA().ValidateObject(context.Background(), validator.ObjectRequest{
				Path:        path.Root("tls"),
				ConfigValue: tt.value,
			}, &r)

			if !tt.isValid && !r.Diagnostics.HasError() {
				t.Fatalf("Should have failed")
			}

			if tt.isValid && r.Diagnostics.HasError() {
				t.Fatalf("Should not have failed: %v", r.Diagnostics.Errors())
			}
		})
	}
}
