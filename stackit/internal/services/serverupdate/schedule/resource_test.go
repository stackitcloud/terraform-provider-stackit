package schedule

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/types"
	serverupdate "github.com/stackitcloud/stackit-sdk-go/services/serverupdate/v2api"
)

func TestMapFields(t *testing.T) {
	const testRegion = "region"

	tests := []struct {
		description string
		input       *serverupdate.UpdateSchedule
		region      string
		expected    Model
		isValid     bool
	}{
		{
			description: "default_values",
			input: &serverupdate.UpdateSchedule{
				Id: 5,
			},
			region: testRegion,
			expected: Model{
				ID:                types.StringValue("project_uid,region,server_uid,5"),
				ProjectId:         types.StringValue("project_uid"),
				ServerId:          types.StringValue("server_uid"),
				UpdateScheduleId:  types.Int32Value(5),
				Region:            types.StringValue(testRegion),
				Name:              types.StringValue(""),
				Rrule:             types.StringValue(""),
				Enabled:           types.BoolValue(false),
				MaintenanceWindow: types.Int32Value(0),
			},
			isValid: true,
		},
		{
			description: "simple_values",
			input: &serverupdate.UpdateSchedule{
				Id:                5,
				Enabled:           true,
				Name:              "update_schedule_name_1",
				Rrule:             "DTSTART;TZID=Europe/Sofia:20200803T023000 RRULE:FREQ=DAILY;INTERVAL=1",
				MaintenanceWindow: 1,
			},
			region: testRegion,
			expected: Model{
				ServerId:          types.StringValue("server_uid"),
				ProjectId:         types.StringValue("project_uid"),
				UpdateScheduleId:  types.Int32Value(5),
				ID:                types.StringValue("project_uid,region,server_uid,5"),
				Name:              types.StringValue("update_schedule_name_1"),
				Rrule:             types.StringValue("DTSTART;TZID=Europe/Sofia:20200803T023000 RRULE:FREQ=DAILY;INTERVAL=1"),
				Enabled:           types.BoolValue(true),
				MaintenanceWindow: types.Int32Value(1),
				Region:            types.StringValue(testRegion),
			},
			isValid: true,
		},
		{
			description: "nil_response",
			input:       nil,
			region:      testRegion,
			expected:    Model{},
			isValid:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			state := &Model{
				ProjectId: tt.expected.ProjectId,
				ServerId:  tt.expected.ServerId,
			}

			err := mapFields(tt.input, state, tt.region)
			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}

			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}

			if tt.isValid {
				diff := cmp.Diff(state, &tt.expected)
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
		expected    *serverupdate.CreateUpdateSchedulePayload
		isValid     bool
	}{
		{
			description: "default_values",
			input:       &Model{},
			expected:    &serverupdate.CreateUpdateSchedulePayload{},
			isValid:     true,
		},
		{
			description: "simple_values",
			input: &Model{
				Name:              types.StringValue("name"),
				Enabled:           types.BoolValue(true),
				Rrule:             types.StringValue("DTSTART;TZID=Europe/Sofia:20200803T023000 RRULE:FREQ=DAILY;INTERVAL=1"),
				MaintenanceWindow: types.Int32Value(1),
			},
			expected: &serverupdate.CreateUpdateSchedulePayload{
				Name:              "name",
				Enabled:           true,
				Rrule:             "DTSTART;TZID=Europe/Sofia:20200803T023000 RRULE:FREQ=DAILY;INTERVAL=1",
				MaintenanceWindow: 1,
			},
			isValid: true,
		},
		{
			description: "null_fields_and_int_conversions",
			input: &Model{
				Name:  types.StringValue(""),
				Rrule: types.StringValue(""),
			},
			expected: &serverupdate.CreateUpdateSchedulePayload{
				Name:  "",
				Rrule: "",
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
		expected    *serverupdate.UpdateUpdateSchedulePayload
		isValid     bool
	}{
		{
			description: "default_values",
			input:       &Model{},
			expected:    &serverupdate.UpdateUpdateSchedulePayload{},
			isValid:     true,
		},
		{
			description: "simple_values",
			input: &Model{
				Name:              types.StringValue("name"),
				Enabled:           types.BoolValue(true),
				Rrule:             types.StringValue("DTSTART;TZID=Europe/Sofia:20200803T023000 RRULE:FREQ=DAILY;INTERVAL=1"),
				MaintenanceWindow: types.Int32Value(1),
			},
			expected: &serverupdate.UpdateUpdateSchedulePayload{
				Name:              "name",
				Enabled:           true,
				Rrule:             "DTSTART;TZID=Europe/Sofia:20200803T023000 RRULE:FREQ=DAILY;INTERVAL=1",
				MaintenanceWindow: 1,
			},
			isValid: true,
		},
		{
			description: "null_fields_and_int_conversions",
			input: &Model{
				Name:  types.StringValue(""),
				Rrule: types.StringValue(""),
			},
			expected: &serverupdate.UpdateUpdateSchedulePayload{
				Name:  "",
				Rrule: "",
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
