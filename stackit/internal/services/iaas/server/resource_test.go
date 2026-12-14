package server

import (
	"context"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/stackitcloud/stackit-sdk-go/core/utils"
	iaas "github.com/stackitcloud/stackit-sdk-go/services/iaas/v2api"
	"github.com/stackitcloud/stackit-sdk-go/services/iaas/v2api/wait"
)

const (
	userData              = "user_data"
	base64EncodedUserData = "dXNlcl9kYXRh"
	testTimestampValue    = "2006-01-02T15:04:05Z"
)

var expectedNullAgent = types.ObjectValueMust(agentTypes, map[string]attr.Value{
	"provisioned":         types.BoolNull(),
	"provisioning_policy": types.StringValue("INHERIT"),
})

func testTimestamp() time.Time {
	timestamp, _ := time.Parse(time.RFC3339, testTimestampValue)
	return timestamp
}

func TestMapFields(t *testing.T) {
	type args struct {
		state  Model
		input  *iaas.Server
		region string
	}

	tests := []struct {
		description string
		args        args
		expected    Model
		isValid     bool
	}{
		{
			description: "default_values",
			args: args{
				state: Model{
					ProjectId: types.StringValue("pid"),
					ServerId:  types.StringValue("sid"),
				},
				input: &iaas.Server{
					Id: new("sid"),
				},
				region: "eu01",
			},
			expected: Model{
				Id:                types.StringValue("pid,eu01,sid"),
				ProjectId:         types.StringValue("pid"),
				ServerId:          types.StringValue("sid"),
				Name:              types.StringValue(""),
				AvailabilityZone:  types.StringNull(),
				Labels:            types.MapNull(types.StringType),
				ImageId:           types.StringNull(),
				NetworkInterfaces: types.ListNull(types.StringType),
				KeypairName:       types.StringNull(),
				Agent:             expectedNullAgent,
				AffinityGroup:     types.StringNull(),
				ConfigDrive:       types.BoolValue(false),
				UserData:          types.StringNull(),
				CreatedAt:         types.StringNull(),
				UpdatedAt:         types.StringNull(),
				LaunchedAt:        types.StringNull(),
				Region:            types.StringValue("eu01"),
				MachineType:       types.StringValue(""),
			},
			isValid: true,
		},
		{
			description: "simple_values",
			args: args{
				state: Model{
					ProjectId: types.StringValue("pid"),
					ServerId:  types.StringValue("sid"),
					Region:    types.StringValue("eu01"),
				},
				input: &iaas.Server{
					Id:               new("sid"),
					Name:             "name",
					AvailabilityZone: new("zone"),
					Labels: map[string]any{
						"key": "value",
					},
					ImageId: new("image_id"),
					Nics: []iaas.ServerNetwork{
						{
							NicId: "nic1",
						},
						{
							NicId: "nic2",
						},
					},
					Agent: &iaas.ServerAgent{
						Provisioned: new(true),
					},
					KeypairName:   new("keypair_name"),
					AffinityGroup: new("group_id"),
					ConfigDrive:   new(true),
					CreatedAt:     new(testTimestamp()),
					UpdatedAt:     new(testTimestamp()),
					LaunchedAt:    new(testTimestamp()),
					Status:        new("active"),
					UserData:      new(base64EncodedUserData),
				},
				region: "eu02",
			},
			expected: Model{
				Id:               types.StringValue("pid,eu02,sid"),
				ProjectId:        types.StringValue("pid"),
				ServerId:         types.StringValue("sid"),
				Name:             types.StringValue("name"),
				AvailabilityZone: types.StringValue("zone"),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"key": types.StringValue("value"),
				}),
				ImageId:           types.StringValue("image_id"),
				NetworkInterfaces: types.ListNull(types.StringType),
				KeypairName:       types.StringValue("keypair_name"),
				Agent: types.ObjectValueMust(agentTypes, map[string]attr.Value{
					"provisioned":         types.BoolValue(true),
					"provisioning_policy": types.StringValue("INHERIT"),
				}),
				AffinityGroup: types.StringValue("group_id"),
				ConfigDrive:   types.BoolValue(true),
				CreatedAt:     types.StringValue(testTimestampValue),
				UpdatedAt:     types.StringValue(testTimestampValue),
				LaunchedAt:    types.StringValue(testTimestampValue),
				Region:        types.StringValue("eu02"),
				MachineType:   types.StringValue(""),
				UserData:      types.StringValue(userData),
			},
			isValid: true,
		},
		{
			description: "empty_labels",
			args: args{
				state: Model{
					ProjectId: types.StringValue("pid"),
					ServerId:  types.StringValue("sid"),
					Labels:    types.MapValueMust(types.StringType, map[string]attr.Value{}),
				},
				input: &iaas.Server{
					Id: new("sid"),
				},
				region: "eu01",
			},
			expected: Model{
				Id:                types.StringValue("pid,eu01,sid"),
				ProjectId:         types.StringValue("pid"),
				ServerId:          types.StringValue("sid"),
				Name:              types.StringValue(""),
				AvailabilityZone:  types.StringNull(),
				Labels:            types.MapValueMust(types.StringType, map[string]attr.Value{}),
				ImageId:           types.StringNull(),
				NetworkInterfaces: types.ListNull(types.StringType),
				KeypairName:       types.StringNull(),
				Agent:             expectedNullAgent,
				AffinityGroup:     types.StringNull(),
				ConfigDrive:       types.BoolValue(false),
				UserData:          types.StringNull(),
				CreatedAt:         types.StringNull(),
				UpdatedAt:         types.StringNull(),
				LaunchedAt:        types.StringNull(),
				Region:            types.StringValue("eu01"),
				MachineType:       types.StringValue(""),
			},
			isValid: true,
		},
		{
			description: "response_nil_fail",
		},
		{
			description: "no_resource_id",
			args: args{
				state: Model{
					ProjectId: types.StringValue("pid"),
				},
				input: &iaas.Server{},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := mapFields(context.Background(), tt.args.input, &tt.args.state, tt.args.region)
			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}

			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}

			if tt.isValid {
				diff := cmp.Diff(tt.args.state, tt.expected)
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
		expected    *iaas.CreateServerPayload
		isValid     bool
	}{
		{
			description: "ok",
			input: &Model{
				Name:             types.StringValue("name"),
				AvailabilityZone: types.StringValue("zone"),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"key": types.StringValue("value"),
				}),
				BootVolume: types.ObjectValueMust(bootVolumeTypes, map[string]attr.Value{
					"performance_class":     types.StringValue("class"),
					"size":                  types.Int64Value(1),
					"source_type":           types.StringValue("type"),
					"source_id":             types.StringValue("id"),
					"delete_on_termination": types.BoolUnknown(),
					"id":                    types.StringValue("id"),
				}),
				ImageId:     types.StringValue("image"),
				KeypairName: types.StringValue("keypair"),
				MachineType: types.StringValue("machine_type"),
				UserData:    types.StringValue(userData),
				NetworkInterfaces: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("nic1"),
					types.StringValue("nic2"),
				}),
				Agent: types.ObjectValueMust(agentTypes, map[string]attr.Value{
					"provisioned":         types.BoolValue(true),
					"provisioning_policy": types.StringValue("ALWAYS"),
				}),
			},
			expected: &iaas.CreateServerPayload{
				Name:             "name",
				AvailabilityZone: new("zone"),
				Labels: map[string]any{
					"key": "value",
				},
				BootVolume: &iaas.BootVolume{
					PerformanceClass: new("class"),
					Size:             new(int64(1)),
					Source: &iaas.BootVolumeSource{
						Type: "type",
						Id:   "id",
					},
				},
				ImageId:     new("image"),
				KeypairName: new("keypair"),
				MachineType: "machine_type",
				UserData:    new(base64EncodedUserData),
				Networking: iaas.CreateServerPayloadAllOfNetworking{
					CreateServerNetworkingWithNics: &iaas.CreateServerNetworkingWithNics{
						NicIds: []string{"nic1", "nic2"},
					},
				},
				Agent: &iaas.ServerAgent{
					Provisioned: new(true),
				},
			},
			isValid: true,
		},
		{
			description: "delete on termination is set to true",
			input: &Model{
				Name:             types.StringValue("name"),
				AvailabilityZone: types.StringValue("zone"),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"key": types.StringValue("value"),
				}),
				BootVolume: types.ObjectValueMust(bootVolumeTypes, map[string]attr.Value{
					"performance_class":     types.StringValue("class"),
					"size":                  types.Int64Value(1),
					"source_type":           types.StringValue("image"),
					"source_id":             types.StringValue("id"),
					"delete_on_termination": types.BoolValue(true),
					"id":                    types.StringValue("id"),
				}),
				ImageId:     types.StringValue("image"),
				KeypairName: types.StringValue("keypair"),
				MachineType: types.StringValue("machine_type"),
				UserData:    types.StringValue(userData),
				NetworkInterfaces: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("nic1"),
					types.StringValue("nic2"),
				}),
				Agent: types.ObjectValueMust(agentTypes, map[string]attr.Value{
					"provisioned":         types.BoolValue(false),
					"provisioning_policy": types.StringValue("NEVER"),
				}),
			},
			expected: &iaas.CreateServerPayload{
				Name:             "name",
				AvailabilityZone: new("zone"),
				Labels: map[string]any{
					"key": "value",
				},
				BootVolume: &iaas.BootVolume{
					PerformanceClass: new("class"),
					Size:             new(int64(1)),
					Source: &iaas.BootVolumeSource{
						Type: "image",
						Id:   "id",
					},
					DeleteOnTermination: new(true),
				},
				ImageId:     new("image"),
				KeypairName: new("keypair"),
				MachineType: "machine_type",
				UserData:    new(base64EncodedUserData),
				Networking: iaas.CreateServerPayloadAllOfNetworking{
					CreateServerNetworkingWithNics: &iaas.CreateServerNetworkingWithNics{
						NicIds: []string{"nic1", "nic2"},
					},
				},
				Agent: &iaas.ServerAgent{
					Provisioned: new(false),
				},
			},
			isValid: true,
		},
		{
			description: "config_drive_true",
			input: &Model{
				ConfigDrive:       types.BoolValue(true),
				Labels:            types.MapNull(types.StringType),
				NetworkInterfaces: types.ListValueMust(types.StringType, nil),
			},
			expected: &iaas.CreateServerPayload{
				ConfigDrive: new(true),
				Labels:      map[string]any{},
				Networking: iaas.CreateServerPayloadAllOfNetworking{
					CreateServerNetworkingWithNics: &iaas.CreateServerNetworkingWithNics{},
				},
			},
			isValid: true,
		},
		{
			description: "config_drive_false",
			input: &Model{
				ConfigDrive:       types.BoolValue(false),
				Labels:            types.MapNull(types.StringType),
				NetworkInterfaces: types.ListValueMust(types.StringType, nil),
			},
			expected: &iaas.CreateServerPayload{
				ConfigDrive: new(false),
				Labels:      map[string]any{},
				Networking: iaas.CreateServerPayloadAllOfNetworking{
					CreateServerNetworkingWithNics: &iaas.CreateServerNetworkingWithNics{},
				},
			},
			isValid: true,
		},
		{
			description: "config_drive_unset",
			input: &Model{
				Labels:            types.MapNull(types.StringType),
				NetworkInterfaces: types.ListValueMust(types.StringType, nil),
			},
			expected: &iaas.CreateServerPayload{
				Labels: map[string]any{},
				Networking: iaas.CreateServerPayloadAllOfNetworking{
					CreateServerNetworkingWithNics: &iaas.CreateServerNetworkingWithNics{},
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
		expected    *iaas.UpdateServerPayload
		isValid     bool
	}{
		{
			description: "default_ok",
			input: &Model{
				Name:        types.StringValue("name"),
				ConfigDrive: types.BoolValue(true),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"key": types.StringValue("value"),
				}),
			},
			expected: &iaas.UpdateServerPayload{
				Name: new("name"),
				Labels: map[string]any{
					"key": "value",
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
				diff := cmp.Diff(output, tt.expected)
				if diff != "" {
					t.Fatalf("Data does not match: %s", diff)
				}
			}
		})
	}
}

