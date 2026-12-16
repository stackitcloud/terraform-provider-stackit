package instance

import (
	"context"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	logs "github.com/stackitcloud/stackit-sdk-go/services/logs/v1api"
)

var testTime = time.Now()

func fixtureInstance(mods ...func(instance *logs.LogsInstance)) *logs.LogsInstance {
	instance := &logs.LogsInstance{
		Id:      "iid",
		Created: testTime,
		Status:  "active",
	}
	for _, mod := range mods {
		mod(instance)
	}

	return instance
}

func fixtureModel(mods ...func(model *Model)) *Model {
	model := &Model{
		ID:            types.StringValue("pid,rid,iid"),
		InstanceID:    types.StringValue("iid"),
		Region:        types.StringValue("rid"),
		ProjectID:     types.StringValue("pid"),
		ACL:           types.ListNull(types.StringType),
		Created:       types.StringValue(testTime.String()),
		DatasourceURL: types.String{},
		Description:   types.String{},
		DisplayName:   types.String{},
		IngestOTLPURL: types.String{},
		IngestURL:     types.String{},
		QueryRangeURL: types.String{},
		QueryURL:      types.String{},
		RetentionDays: types.Int32{},
		Status:        types.StringValue("active"),
		Labels:        types.MapNull(types.StringType),
	}
	for _, mod := range mods {
		mod(model)
	}

	return model
}

func TestMapFields(t *testing.T) {
	tests := []struct {
		description string
		input       *logs.LogsInstance
		expected    *Model
		wantErr     bool
	}{
		{
			description: "min values",
			input: fixtureInstance(func(instance *logs.LogsInstance) {
				instance.DisplayName = "display-name"
				instance.RetentionDays = 30
			}),
			expected: fixtureModel(func(model *Model) {
				model.DisplayName = types.StringValue("display-name")
				model.RetentionDays = types.Int32Value(30)
			}),
		},
		{
			description: "max values",
			input: fixtureInstance(func(instance *logs.LogsInstance) {
				instance.Acl = []string{"acl-entry-1", "acl-entry-2"}
				instance.DatasourceUrl = new("datasource-url")
				instance.Description = new("description")
				instance.DisplayName = "display-name"
				instance.IngestOtlpUrl = new("ingest-otlp-url")
				instance.IngestUrl = new("ingest-url")
				instance.QueryRangeUrl = new("query-range-url")
				instance.QueryUrl = new("query-url")
				instance.RetentionDays = int32(7)
				instance.Labels = &map[string]string{"key": "value"}
			}),
			expected: fixtureModel(func(model *Model) {
				model.ACL = types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("acl-entry-1"),
					types.StringValue("acl-entry-2"),
				})
				model.DatasourceURL = types.StringValue("datasource-url")
				model.Description = types.StringValue("description")
				model.DisplayName = types.StringValue("display-name")
				model.IngestOTLPURL = types.StringValue("ingest-otlp-url")
				model.IngestURL = types.StringValue("ingest-url")
				model.QueryRangeURL = types.StringValue("query-range-url")
				model.QueryURL = types.StringValue("query-url")
				model.RetentionDays = types.Int32Value(7)
				model.Labels = types.MapValueMust(types.StringType, map[string]attr.Value{"key": types.StringValue("value")})
			}),
		},
		{
			description: "empty labels in state stay empty",
			input: fixtureInstance(func(instance *logs.LogsInstance) {
				instance.DisplayName = "display-name"
				instance.RetentionDays = 30
			}),
			expected: fixtureModel(func(model *Model) {
				model.DisplayName = types.StringValue("display-name")
				model.RetentionDays = types.Int32Value(30)
				model.Labels = types.MapValueMust(types.StringType, map[string]attr.Value{})
			}),
		},
		{
			description: "nil input",
			wantErr:     true,
			expected:    fixtureModel(),
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			state := &Model{
				ProjectID: tt.expected.ProjectID,
				Region:    tt.expected.Region,
				Labels:    tt.expected.Labels,
			}

			err := mapFields(context.Background(), tt.input, state)
			if tt.wantErr && err == nil {
				t.Fatalf("Should have failed")
			}

			if !tt.wantErr && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}

			if !tt.wantErr {
				diff := cmp.Diff(state, tt.expected)
				if diff != "" {
					t.Fatalf("Data does not match: %s", diff)
				}
			}
		})
	}
}

