package validate

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stackitcloud/stackit-sdk-go/core/utils"
)

func TestUUID(t *testing.T) {
	tests := []struct {
		description string
		input       string
		isValid     bool
	}{
		{
			description: "ok",
			input:       "cae27bba-c43d-498a-861e-d11d241c4ff8",
			isValid:     true,
		},
		{
			description: "too short",
			input:       "a-b-c-d",
			isValid:     false,
		},
		{
			description: "Empty",
			input:       "",
			isValid:     false,
		},
		{
			description: "not UUID",
			input:       "www-541-%",
			isValid:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			r := validator.StringResponse{}
			UUID().ValidateString(context.Background(), validator.StringRequest{
				ConfigValue: types.StringValue(tt.input),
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

func TestNoUUID(t *testing.T) {
	tests := []struct {
		description string
		input       string
		isValid     bool
	}{
		{
			description: "UUID",
			input:       "cae27bba-c43d-498a-861e-d11d241c4ff8",
			isValid:     false,
		},
		{
			description: "no UUID",
			input:       "a-b-c-d",
			isValid:     true,
		},
		{
			description: "Empty",
			input:       "",
			isValid:     true,
		},
		{
			description: "domain name",
			input:       "www.test.de",
			isValid:     true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			r := validator.StringResponse{}
			NoUUID().ValidateString(context.Background(), validator.StringRequest{
				ConfigValue: types.StringValue(tt.input),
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

func TestIP(t *testing.T) {
	tests := []struct {
		description string
		invalidZero bool
		input       string
		isValid     bool
	}{
		{
			description: "ok IP4",
			invalidZero: false,
			input:       "111.222.111.222",
			isValid:     true,
		},
		{
			description: "ok IP6",
			invalidZero: false,
			input:       "2001:0db8:85a3:08d3::0370:7344",
			isValid:     true,
		},
		{
			description: "too short",
			invalidZero: false,
			input:       "0.1.2",
			isValid:     false,
		},
		{
			description: "Empty",
			invalidZero: false,
			input:       "",
			isValid:     false,
		},
		{
			description: "Not an IP",
			invalidZero: false,
			input:       "for-sure-not-an-IP",
			isValid:     false,
		},
		{
			description: "valid ipv4 zero",
			invalidZero: true,
			input:       "0.0.0.0",
			isValid:     true,
		},
		{
			description: "invalid ipv4 zero",
			invalidZero: false,
			input:       "0.0.0.0",
			isValid:     false,
		},
		{
			description: "valid ipv6 zero",
			invalidZero: true,
			input:       "::",
			isValid:     true,
		},
		{
			description: "valid ipv6 zero short notation",
			invalidZero: true,
			input:       "::0",
			isValid:     true,
		},
		{
			description: "valid ipv6 zero long notation",
			invalidZero: true,
			input:       "0000:0000:0000:0000:0000:0000:0000:0000",
			isValid:     true,
		},
		{
			description: "invalid ipv6 zero short notation",
			invalidZero: false,
			input:       "::",
			isValid:     false,
		},
		{
			description: "invalid ipv6 zero long notation",
			invalidZero: false,
			input:       "0000:0000:0000:0000:0000:0000:0000:0000",
			isValid:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			r := validator.StringResponse{}
			IP(tt.invalidZero).ValidateString(context.Background(), validator.StringRequest{
				ConfigValue: types.StringValue(tt.input),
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

func TestRecordSet(t *testing.T) {
	tests := []struct {
		description string
		record      string
		recordType  string
		isValid     bool
	}{
		{
			description: "A record ok IP4",
			record:      "111.222.111.222",
			recordType:  "A",
			isValid:     true,
		},
		{
			description: "A record fail IP6",
			record:      "2001:0db8:85a3:08d3::0370:7344",
			recordType:  "A",
			isValid:     false,
		},
		{
			description: "A record too short",
			record:      "0.1.2",
			recordType:  "A",
			isValid:     false,
		},
		{
			description: "A record Empty",
			record:      "",
			recordType:  "A",
			isValid:     false,
		},
		{
			description: "A record Not an IP",
			record:      "for-sure-not-an-IP",
			recordType:  "A",
			isValid:     false,
		},
		{
			description: "AAAA record fail IP4",
			record:      "111.222.111.222",
			recordType:  "AAAA",
			isValid:     false,
		},
		{
			description: "AAAA record ok IP6",
			record:      "2001:0db8:85a3:08d3::0370:7344",
			recordType:  "AAAA",
			isValid:     true,
		},
		{
			description: "AAAA record too short",
			record:      "0.1.2",
			recordType:  "AAAA",
			isValid:     false,
		},
		{
			description: "AAAA record Empty",
			record:      "",
			recordType:  "AAAA",
			isValid:     false,
		},
		{
			description: "AAAA record Not an IP",
			record:      "for-sure-not-an-IP",
			recordType:  "AAAA",
			isValid:     false,
		},
		{
			description: "CNAME record Not a Fully Qualified Domain Name",
			record:      "stackit.de",
			recordType:  "CNAME",
			isValid:     false,
		},
		{
			description: "CNAME record ok Fully Qualified Domain Name",
			record:      "stackit.de.",
			recordType:  "CNAME",
			isValid:     true,
		},
		{
			description: "NS record",
			record:      "some-record",
			recordType:  "NS",
			isValid:     true,
		},
		{
			description: "MX record",
			record:      "some-record",
			recordType:  "MX",
			isValid:     true,
		},
		{
			description: "TXT record",
			record:      "some-record",
			recordType:  "TXT",
			isValid:     true,
		},
		{
			description: "ALIAS record",
			record:      "some-record",
			recordType:  "ALIAS",
			isValid:     true,
		},
		{
			description: "DNAME record",
			record:      "some-record",
			recordType:  "DNAME",
			isValid:     true,
		},
		{
			description: "CAA record",
			record:      "some-record",
			recordType:  "CAA",
			isValid:     true,
		},
		{
			description: "random record",
			record:      "some-record",
			recordType:  "random",
			isValid:     true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			r := validator.StringResponse{}
			scheme := tftypes.Object{
				AttributeTypes: map[string]tftypes.Type{
					"type": tftypes.String,
				},
			}
			value := map[string]tftypes.Value{
				"type": tftypes.NewValue(tftypes.String, tt.recordType),
			}
			record := tftypes.NewValue(scheme, value)

			RecordSet().ValidateString(context.Background(), validator.StringRequest{
				Config: tfsdk.Config{
					Schema: schema.Schema{
						Attributes: map[string]schema.Attribute{
							"type": schema.StringAttribute{},
						},
					},
					Raw: record,
				},
				ConfigValue: types.StringValue(tt.record),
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

func TestNoSeparator(t *testing.T) {
	tests := []struct {
		description string
		input       string
		isValid     bool
	}{
		{
			description: "ok",
			input:       "ABCD",
			isValid:     true,
		},
		{
			description: "ok-2",
			input:       "#$%&/()=.;-",
			isValid:     true,
		},
		{
			description: "Empty",
			input:       "",
			isValid:     true,
		},
		{
			description: "not ok",
			input:       "ab,",
			isValid:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			r := validator.StringResponse{}
			NoSeparator().ValidateString(context.Background(), validator.StringRequest{
				ConfigValue: types.StringValue(tt.input),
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

func TestNonLegacyProjectRole(t *testing.T) {
	tests := []struct {
		description string
		input       string
		isValid     bool
	}{
		{
			description: "ok",
			input:       "owner",
			isValid:     true,
		},
		{
			description: "ok-2",
			input:       "reader",
			isValid:     true,
		},
		{
			description: "leagcy-role",
			input:       "project.owner",
			isValid:     false,
		},
		{
			description: "leagcy-role-2",
			input:       "project.admin",
			isValid:     false,
		},
		{
			description: "leagcy-role-3",
			input:       "project.member",
			isValid:     false,
		},
		{
			description: "leagcy-role-4",
			input:       "project.auditor",
			isValid:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			r := validator.StringResponse{}
			NonLegacyProjectRole().ValidateString(context.Background(), validator.StringRequest{
				ConfigValue: types.StringValue(tt.input),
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

func TestMinorVersionNumber(t *testing.T) {
	tests := []struct {
		description string
		input       string
		isValid     bool
	}{
		{
			description: "ok",
			input:       "1.20",
			isValid:     true,
		},
		{
			description: "ok-2",
			input:       "1.3",
			isValid:     true,
		},
		{
			description: "ok-3",
			input:       "10.1",
			isValid:     true,
		},
		{
			description: "Empty",
			input:       "",
			isValid:     false,
		},
		{
			description: "not ok",
			input:       "afssfdfs",
			isValid:     false,
		},
		{
			description: "not ok-major-version",
			input:       "1",
			isValid:     false,
		},
		{
			description: "not ok-patch-version",
			input:       "1.20.1",
			isValid:     false,
		},
		{
			description: "not ok-version",
			input:       "v1.20.1",
			isValid:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			r := validator.StringResponse{}
			MinorVersionNumber().ValidateString(context.Background(), validator.StringRequest{
				ConfigValue: types.StringValue(tt.input),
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

func TestVersionNumber(t *testing.T) {
	tests := []struct {
		description string
		input       string
		isValid     bool
	}{
		{
			description: "ok",
			input:       "1.20",
			isValid:     true,
		},
		{
			description: "ok-2",
			input:       "1.3",
			isValid:     true,
		},
		{
			description: "ok-3",
			input:       "10.1",
			isValid:     true,
		},
		{
			description: "ok-patch-version",
			input:       "1.20.1",
			isValid:     true,
		},
		{
			description: "ok-patch-version-2",
			input:       "1.20.10",
			isValid:     true,
		},
		{
			description: "ok-patch-version-3",
			input:       "10.20.10",
			isValid:     true,
		},
		{
			description: "ok-patch-version-prerelease",
			input:       "1.20.1-alpha",
			isValid:     true,
		},
		{
			description: "ok-patch-version-prerelease-with-dot-separator",
			input:       "1.20.1-alpha.1",
			isValid:     true,
		},
		{
			description: "ok-patch-version-prerelease-without-dot-separator",
			input:       "1.20.1-alpha1.2",
			isValid:     true,
		},
		{
			description: "version-ends-with-dot",
			input:       "1.20.1-alpha.1.",
			isValid:     false,
		},
		{
			description: "Empty",
			input:       "",
			isValid:     false,
		},
		{
			description: "not ok",
			input:       "afssfdfs",
			isValid:     false,
		},
		{
			description: "not ok-major-version",
			input:       "1",
			isValid:     false,
		},
		{
			description: "not ok-version",
			input:       "v1.20.1",
			isValid:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			r := validator.StringResponse{}
			VersionNumber().ValidateString(context.Background(), validator.StringRequest{
				ConfigValue: types.StringValue(tt.input),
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

func TestRFC3339SecondsOnly(t *testing.T) {
	tests := []struct {
		description string
		input       string
		isValid     bool
	}{
		{
			description: "ok",
			input:       "9999-01-02T03:04:05Z",
			isValid:     true,
		},
		{
			description: "ok_2",
			input:       "9999-01-02T03:04:05+06:00",
			isValid:     true,
		},
		{
			description: "empty",
			input:       "",
			isValid:     false,
		},
		{
			description: "not_ok",
			input:       "foo-bar",
			isValid:     false,
		},
		{
			description: "with_sub_seconds",
			input:       "9999-01-02T03:04:05.678Z",
			isValid:     false,
		},
		{
			description: "with_sub_seconds_2",
			input:       "9999-01-02T03:04:05.678+06:00",
			isValid:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			r := validator.StringResponse{}
			RFC3339SecondsOnly().ValidateString(context.Background(), validator.StringRequest{
				ConfigValue: types.StringValue(tt.input),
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

func TestCIDR(t *testing.T) {
	tests := []struct {
		description string
		input       string
		isValid     bool
	}{
		{
			description: "IPv4_block",
			input:       "198.51.100.14/24",
			isValid:     true,
		},
		{
			description: "IPv4_block_2",
			input:       "111.222.111.222/22",
			isValid:     true,
		},
		{
			description: "IPv4_single",
			input:       "198.51.100.14/32",
			isValid:     true,
		},
		{
			description: "IPv4_entire_internet",
			input:       "0.0.0.0/0",
			isValid:     true,
		},
		{
			description: "IPv4_block_invalid",
			input:       "198.51.100.14/33",
			isValid:     false,
		},
		{
			description: "IPv4_no_block",
			input:       "111.222.111.222",
			isValid:     false,
		},
		{
			description: "IPv6_block",
			input:       "2001:db8::/48",
			isValid:     true,
		},
		{
			description: "IPv6_single",
			input:       "2001:0db8:85a3:08d3::0370:7344/128",
			isValid:     true,
		},
		{
			description: "IPv6_all",
			input:       "::/0",
			isValid:     true,
		},
		{
			description: "IPv6_block_invalid",
			input:       "2001:0db8:85a3:08d3::0370:7344/129",
			isValid:     false,
		},
		{
			description: "IPv6_no_block",
			input:       "2001:0db8:85a3:08d3::0370:7344",
			isValid:     false,
		},
		{
			description: "empty",
			input:       "",
			isValid:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			r := validator.StringResponse{}
			CIDR().ValidateString(context.Background(), validator.StringRequest{
				ConfigValue: types.StringValue(tt.input),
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

func TestRrule(t *testing.T) {
	tests := []struct {
		description string
		input       string
		isValid     bool
	}{
		{
			description: "ok",
			input:       "DTSTART;TZID=Europe/Sofia:20200803T023000 RRULE:FREQ=DAILY;INTERVAL=1",
			isValid:     true,
		},
		{
			description: "ok-2",
			input:       "DTSTART;TZID=Europe/Sofia:20200803T023000\nRULE:FREQ=DAILY;INTERVAL=1",
			isValid:     true,
		},
		{
			description: "Empty",
			input:       "",
			isValid:     false,
		},
		{
			description: "not ok",
			input:       "afssfdfs",
			isValid:     false,
		},
		{
			description: "not ok-missing-space-before-rrule",
			input:       "DTSTART;TZID=Europe/Sofia:20200803T023000RRULE:FREQ=DAILY;INTERVAL=1",
			isValid:     false,
		},
		{
			description: "not ok-missing-interval",
			input:       "DTSTART;TZID=Europe/Sofia:20200803T023000 RRULE:FREQ=DAILY;INTERVAL=",
			isValid:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			r := validator.StringResponse{}
			Rrule().ValidateString(context.Background(), validator.StringRequest{
				ConfigValue: types.StringValue(tt.input),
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

func TestFileExists(t *testing.T) {
	tests := []struct {
		description string
		input       string
		isValid     bool
	}{
		{
			description: "ok",
			input:       "testdata/file.txt",
			isValid:     true,
		},
		{
			description: "not ok",
			input:       "testdata/non-existing-file.txt",
			isValid:     false,
		},
		{
			description: "empty",
			input:       "",
			isValid:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			r := validator.StringResponse{}
			FileExists().ValidateString(context.Background(), validator.StringRequest{
				ConfigValue: types.StringValue(tt.input),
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

func TestValidTtlDuration(t *testing.T) {
	tests := []struct {
		description string
		input       string
		isValid     bool
	}{
		{
			description: "valid duration with hours, minutes, and seconds",
			input:       "5h30m40s",
			isValid:     true,
		},
		{
			description: "valid duration with hours only",
			input:       "5h",
			isValid:     true,
		},
		{
			description: "valid duration with hours and minutes",
			input:       "5h30m",
			isValid:     true,
		},
		{
			description: "valid duration with minutes only",
			input:       "30m",
			isValid:     true,
		},
		{
			description: "valid duration with seconds only",
			input:       "30s",
			isValid:     true,
		},
		{
			description: "invalid duration with incorrect unit",
			input:       "30o",
			isValid:     false,
		},
		{
			description: "invalid duration without unit",
			input:       "30",
			isValid:     false,
		},
		{
			description: "invalid duration with invalid letters",
			input:       "30e",
			isValid:     false,
		},
		{
			description: "invalid duration with letters in middle",
			input:       "1h30x",
			isValid:     false,
		},
		{
			description: "empty string",
			input:       "",
			isValid:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			r := validator.StringResponse{}
			va := ValidDurationString()
			va.ValidateString(context.Background(), validator.StringRequest{
				ConfigValue: types.StringValue(tt.input),
			}, &r)

			if !tt.isValid && !r.Diagnostics.HasError() {
				t.Fatalf("Expected validation to fail for input: %v", tt.input)
			}

			if tt.isValid && r.Diagnostics.HasError() {
				t.Fatalf("Expected validation to succeed for input: %v, but got errors: %v", tt.input, r.Diagnostics.Errors())
			}
		})
	}
}

func TestValidNoTrailingNewline(t *testing.T) {
	tests := []struct {
		description string
		input       string
		isValid     bool
	}{
		{
			description: "string with no trailing newline",
			input:       "abc",
			isValid:     true,
		},
		{
			description: "string with trailing \\n",
			input:       "abc\n",
			isValid:     false,
		},
		{
			description: "string with trailing \\r\\n",
			input:       "abc\r\n",
			isValid:     false,
		},
		{
			description: "string with internal newlines but not trailing",
			input:       "abc\ndef\nghi",
			isValid:     true,
		},
		{
			description: "empty string",
			input:       "",
			isValid:     true,
		},
		{
			description: "string that is just \\n",
			input:       "\n",
			isValid:     false,
		},
		{
			description: "string that is just \\r\\n",
			input:       "\r\n",
			isValid:     false,
		},
		{
			description: "string with multiple newlines, trailing",
			input:       "abc\n\n",
			isValid:     false,
		},
		{
			description: "string with newlines but ends with character",
			input:       "abc\ndef\n",
			isValid:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			r := validator.StringResponse{}
			va := ValidNoTrailingNewline()
			va.ValidateString(context.Background(), validator.StringRequest{
				ConfigValue: types.StringValue(tt.input),
			}, &r)

			if !tt.isValid && !r.Diagnostics.HasError() {
				t.Fatalf("Expected validation to fail for input: %q", tt.input)
			}

			if tt.isValid && r.Diagnostics.HasError() {
				t.Fatalf("Expected validation to succeed for input: %q, but got errors: %v", tt.input, r.Diagnostics.Errors())
			}
		})
	}
}

func TestIsLowercased(t *testing.T) {
	tests := []struct {
		description string
		input       string
		wantErr     bool
	}{
		{
			description: "empty",
			input:       "",
		},
		{
			description: "simple lowercase",
			input:       "lowercase",
		},
		{
			description: "lowercase with numbers and symbols",
			input:       "lowercase123!@#",
		},
		{
			description: "uppercase letters",
			input:       "UpperCase",
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			r := validator.StringResponse{}
			IsLowercased().ValidateString(context.Background(), validator.StringRequest{
				ConfigValue: types.StringValue(tt.input),
			}, &r)

			if tt.wantErr && !r.Diagnostics.HasError() {
				t.Fatalf("Expected validation to fail for input: %q", tt.input)
			}

			if !tt.wantErr && r.Diagnostics.HasError() {
				t.Fatalf("Expected validation to succeed for input: %q, but got errors: %v", tt.input, r.Diagnostics.Errors())
			}
		})
	}
}

func TestNoLeadingOrtTrailingWhitespace(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			name:  "empty",
			input: "",
		},
		{
			name:  "valid",
			input: "valid",
		},
		{
			name:  "single char, valid",
			input: "a",
		},
		{
			name:    "leading whitespace",
			input:   " leading",
			wantErr: true,
		},
		{
			name:    "trailing whitespace",
			input:   "trailing ",
			wantErr: true,
		},
		{
			name:    "leading and trailing whitespace",
			input:   " leading and trailing ",
			wantErr: true,
		},
		{
			name:    "single space",
			input:   " ",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r := validator.StringResponse{}
			NoLeadingOrTrailingWhitespace().ValidateString(context.Background(), validator.StringRequest{
				ConfigValue: types.StringValue(tt.input),
			}, &r)

			if tt.wantErr && !r.Diagnostics.HasError() {
				t.Fatalf("Expected validation to fail for input: %q", tt.input)
			}

			if !tt.wantErr && r.Diagnostics.HasError() {
				t.Fatalf("Expected validation to succeed for input: %q, but got errors: %v", tt.input, r.Diagnostics.Errors())
			}
		})
	}
}

func TestOnlyAllowedIfBoolEquals(t *testing.T) {
	tests := []struct {
		description   string
		target        types.Bool
		expectedValue *bool
		isValid       bool
	}{
		{
			description:   "target true, expect true",
			target:        types.BoolValue(true),
			expectedValue: utils.Ptr(true),
			isValid:       true,
		},
		{
			description:   "target false, expect true",
			target:        types.BoolValue(false),
			expectedValue: utils.Ptr(true),
			isValid:       false,
		},
		{
			description:   "target false, expect false",
			target:        types.BoolValue(false),
			expectedValue: utils.Ptr(false),
			isValid:       true,
		},
		{
			description:   "target true, expect false",
			target:        types.BoolValue(true),
			expectedValue: utils.Ptr(false),
			isValid:       false,
		},
		{
			description:   "target unknown, expect true",
			target:        types.BoolUnknown(),
			expectedValue: utils.Ptr(true),
			isValid:       true,
		},
		{
			description:   "target unknown, expect false",
			target:        types.BoolUnknown(),
			expectedValue: utils.Ptr(false),
			isValid:       true,
		},
		{
			description:   "target null, expect true",
			target:        types.BoolNull(),
			expectedValue: utils.Ptr(true),
			isValid:       true,
		},
		{
			description:   "target null, expect false",
			target:        types.BoolNull(),
			expectedValue: utils.Ptr(false),
			isValid:       true,
		},
		{
			description:   "target true, expect nil",
			target:        types.BoolValue(true),
			expectedValue: nil,
			isValid:       true,
		},
		{
			description:   "target false, expect nil",
			target:        types.BoolValue(false),
			expectedValue: nil,
			isValid:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			ctx := context.Background()

			boolVal, err := tt.target.ToTerraformValue(ctx)
			if err != nil {
				t.Fatalf("Failed to convert bool to tftypes.Value: %s", err)
			}

			objType := tftypes.Object{
				AttributeTypes: map[string]tftypes.Type{
					"target_bool": tftypes.Bool,
				},
			}
			rawConfig := tftypes.NewValue(objType, map[string]tftypes.Value{
				"target_bool": boolVal,
			})

			req := validator.StringRequest{
				Path:           path.Root("my_string"),
				PathExpression: path.MatchRoot("my_string"),
				ConfigValue:    types.StringValue("example_string"),
				Config: tfsdk.Config{
					Raw: rawConfig,
					Schema: schema.Schema{
						Attributes: map[string]schema.Attribute{
							"target_bool": schema.BoolAttribute{},
						},
					},
				},
			}

			resp := &validator.StringResponse{}

			OnlyAllowedIfBoolEquals(path.MatchRoot("target_bool"), tt.expectedValue).ValidateString(ctx, req, resp)

			if tt.isValid {
				if resp.Diagnostics.HasError() {
					t.Fatalf("did not expect validation error, got: %v", resp.Diagnostics)
				}
			} else {
				hasExpectedError := false

				for _, diag := range resp.Diagnostics {
					if diag.Summary() == "Attribute can not be set" {
						hasExpectedError = true
					} else {
						t.Fatalf("expected validation error, got %q", diag.Summary())
					}
				}

				if !hasExpectedError {
					t.Fatalf("expected 'Attribute can not be set' error, got: %v", resp.Diagnostics)
				}
			}
		})
	}
}
