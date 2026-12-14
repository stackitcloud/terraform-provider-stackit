package runner

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stackitcloud/stackit-sdk-go/core/utils"
	intake "github.com/stackitcloud/stackit-sdk-go/services/intake/v1betaapi"

	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/conversion"
)

func TestMapFields(t *testing.T) {
	runnerId := uuid.New().String()
	now := time.Now()

	tests := []struct {
		description string
		input       *intake.IntakeRunnerResponse
		model       *Model
		region      string
		expected    *Model
		wantErr     bool
	}{
		{
			description: "success",
			input: &intake.IntakeRunnerResponse{
				Id:                 runnerId,
				DisplayName:        "name",
				Description:        utils.Ptr("description"),
				Labels:             map[string]string{"key": "value"},
				MaxMessageSizeKiB:  int32(1024),
				MaxMessagesPerHour: int32(100),
				Uri:                "c512e9ea-b086-4945-b8e1-8f9a4b592b06.intake.eu01.onstackit.cloud:9094",
				CreateTime:         now,
			},
			model: &Model{
				ProjectId: types.StringValue("pid"),
			},
			region: "eu01",
			expected: &Model{
				Id:                 types.StringValue(fmt.Sprintf("pid,eu01,%s", runnerId)),
				ProjectId:          types.StringValue("pid"),
				Region:             types.StringValue("eu01"),
				RunnerId:           types.StringValue(runnerId),
				Name:               types.StringValue("name"),
				Description:        types.StringValue("description"),
				Labels:             types.MapValueMust(types.StringType, map[string]attr.Value{"key": types.StringValue("value")}),
				MaxMessageSizeKiB:  types.Int32Value(1024),
				MaxMessagesPerHour: types.Int32Value(100),
				Uri:                types.StringValue("c512e9ea-b086-4945-b8e1-8f9a4b592b06.intake.eu01.onstackit.cloud:9094"),
				CreateTime:         types.StringValue(now.String()),
			},
			wantErr: false,
		},
		{
			description: "nil input",
			input:       nil,
			model:       &Model{},
			region:      "eu01",
			expected:    nil,
			wantErr:     true,
		},
		{
			description: "nil model",
			input:       &intake.IntakeRunnerResponse{},
			model:       nil,
			region:      "eu01",
			expected:    nil,
			wantErr:     true,
		},
		{
			description: "empty response",
			input: &intake.IntakeRunnerResponse{
				Id:     "",
				Labels: map[string]string{},
			},
			model: &Model{
				ProjectId: types.StringValue("pid"),
			},
			region: "eu01",
			expected: &Model{
				Id:                 types.StringValue("pid,eu01,"),
				ProjectId:          types.StringValue("pid"),
				Region:             types.StringValue("eu01"),
				RunnerId:           types.StringValue(""),
				Name:               types.StringValue(""),
				Description:        types.StringNull(),
				Labels:             types.MapNull(types.StringType),
				MaxMessageSizeKiB:  types.Int32Value(0),
				MaxMessagesPerHour: types.Int32Value(0),
				Uri:                types.StringValue(""),
				CreateTime:         types.StringValue(time.Time{}.String()),
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := mapFields(context.Background(), tt.input, tt.model, tt.region)
			if (err != nil) != tt.wantErr {
				t.Errorf("mapFields error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if diff := cmp.Diff(tt.expected, tt.model); diff != "" {
					t.Errorf("mapFields mismatch (-want +got):\n%s", diff)
				}
			}
		})
	}
}

func TestToCreatePayload(t *testing.T) {
	tests := []struct {
		description string
		model       *Model
		expected    *intake.CreateIntakeRunnerPayload
		wantErr     bool
	}{
		{
			description: "success",
			model: &Model{
				Name:               types.StringValue("name"),
				Description:        types.StringValue("description"),
				Labels:             types.MapValueMust(types.StringType, map[string]attr.Value{"key": types.StringValue("value")}),
				MaxMessageSizeKiB:  types.Int32Value(1024),
				MaxMessagesPerHour: types.Int32Value(100),
			},
			expected: &intake.CreateIntakeRunnerPayload{
				DisplayName:        "name",
				Description:        utils.Ptr("description"),
				Labels:             map[string]string{"key": "value"},
				MaxMessageSizeKiB:  int32(1024),
				MaxMessagesPerHour: int32(100),
			},
			wantErr: false,
		},
		{
			description: "nil model",
			model:       nil,
			expected:    nil,
			wantErr:     true,
		},
		{
			description: "empty model",
			model:       &Model{},
			expected: &intake.CreateIntakeRunnerPayload{
				DisplayName:        "",
				Description:        nil,
				Labels:             map[string]string{},
				MaxMessageSizeKiB:  0,
				MaxMessagesPerHour: 0,
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			payload, err := toCreatePayload(context.Background(), tt.model)
			if (err != nil) != tt.wantErr {
				t.Errorf("toCreatePayload error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if diff := cmp.Diff(tt.expected, payload); diff != "" {
					t.Errorf("toCreatePayload mismatch (-want +got):\n%s", diff)
				}
			}
		})
	}
}

func TestToUpdatePayload(t *testing.T) {
	tests := []struct {
		description string
		model       *Model
		expected    *intake.UpdateIntakeRunnerPayload
		wantErr     bool
	}{
		{
			description: "success",
			model: &Model{
				Name:               types.StringValue("name"),
				Description:        types.StringValue("description"),
				Labels:             types.MapValueMust(types.StringType, map[string]attr.Value{"key": types.StringValue("value")}),
				MaxMessageSizeKiB:  types.Int32Value(1024),
				MaxMessagesPerHour: types.Int32Value(100),
			},
			expected: &intake.UpdateIntakeRunnerPayload{
				DisplayName:        conversion.StringValueToPointer(types.StringValue("name")),
				Description:        conversion.StringValueToPointer(types.StringValue("description")),
				Labels:             map[string]string{"key": "value"},
				MaxMessageSizeKiB:  utils.Ptr(int32(1024)),
				MaxMessagesPerHour: utils.Ptr(int32(100)),
			},
			wantErr: false,
		},
		{
			description: "nil model",
			model:       nil,
			expected:    nil,
			wantErr:     true,
		},
		{
			description: "empty model",
			model:       &Model{},
			expected: &intake.UpdateIntakeRunnerPayload{
				Labels: map[string]string{},
			},
			wantErr: false,
		},
		{
			description: "unknown values",
			model: &Model{
				Name:               types.StringUnknown(),
				Description:        types.StringUnknown(),
				Labels:             types.MapUnknown(types.StringType),
				MaxMessageSizeKiB:  types.Int32Unknown(),
				MaxMessagesPerHour: types.Int32Unknown(),
			},
			expected: &intake.UpdateIntakeRunnerPayload{
				Labels: map[string]string{},
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			payload, err := toUpdatePayload(context.Background(), tt.model)
			if (err != nil) != tt.wantErr {
				t.Errorf("toUpdatePayload error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if diff := cmp.Diff(tt.expected, payload); diff != "" {
					t.Errorf("toUpdatePayload mismatch (-want +got):\n%s", diff)
				}
			}
		})
	}
}