func TestToCreatePayload(t *testing.T) {
	tests := []struct {
		description    string
		model          *Model
		expected       *logs.CreateLogsInstancePayload
		wantErrMessage string
	}{
		{
			description: "min values",
			model:       fixtureModel(),
			expected: &logs.CreateLogsInstancePayload{
				Labels: &map[string]string{},
			},
		},
		{
			description: "max values",
			model: fixtureModel(func(model *Model) {
				model.ACL = types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("acl-entry-1"),
					types.StringValue("acl-entry-2"),
				})
				model.Description = types.StringValue("description")
				model.DisplayName = types.StringValue("display-name")
				model.RetentionDays = types.Int32Value(7)
				model.Labels = types.MapValueMust(types.StringType, map[string]attr.Value{"key": types.StringValue("value")})
			}),
			expected: &logs.CreateLogsInstancePayload{
				Acl:           []string{"acl-entry-1", "acl-entry-2"},
				Description:   new("description"),
				DisplayName:   "display-name",
				RetentionDays: int32(7),
				Labels:        &map[string]string{"key": "value"},
			},
		},
		{
			description:    "nil model",
			wantErrMessage: "missing model",
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			got, err := toCreatePayload(t.Context(), diag.Diagnostics{}, tt.model)
			if tt.wantErrMessage != "" && (err == nil || err.Error() != tt.wantErrMessage) {
				t.Fatalf("Expected error: %v, got: %v", tt.wantErrMessage, err)
			}

			if tt.wantErrMessage == "" && err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			diff := cmp.Diff(got, tt.expected)
			if diff != "" {
				t.Fatalf("Payload does not match: %s", diff)
			}
		})
	}
}

func TestToUpdatePayload(t *testing.T) {
	tests := []struct {
		description    string
		model          *Model
		expected       *logs.UpdateLogsInstancePayload
		wantErrMessage string
	}{
		{
			description: "min values",
			model:       fixtureModel(),
			expected: &logs.UpdateLogsInstancePayload{
				Labels: &map[string]string{},
			},
		},
		{
			description: "max values",
			model: fixtureModel(func(model *Model) {
				model.ACL = types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("acl-entry-1"),
					types.StringValue("acl-entry-2"),
				})
				model.Description = types.StringValue("description")
				model.DisplayName = types.StringValue("display-name")
				model.RetentionDays = types.Int32Value(7)
				model.Labels = types.MapValueMust(types.StringType, map[string]attr.Value{"key": types.StringValue("value")})
			}),
			expected: &logs.UpdateLogsInstancePayload{
				Acl:           []string{"acl-entry-1", "acl-entry-2"},
				Description:   new("description"),
				DisplayName:   new("display-name"),
				RetentionDays: new(int32(7)),
				Labels:        &map[string]string{"key": "value"},
			},
		},
		{
			description: "labels removed (empty map) are sent as empty map",
			model: fixtureModel(func(model *Model) {
				model.Labels = types.MapValueMust(types.StringType, map[string]attr.Value{})
			}),
			expected: &logs.UpdateLogsInstancePayload{
				Labels: &map[string]string{},
			},
		},
		{
			description:    "nil model",
			wantErrMessage: "missing model",
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			got, err := toUpdatePayload(t.Context(), diag.Diagnostics{}, tt.model)
			if tt.wantErrMessage != "" && (err == nil || err.Error() != tt.wantErrMessage) {
				t.Fatalf("Expected error: %v, got: %v", tt.wantErrMessage, err)
			}

			if tt.wantErrMessage == "" && err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			diff := cmp.Diff(got, tt.expected)
			if diff != "" {
				t.Fatalf("Payload does not match: %s", diff)
			}
		})
	}
}