type mockCounter struct {
	startServerCalled      int
	stopServerCalled       int
	deallocateServerCalled int
	getServerCalled        int
}

type mockSettings struct {
	startServerExecute      func(r iaas.ApiStartServerRequest) error
	stopServerExecute       func(r iaas.ApiStopServerRequest) error
	deallocateServerExecute func(r iaas.ApiDeallocateServerRequest) error
	getServerExecute        func(callNo int, r iaas.ApiGetServerRequest) (*iaas.Server, error)
}

func newAPIMock(settings *mockSettings, counter *mockCounter) iaas.DefaultAPI {
	return &iaas.DefaultAPIServiceMock{
		StartServerExecuteMock: new(func(r iaas.ApiStartServerRequest) error {
			counter.startServerCalled++
			return settings.startServerExecute(r)
		}),
		StopServerExecuteMock: new(func(r iaas.ApiStopServerRequest) error {
			counter.stopServerCalled++
			return settings.stopServerExecute(r)
		}),
		DeallocateServerExecuteMock: new(func(r iaas.ApiDeallocateServerRequest) error {
			counter.deallocateServerCalled++
			return settings.deallocateServerExecute(r)
		}),
		GetServerExecuteMock: new(func(r iaas.ApiGetServerRequest) (*iaas.Server, error) {
			counter.getServerCalled++
			return settings.getServerExecute(counter.getServerCalled, r)
		}),
	}
}

