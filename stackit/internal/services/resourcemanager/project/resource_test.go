package project

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	resourcemanager "github.com/stackitcloud/stackit-sdk-go/services/resourcemanager/v0api"

	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/conversion"
)

func TestMapProjectFields(t *testing.T) {
	testUUID := uuid.New().String()
	baseTime := time.Now()
	createTime := baseTime
	updateTime := baseTime.Add(1 * time.Hour)

	tests := []struct {
		description           string
		uuidContainerParentId bool
		projectResp           *resourcemanager.GetProjectResponse
		expected              Model
		expectedLabels        *map[string]string
		isValid               bool
	}{
		{
			description:           "default_ok",
			uuidContainerParentId: false,
			projectResp: &resourcemanager.GetProjectResponse{
				ContainerId:  "cid",
				ProjectId:    "pid",
				Name:         "name",
				CreationTime: createTime,
				UpdateTime:   updateTime,
				Parent: resourcemanager.Parent{
					ContainerId: "parent_cid",
				},
			},
			expected: Model{
				Id:                types.StringValue("cid"),
				ContainerId:       types.StringValue("cid"),
				ProjectId:         types.StringValue("pid"),
				ContainerParentId: types.StringValue("parent_cid"),
				Name:              types.StringValue("name"),
				CreationTime:      types.StringValue(createTime.Format(time.RFC3339)),
				UpdateTime:        types.StringValue(updateTime.Format(time.RFC3339)),
			},
			expectedLabels: nil,
			isValid:        true,
		},
		{
			description:           "container_parent_id_ok",
			uuidContainerParentId: false,
			projectResp: &resourcemanager.GetProjectResponse{
				ContainerId: "cid",
				ProjectId:   "pid",
				Labels: &map[string]string{
					"label1": "ref1",
					"label2": "ref2",
				},
				Parent: resourcemanager.Parent{
					ContainerId: "parent_cid",
					Id:          "parent_pid",
				},
				Name:         "name",
				CreationTime: createTime,
				UpdateTime:   updateTime,
			},
			expected: Model{
				Id:                types.StringValue("cid"),
				ContainerId:       types.StringValue("cid"),
				ProjectId:         types.StringValue("pid"),
				ContainerParentId: types.StringValue("parent_cid"),
				Name:              types.StringValue("name"),
				CreationTime:      types.StringValue(createTime.Format(time.RFC3339)),
				UpdateTime:        types.StringValue(updateTime.Format(time.RFC3339)),
			},
			expectedLabels: &map[string]string{
				"label1": "ref1",
				"label2": "ref2",
			},
			isValid: true,
		},
		{
			description:           "uuid_parent_id_ok",
			uuidContainerParentId: true,
			projectResp: &resourcemanager.GetProjectResponse{
				ContainerId: "cid",
				ProjectId:   "pid",
				Labels: &map[string]string{
					"label1": "ref1",
					"label2": "ref2",
				},
				Parent: resourcemanager.Parent{
					ContainerId: "parent_cid",
					Id:          testUUID, // simulate UUID logic
				},
				Name:         "name",
				CreationTime: createTime,
				UpdateTime:   updateTime,
			},
			expected: Model{
				Id:                types.StringValue("cid"),
				ContainerId:       types.StringValue("cid"),
				ProjectId:         types.StringValue("pid"),
				ContainerParentId: types.StringValue(testUUID),
				Name:              types.StringValue("name"),
				CreationTime:      types.StringValue(createTime.Format(time.RFC3339)),
				UpdateTime:        types.StringValue(updateTime.Format(time.RFC3339)),
			},
			expectedLabels: &map[string]string{
				"label1": "ref1",
				"label2": "ref2",
			},
			isValid: true,
		},
		{
			description:           "response_nil_fail",
			uuidContainerParentId: false,
			projectResp:           nil,
			expected:              Model{},
			expectedLabels:        nil,
			isValid:               false,
		},
		{
			description:           "no_resource_id",
			uuidContainerParentId: false,
			projectResp:           &resourcemanager.GetProjectResponse{},
			expected:              Model{},
			expectedLabels:        nil,
			isValid:               false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			if tt.expectedLabels == nil {
				tt.expected.Labels = types.MapNull(types.StringType)
			} else {
				convertedLabels, err := conversion.ToTerraformStringMap(context.Background(), *tt.expectedLabels)
				if err != nil {
					t.Fatalf("Error converting to terraform string map: %v", err)
				}

				tt.expected.Labels = convertedLabels
			}

			var containerParentId = types.StringNull()
			if tt.uuidContainerParentId {
				containerParentId = types.StringValue(testUUID)
			} else if tt.projectResp != nil {
				containerParentId = types.StringValue(tt.projectResp.Parent.ContainerId)
			}

			model := &Model{
				ContainerId:       tt.expected.ContainerId,
				ContainerParentId: containerParentId,
			}

			err := mapProjectFields(context.Background(), tt.projectResp, model, nil)

			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}

			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}

			if tt.isValid {
				diff := cmp.Diff(model, &tt.expected)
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
		input       *ResourceModel
		inputLabels *map[string]string
		expected    *resourcemanager.CreateProjectPayload
		isValid     bool
	}{
		{
			description: "mapping_with_conversions",
			input: &ResourceModel{
				Model: Model{
					ContainerParentId: types.StringValue("pid"),
					Name:              types.StringValue("name"),
				},
				OwnerEmail: types.StringValue("john.doe@stackit.cloud"),
			},
			inputLabels: &map[string]string{
				"label1": "1",
				"label2": "2",
			},
			expected: &resourcemanager.CreateProjectPayload{
				ContainerParentId: "pid",
				Labels: &map[string]string{
					"label1": "1",
					"label2": "2",
				},
				Members: []resourcemanager.Member{
					{
						Subject: "john.doe@stackit.cloud",
						Role:    "owner",
					},
				},
				Name: "name",
			},
			isValid: true,
		},
		{
			description: "no owner_email fails",
			input: &ResourceModel{
				Model: Model{
					ContainerParentId: types.StringValue("pid"),
					Name:              types.StringValue("name"),
				},
			},
			inputLabels: &map[string]string{},
			expected:    nil,
			isValid:     false,
		},
		{
			description: "nil_model",
			input:       nil,
			inputLabels: nil,
			expected:    nil,
			isValid:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			if tt.input != nil {
				if tt.inputLabels == nil {
					tt.input.Labels = types.MapNull(types.StringType)
				} else {
					convertedLabels, err := conversion.ToTerraformStringMap(context.Background(), *tt.inputLabels)
					if err != nil {
						t.Fatalf("Error converting to terraform string map: %v", err)
					}

					tt.input.Labels = convertedLabels
				}
			}

			output, err := toCreatePayload(context.Background(), tt.input)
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
	type args struct {
		planModel  *ResourceModel
		stateModel *ResourceModel
	}

	tests := []struct {
		description string
		args        args
		expected    *resourcemanager.PartialUpdateProjectPayload
		isValid     bool
	}{
		{
			description: "default_ok",
			args: args{
				planModel: &ResourceModel{
					Model: Model{
						Labels: types.MapNull(types.StringType),
					},
				},
				stateModel: &ResourceModel{
					Model: Model{
						Labels: types.MapNull(types.StringType),
					},
				},
			},
			expected: &resourcemanager.PartialUpdateProjectPayload{
				ContainerParentId: nil,
				Labels:            &map[string]*string{},
				Name:              nil,
			},
			isValid: true,
		},
		{
			description: "mapping_with_conversions_ok",
			args: args{
				planModel: &ResourceModel{
					Model: Model{
						ContainerParentId: types.StringValue("pid"),
						Name:              types.StringValue("name"),
						Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
							"label1": types.StringValue("1"),
							"label2": types.StringValue("2"),
						}),
					},
					OwnerEmail: types.StringValue("owner_email"),
				},
				stateModel: &ResourceModel{
					Model: Model{
						Labels: types.MapNull(types.StringType),
					},
				},
			},
			expected: &resourcemanager.PartialUpdateProjectPayload{
				ContainerParentId: new("pid"),
				Labels: &map[string]*string{
					"label1": new("1"),
					"label2": new("2"),
				},
				Name: new("name"),
			},
			isValid: true,
		},
		{
			description: "remove labels not included in the TF config, update existing ones",
			args: args{
				planModel: &ResourceModel{
					Model: Model{
						ContainerParentId: types.StringValue("pid"),
						Name:              types.StringValue("name"),
						Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
							"label1": types.StringValue("1"),
							"label2": types.StringValue("2-new"),
						}),
					},
					OwnerEmail: types.StringValue("owner_email"),
				},
				stateModel: &ResourceModel{
					Model: Model{
						Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
							"label1": types.StringValue("1"),
							"label2": types.StringValue("2"),
							"label3": types.StringValue("3"),
							"label4": types.StringValue(""),
						}),
					},
				},
			},
			expected: &resourcemanager.PartialUpdateProjectPayload{
				ContainerParentId: new("pid"),
				Labels: &map[string]*string{
					"label1": new("1"),
					"label2": new("2-new"),
					"label3": nil,
					"label4": nil,
				},
				Name: new("name"),
			},
			isValid: true,
		},
		{
			description: "nil_plan_model",
			args: args{
				planModel:  nil,
				stateModel: &ResourceModel{},
			},
			expected: nil,
			isValid:  false,
		},
		{
			description: "nil_state_model",
			args: args{
				planModel:  &ResourceModel{},
				stateModel: nil,
			},
			expected: nil,
			isValid:  false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			output, err := toUpdatePayload(context.Background(), tt.args.planModel, tt.args.stateModel)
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

func TestToMembersPayload(t *testing.T) {
	type args struct {
		model *ResourceModel
	}

	tests := []struct {
		name    string
		args    args
		want    []resourcemanager.Member
		wantErr bool
	}{
		{
			name:    "missing model",
			args:    args{},
			want:    nil,
			wantErr: true,
		},
		{
			name: "empty model",
			args: args{
				model: &ResourceModel{},
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "ok",
			args: args{
				model: &ResourceModel{
					OwnerEmail: types.StringValue("john.doe@stackit.cloud"),
				},
			},
			want: []resourcemanager.Member{
				{
					Subject: "john.doe@stackit.cloud",
					Role:    "owner",
				},
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := toMembersPayload(tt.args.model)
			if (err != nil) != tt.wantErr {
				t.Errorf("toMembersPayload() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("toMembersPayload() got = %v, want %v", got, tt.want)
			}
		})
	}
}
