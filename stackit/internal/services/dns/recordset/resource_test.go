package dns

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	dns "github.com/stackitcloud/stackit-sdk-go/services/dns/v1api"
)

func TestMapFields(t *testing.T) {
	tests := []struct {
		description string
		state       Model
		input       *dns.RecordSetResponse
		expected    Model
		isValid     bool
	}{
		{
			description: "default_values",
			state: Model{
				ProjectId: types.StringValue("pid"),
				ZoneId:    types.StringValue("zid"),
				Name:      types.StringValue("rname"),
			},
			input: &dns.RecordSetResponse{
				Rrset: dns.RecordSet{
					Id:   "rid",
					Name: "rname",
					Ttl:  120,
				},
			},
			expected: Model{
				Id:          types.StringValue("pid,zid,rid"),
				RecordSetId: types.StringValue("rid"),
				ZoneId:      types.StringValue("zid"),
				ProjectId:   types.StringValue("pid"),
				Active:      types.BoolNull(),
				Comment:     types.StringNull(),
				Error:       types.StringNull(),
				Name:        types.StringValue("rname"),
				FQDN:        types.StringValue("rname"),
				Records:     types.ListNull(types.StringType),
				State:       types.StringValue(""),
				TTL:         types.Int32Value(120),
				Type:        types.StringValue(""),
			},
			isValid: true,
		},
		{
			description: "simple_values",
			state: Model{
				ProjectId: types.StringValue("pid"),
				ZoneId:    types.StringValue("zid"),
			},
			input: &dns.RecordSetResponse{
				Rrset: dns.RecordSet{
					Id:      "rid",
					Active:  new(true),
					Comment: new("comment"),
					Error:   new("error"),
					Name:    "name",
					Records: []dns.Record{
						{Content: "record_1"},
						{Content: "record_2"},
					},
					State: dns.RECORDSETSTATE_CREATING,
					Ttl:   1,
					Type:  "A",
				},
			},
			expected: Model{
				Id:          types.StringValue("pid,zid,rid"),
				RecordSetId: types.StringValue("rid"),
				ZoneId:      types.StringValue("zid"),
				ProjectId:   types.StringValue("pid"),
				Active:      types.BoolValue(true),
				Comment:     types.StringValue("comment"),
				Error:       types.StringValue("error"),
				Name:        types.StringValue("name"),
				FQDN:        types.StringValue("name"),
				Records: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("record_1"),
					types.StringValue("record_2"),
				}),
				State: types.StringValue(string(dns.RECORDSETSTATE_CREATING)),
				TTL:   types.Int32Value(1),
				Type:  types.StringValue("A"),
			},
			isValid: true,
		},
		{
			description: "unordered_records",
			state: Model{
				ProjectId: types.StringValue("pid"),
				ZoneId:    types.StringValue("zid"),
				Records: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("record_2"),
					types.StringValue("record_1"),
				}),
			},
			input: &dns.RecordSetResponse{
				Rrset: dns.RecordSet{
					Id:      "rid",
					Active:  new(true),
					Comment: new("comment"),
					Error:   new("error"),
					Name:    "name",
					Records: []dns.Record{
						{Content: "record_1"},
						{Content: "record_2"},
					},
					State: dns.RECORDSETSTATE_CREATING,
					Ttl:   1,
					Type:  "A",
				},
			},
			expected: Model{
				Id:          types.StringValue("pid,zid,rid"),
				RecordSetId: types.StringValue("rid"),
				ZoneId:      types.StringValue("zid"),
				ProjectId:   types.StringValue("pid"),
				Active:      types.BoolValue(true),
				Comment:     types.StringValue("comment"),
				Error:       types.StringValue("error"),
				Name:        types.StringValue("name"),
				FQDN:        types.StringValue("name"),
				Records: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("record_2"),
					types.StringValue("record_1"),
				}),
				State: types.StringValue(string(dns.RECORDSETSTATE_CREATING)),
				TTL:   types.Int32Value(1),
				Type:  types.StringValue("A"),
			},
			isValid: true,
		},
		{
			description: "null_fields_and_int_conversions",
			state: Model{
				ProjectId: types.StringValue("pid"),
				ZoneId:    types.StringValue("zid"),
				Name:      types.StringValue("other-name"),
			},
			input: &dns.RecordSetResponse{
				Rrset: dns.RecordSet{
					Id:      "rid",
					Active:  nil,
					Comment: nil,
					Error:   nil,
					Name:    "name",
					Records: nil,
					State:   dns.RECORDSETSTATE_CREATING,
					Ttl:     2123456789,
					Type:    "A",
				},
			},
			expected: Model{
				Id:          types.StringValue("pid,zid,rid"),
				RecordSetId: types.StringValue("rid"),
				ZoneId:      types.StringValue("zid"),
				ProjectId:   types.StringValue("pid"),
				Active:      types.BoolNull(),
				Comment:     types.StringNull(),
				Error:       types.StringNull(),
				Name:        types.StringValue("other-name"),
				FQDN:        types.StringValue("name"),
				Records:     types.ListNull(types.StringType),
				State:       types.StringValue(string(dns.RECORDSETSTATE_CREATING)),
				TTL:         types.Int32Value(2123456789),
				Type:        types.StringValue("A"),
			},
			isValid: true,
		},
		{
			description: "nil_response",
			state: Model{
				ProjectId: types.StringValue("pid"),
				ZoneId:    types.StringValue("zid"),
			},
			input:    nil,
			expected: Model{},
			isValid:  false,
		},
		{
			description: "no_resource_id",
			state: Model{
				ProjectId: types.StringValue("pid"),
				ZoneId:    types.StringValue("zid"),
			},
			input:    &dns.RecordSetResponse{},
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
		expected    *dns.CreateRecordSetPayload
		isValid     bool
	}{
		{
			description: "default values",
			input:       &Model{},
			expected: &dns.CreateRecordSetPayload{
				Records: []dns.RecordPayload{},
			},
			isValid: true,
		},
		{
			description: "simple_values",
			input: &Model{
				Comment: types.StringValue("comment"),
				Name:    types.StringValue("name"),
				Records: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("record_1"),
					types.StringValue("record_2"),
				}),
				TTL:  types.Int32Value(1),
				Type: types.StringValue("A"),
			},
			expected: &dns.CreateRecordSetPayload{
				Comment: new("comment"),
				Name:    "name",
				Records: []dns.RecordPayload{
					{Content: "record_1"},
					{Content: "record_2"},
				},
				Ttl:  new(int32(1)),
				Type: "A",
			},
			isValid: true,
		},
		{
			description: "null_fields_and_int_conversions",
			input: &Model{
				Comment: types.StringNull(),
				Name:    types.StringValue(""),
				Records: types.ListValueMust(types.StringType, nil),
				TTL:     types.Int32Value(2123456789),
				Type:    types.StringValue("A"),
			},
			expected: &dns.CreateRecordSetPayload{
				Comment: nil,
				Name:    "",
				Records: []dns.RecordPayload{},
				Ttl:     new(int32(2123456789)),
				Type:    "A",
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

func TestToUpdatePayload(t *testing.T) {
	tests := []struct {
		description string
		input       *Model
		expected    *dns.PartialUpdateRecordSetPayload
		isValid     bool
	}{
		{
			description: "default_values",
			input:       &Model{},
			expected: &dns.PartialUpdateRecordSetPayload{
				Records: []dns.RecordPayload{},
			},
			isValid: true,
		},
		{
			description: "simple_values",
			input: &Model{
				Comment: types.StringValue("comment"),
				Name:    types.StringValue("name"),
				Records: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("record_1"),
					types.StringValue("record_2"),
				}),
				TTL: types.Int32Value(1),
			},
			expected: &dns.PartialUpdateRecordSetPayload{
				Comment: new("comment"),
				Name:    new("name"),
				Records: []dns.RecordPayload{
					{Content: "record_1"},
					{Content: "record_2"},
				},
				Ttl: new(int32(1)),
			},
			isValid: true,
		},
		{
			description: "null_fields_and_int_conversions",
			input: &Model{
				Comment: types.StringNull(),
				Name:    types.StringValue(""),
				Records: types.ListValueMust(types.StringType, nil),
				TTL:     types.Int32Value(2123456789),
			},
			expected: &dns.PartialUpdateRecordSetPayload{
				Comment: nil,
				Name:    new(""),
				Records: []dns.RecordPayload{},
				Ttl:     new(int32(2123456789)),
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
			output, err := toUpdatePayload(tt.input)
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