func Test_serverResource_updateServerStatus(t *testing.T) {
	projectId := basetypes.NewStringValue("projectId")
	serverId := basetypes.NewStringValue("serverId")

	type fields struct {
		mockSettings *mockSettings
	}

	type args struct {
		currentState *string
		model        Model
		region       string
	}

	type want struct {
		err              bool
		status           types.String
		getServerCount   int
		stopCount        int
		startCount       int
		deallocatedCount int
	}

	tests := []struct {
		name   string
		fields fields
		args   args
		want   want
	}{
		{
			name: "no desired status",
			fields: fields{
				mockSettings: &mockSettings{
					getServerExecute: func(_ int, _ iaas.ApiGetServerRequest) (*iaas.Server, error) {
						return &iaas.Server{
							Id:     new(serverId.ValueString()),
							Status: utils.Ptr(wait.ServerActiveStatus),
						}, nil
					},
				},
			},
			args: args{
				currentState: utils.Ptr(wait.ServerActiveStatus),
				model: Model{
					ProjectId: projectId,
					ServerId:  serverId,
				},
			},
			want: want{
				getServerCount: 1,
			},
		},

		{
			name: "desired inactive state",
			fields: fields{
				mockSettings: &mockSettings{
					getServerExecute: func(no int, _ iaas.ApiGetServerRequest) (*iaas.Server, error) {
						var state string
						if no <= 1 {
							state = wait.ServerActiveStatus
						} else {
							state = wait.ServerInactiveStatus
						}

						return &iaas.Server{
							Id:     new(serverId.ValueString()),
							Status: &state,
						}, nil
					},
					stopServerExecute: func(_ iaas.ApiStopServerRequest) error { return nil },
				},
			},
			args: args{
				currentState: utils.Ptr(wait.ServerActiveStatus),
				model: Model{
					ProjectId:     projectId,
					ServerId:      serverId,
					DesiredStatus: basetypes.NewStringValue("inactive"),
				},
			},
			want: want{
				getServerCount: 2,
				stopCount:      1,
				status:         basetypes.NewStringValue("inactive"),
			},
		},
		{
			name: "desired deallocated state",
			fields: fields{
				mockSettings: &mockSettings{
					getServerExecute: func(no int, _ iaas.ApiGetServerRequest) (*iaas.Server, error) {
						var state string
						switch no {
						case 1:
							state = wait.ServerActiveStatus
						case 2:
							state = wait.ServerInactiveStatus
						default:
							state = wait.ServerDeallocatedStatus
						}

						return &iaas.Server{
							Id:     new(serverId.ValueString()),
							Status: &state,
						}, nil
					},
					deallocateServerExecute: func(_ iaas.ApiDeallocateServerRequest) error { return nil },
				},
			},
			args: args{
				currentState: utils.Ptr(wait.ServerActiveStatus),
				model: Model{
					ProjectId:     projectId,
					ServerId:      serverId,
					DesiredStatus: basetypes.NewStringValue("deallocated"),
				},
			},
			want: want{
				getServerCount:   3,
				deallocatedCount: 1,
				status:           basetypes.NewStringValue("deallocated"),
			},
		},
		{
			name: "don't call start if active",
			fields: fields{
				mockSettings: &mockSettings{
					getServerExecute: func(_ int, _ iaas.ApiGetServerRequest) (*iaas.Server, error) {
						return &iaas.Server{
							Id:     new(serverId.ValueString()),
							Status: utils.Ptr(wait.ServerActiveStatus),
						}, nil
					},
				},
			},
			args: args{
				currentState: utils.Ptr(wait.ServerActiveStatus),
				model: Model{
					ProjectId:     projectId,
					ServerId:      serverId,
					DesiredStatus: basetypes.NewStringValue("active"),
				},
			},
			want: want{
				status:         basetypes.NewStringValue("active"),
				getServerCount: 1,
			},
		},
		{
			name: "don't call stop if inactive",
			fields: fields{
				mockSettings: &mockSettings{
					getServerExecute: func(_ int, _ iaas.ApiGetServerRequest) (*iaas.Server, error) {
						return &iaas.Server{
							Id:     new(serverId.ValueString()),
							Status: utils.Ptr(wait.ServerInactiveStatus),
						}, nil
					},
				},
			},
			args: args{
				currentState: utils.Ptr(wait.ServerInactiveStatus),
				model: Model{
					ProjectId:     projectId,
					ServerId:      serverId,
					DesiredStatus: basetypes.NewStringValue("inactive"),
				},
			},
			want: want{
				status:         basetypes.NewStringValue("inactive"),
				getServerCount: 1,
			},
		},
		{
			name: "don't call dealloacate if deallocated",
			fields: fields{
				mockSettings: &mockSettings{
					getServerExecute: func(_ int, _ iaas.ApiGetServerRequest) (*iaas.Server, error) {
						return &iaas.Server{
							Id:     new(serverId.ValueString()),
							Status: utils.Ptr(wait.ServerDeallocatedStatus),
						}, nil
					},
				},
			},
			args: args{
				currentState: utils.Ptr(wait.ServerDeallocatedStatus),
				model: Model{
					ProjectId:     projectId,
					ServerId:      serverId,
					DesiredStatus: basetypes.NewStringValue("deallocated"),
				},
			},
			want: want{
				status:         basetypes.NewStringValue("deallocated"),
				getServerCount: 1,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			counter := &mockCounter{}
			client := newAPIMock(tt.fields.mockSettings, counter)

			err := updateServerStatus(context.Background(), client, tt.args.currentState, &tt.args.model, tt.args.region)
			if (err != nil) != tt.want.err {
				t.Errorf("inconsistent error, want %v and got %v", tt.want.err, err)
			}

			if expected, actual := tt.want.status, tt.args.model.DesiredStatus; expected != actual {
				t.Errorf("wanted status %s but got %s", expected, actual)
			}

			if expected, actual := tt.want.getServerCount, counter.getServerCalled; expected != actual {
				t.Errorf("wrong number of get server calls: Expected %d but got %d", expected, actual)
			}

			if expected, actual := tt.want.startCount, counter.startServerCalled; expected != actual {
				t.Errorf("wrong number of start server calls: Expected %d but got %d", expected, actual)
			}

			if expected, actual := tt.want.stopCount, counter.stopServerCalled; expected != actual {
				t.Errorf("wrong number of stop server calls: Expected %d but got %d", expected, actual)
			}

			if expected, actual := tt.want.deallocatedCount, counter.deallocateServerCalled; expected != actual {
				t.Errorf("wrong number of deallocate server calls: Expected %d but got %d", expected, actual)
			}
		})
	}
}
