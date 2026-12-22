package validate

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

// Object validator factory
type ObjectValidator struct {
	description         string
	markdownDescription string
	validate            ObjectValidationFn
}

type ObjectValidationFn func(context.Context, validator.ObjectRequest, *validator.ObjectResponse)

var _ = validator.Object(&ObjectValidator{})

func (v *ObjectValidator) Description(_ context.Context) string {
	return v.description
}

func (v *ObjectValidator) MarkdownDescription(_ context.Context) string {
	return v.markdownDescription
}

func (v *ObjectValidator) ValidateObject(ctx context.Context, req validator.ObjectRequest, resp *validator.ObjectResponse) { // nolint:gocritic // function signature required by Terraform
	if req.ConfigValue.IsUnknown() || req.ConfigValue.IsNull() {
		return
	}

	v.validate(ctx, req, resp)
}

// TLSCustomCA returns an object validator for (Load Balancer) TLS config objects consisting of the attributes
// `enabled`, `skip_certificate_validation` and `custom_ca`. If `custom_ca` is set, it ensures that
// `enabled` is true and `skip_certificate_validation` is not true.
// Unknown values are not validated, as they can only be checked once they are known.
func TLSCustomCA() *ObjectValidator {
	description := "`custom_ca` requires `enabled = true` and `skip_certificate_validation = false`"

	return &ObjectValidator{
		description:         description,
		markdownDescription: description,
		validate: func(_ context.Context, req validator.ObjectRequest, resp *validator.ObjectResponse) {
			attrs := req.ConfigValue.Attributes()

			customCA, ok := attrs["custom_ca"].(basetypes.StringValue)
			if !ok || customCA.IsNull() || customCA.IsUnknown() {
				return
			}

			enabled, ok := attrs["enabled"].(basetypes.BoolValue)
			if !ok || enabled.IsUnknown() {
				return
			}

			skipCertValidation, ok := attrs["skip_certificate_validation"].(basetypes.BoolValue)
			if !ok || skipCertValidation.IsUnknown() {
				return
			}

			// null values in the config mean the default (false) applies
			if !enabled.ValueBool() || skipCertValidation.ValueBool() {
				resp.Diagnostics.AddAttributeError(
					req.Path.AtName("custom_ca"),
					"Invalid TLS configuration",
					"`custom_ca` requires `enabled = true` and `skip_certificate_validation = false`.",
				)
			}
		},
	}
}
