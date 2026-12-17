package volume

import (
	"context"
	_ "embed"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	iaas "github.com/stackitcloud/stackit-sdk-go/services/iaas/v2api"
)

func TestMapFields(t *testing.T) {
	type args struct {
		state  Model
		input  *iaas.Volume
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
					VolumeId:  types.StringValue("nid"),
				},
				input: &iaas.Volume{
					Id:                   new("nid"),
					EncryptionParameters: nil,
					AvailabilityZone:     "eu01-1",
				},
				region: "eu01",
			},
			expected: Model{
				Id:                   types.StringValue("pid,eu01,nid"),
				ProjectId:            types.StringValue("pid"),
				VolumeId:             types.StringValue("nid"),
				Name:                 types.StringNull(),
				AvailabilityZone:     types.StringValue("eu01-1"),
				Labels:               types.MapNull(types.StringType),
				Description:          types.StringNull(),
				PerformanceClass:     types.StringNull(),
				ServerId:             types.StringNull(),
				Size:                 types.Int64Null(),
				Source:               types.ObjectNull(sourceTypes),
				Region:               types.StringValue("eu01"),
				EncryptionParameters: nil,
			},
			isValid: true,
		},
		{
			description: "simple_values",
			args: args{
				state: Model{
					ProjectId: types.StringValue("pid"),
					VolumeId:  types.StringValue("nid"),
					Region:    types.StringValue("eu01"),
					EncryptionParameters: &encryptionParametersModel{
						KekKeyId:         types.StringValue("kek-key-id"),
						KekKeyVersion:    types.Int64Value(int64(1)),
						KekKeyringId:     types.StringValue("kek-keyring-id"),
						KeyPayloadBase64: types.StringValue("cm91dGVkb3VidGV2ZXJvdmVyY2xhc3Nkcml2aW5ndGhpbmdmbGFtZWNyb3dkcXVpY2s="),
						ServiceAccount:   types.StringValue("test-sa@sa.stackit.cloud"),
					},
				},
				input: &iaas.Volume{
					Id:               new("nid"),
					Name:             new("name"),
					AvailabilityZone: "zone",
					Labels: map[string]any{
						"key": "value",
					},
					Description:      new("desc"),
					PerformanceClass: new("class"),
					ServerId:         new("sid"),
					Size:             new(int64(1)),
					Source:           &iaas.VolumeSource{},
					Encrypted:        new(true),
					EncryptionParameters: &iaas.VolumeEncryptionParameter{
						KekKeyId:       "kek-key-id",
						KekKeyVersion:  int64(1),
						KekKeyringId:   "kek-keyring-id",
						KekProjectId:   new("kek-project-id"),
						KeyPayload:     nil,
						ServiceAccount: "test-sa@sa.stackit.cloud",
					},
				},
				region: "eu02",
			},
			expected: Model{
				Id:               types.StringValue("pid,eu02,nid"),
				ProjectId:        types.StringValue("pid"),
				VolumeId:         types.StringValue("nid"),
				Name:             types.StringValue("name"),
				AvailabilityZone: types.StringValue("zone"),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"key": types.StringValue("value"),
				}),
				Description:      types.StringValue("desc"),
				PerformanceClass: types.StringValue("class"),
				ServerId:         types.StringValue("sid"),
				Size:             types.Int64Value(1),
				Source: types.ObjectValueMust(sourceTypes, map[string]attr.Value{
					"type": types.StringValue(""),
					"id":   types.StringValue(""),
				}),
				Region:    types.StringValue("eu02"),
				Encrypted: types.BoolValue(true),
				EncryptionParameters: &encryptionParametersModel{
					KekKeyId:         types.StringValue("kek-key-id"),
					KekKeyVersion:    types.Int64Value(int64(1)),
					KekKeyringId:     types.StringValue("kek-keyring-id"),
					KeyPayloadBase64: types.StringValue("cm91dGVkb3VidGV2ZXJvdmVyY2xhc3Nkcml2aW5ndGhpbmdmbGFtZWNyb3dkcXVpY2s="),
					ServiceAccount:   types.StringValue("test-sa@sa.stackit.cloud"),
				},
			},
			isValid: true,
		},
		{
			description: "empty labels",
			args: args{
				state: Model{
					ProjectId: types.StringValue("pid"),
					VolumeId:  types.StringValue("nid"),
					Labels:    types.MapValueMust(types.StringType, map[string]attr.Value{}),
				},
				input: &iaas.Volume{
					Id:               new("nid"),
					AvailabilityZone: "eu01-1",
				},
				region: "eu01",
			},
			expected: Model{
				Id:               types.StringValue("pid,eu01,nid"),
				ProjectId:        types.StringValue("pid"),
				VolumeId:         types.StringValue("nid"),
				Name:             types.StringNull(),
				AvailabilityZone: types.StringValue("eu01-1"),
				Labels:           types.MapValueMust(types.StringType, map[string]attr.Value{}),
				Description:      types.StringNull(),
				PerformanceClass: types.StringNull(),
				ServerId:         types.StringNull(),
				Size:             types.Int64Null(),
				Source:           types.ObjectNull(sourceTypes),
				Region:           types.StringValue("eu01"),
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
				input: &iaas.Volume{},
			},
			expected: Model{},
			isValid:  false,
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
	type args struct {
		planModel   *Model
		configModel *Model
		source      *sourceModel
	}

	tests := []struct {
		description string
		args        args
		expected    *iaas.CreateVolumePayload
		isValid     bool
	}{
		{
			description: "no volume encryption",
			args: args{
				planModel: &Model{
					Name:             types.StringValue("name"),
					AvailabilityZone: types.StringValue("zone"),
					Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
						"key": types.StringValue("value"),
					}),
					Description:      types.StringValue("desc"),
					PerformanceClass: types.StringValue("class"),
					Size:             types.Int64Value(1),
					Source: types.ObjectValueMust(sourceTypes, map[string]attr.Value{
						"type": types.StringNull(),
						"id":   types.StringNull(),
					}),
				},
				configModel: &Model{},
				source: &sourceModel{
					Type: types.StringValue("volume"),
					Id:   types.StringValue("id"),
				},
			},
			expected: &iaas.CreateVolumePayload{
				Name:             new("name"),
				AvailabilityZone: "zone",
				Labels: map[string]any{
					"key": "value",
				},
				Description:      new("desc"),
				PerformanceClass: new("class"),
				Size:             new(int64(1)),
				Source: &iaas.VolumeSource{
					Type: "volume",
					Id:   "id",
				},
			},
			isValid: true,
		},
		{
			description: "with volume encryption without key payload",
			args: args{
				planModel: &Model{
					Labels: types.MapNull(types.StringType),
					EncryptionParameters: &encryptionParametersModel{
						KekKeyId:         types.StringValue("kek-key-id"),
						KekKeyVersion:    types.Int64Value(int64(1)),
						KekKeyringId:     types.StringValue("kek-keyring-id"),
						KeyPayloadBase64: types.StringNull(),
						ServiceAccount:   types.StringValue("test-sa@sa.stackit.cloud"),
					},
				},
				configModel: &Model{
					EncryptionParameters: &encryptionParametersModel{},
				},
				source: &sourceModel{
					Type: types.StringValue("volume"),
					Id:   types.StringValue("id"),
				},
			},
			expected: &iaas.CreateVolumePayload{
				Source: &iaas.VolumeSource{
					Type: "volume",
					Id:   "id",
				},
				Labels: map[string]any{},
				EncryptionParameters: &iaas.VolumeEncryptionParameter{
					KekKeyId:       "kek-key-id",
					KekKeyVersion:  int64(1),
					KekKeyringId:   "kek-keyring-id",
					KekProjectId:   nil,
					KeyPayload:     nil,
					ServiceAccount: "test-sa@sa.stackit.cloud",
				},
			},
			isValid: true,
		},
		{
			description: "with volume encryption including key payload via legacy field",
			args: args{
				planModel: &Model{
					Labels: types.MapNull(types.StringType),
					EncryptionParameters: &encryptionParametersModel{
						KekKeyId:         types.StringValue("kek-key-id"),
						KekKeyVersion:    types.Int64Value(int64(1)),
						KekKeyringId:     types.StringValue("kek-keyring-id"),
						KeyPayloadBase64: types.StringValue("VGhlIHF1aWNrIGJyb3duIGZveCBqdW1wcyBvdmVyIDEzIGxhenkgZG9ncy4="), // The quick brown fox jumps over 13 lazy dogs.
						ServiceAccount:   types.StringValue("test-sa@sa.stackit.cloud"),
					},
				},
				configModel: &Model{
					EncryptionParameters: &encryptionParametersModel{},
				},
				source: &sourceModel{
					Type: types.StringValue("volume"),
					Id:   types.StringValue("id"),
				},
			},
			expected: &iaas.CreateVolumePayload{
				Source: &iaas.VolumeSource{
					Type: "volume",
					Id:   "id",
				},
				Labels: map[string]any{},
				EncryptionParameters: &iaas.VolumeEncryptionParameter{
					KekKeyId:       "kek-key-id",
					KekKeyVersion:  int64(1),
					KekKeyringId:   "kek-keyring-id",
					KekProjectId:   nil,
					KeyPayload:     new("VGhlIHF1aWNrIGJyb3duIGZveCBqdW1wcyBvdmVyIDEzIGxhenkgZG9ncy4="),
					ServiceAccount: "test-sa@sa.stackit.cloud",
				},
			},
			isValid: true,
		},
		{
			description: "with volume encryption including key payload via legacy field which takes precedence over write-only field",
			args: args{
				planModel: &Model{
					Labels: types.MapNull(types.StringType),
					EncryptionParameters: &encryptionParametersModel{
						KekKeyId:                         types.StringValue("kek-key-id"),
						KekKeyVersion:                    types.Int64Value(int64(1)),
						KekKeyringId:                     types.StringValue("kek-keyring-id"),
						KeyPayloadBase64:                 types.StringValue("bGVnYWN5LWtleS1wYXlsb2Fk"),
						KeyPayloadBase64WriteOnly:        types.StringNull(),
						KeyPayloadBase64WriteOnlyVersion: types.Int64Value(1),
						ServiceAccount:                   types.StringValue("test-sa@sa.stackit.cloud"),
					},
				},
				configModel: &Model{
					EncryptionParameters: &encryptionParametersModel{
						KeyPayloadBase64WriteOnly: types.StringValue("d3JpdGUtb25seS1rZXktcGF5bG9hZA=="),
					},
				},
				source: &sourceModel{
					Type: types.StringValue("volume"),
					Id:   types.StringValue("id"),
				},
			},
			expected: &iaas.CreateVolumePayload{
				Source: &iaas.VolumeSource{
					Type: "volume",
					Id:   "id",
				},
				Labels: map[string]any{},
				EncryptionParameters: &iaas.VolumeEncryptionParameter{
					KekKeyId:       "kek-key-id",
					KekKeyVersion:  int64(1),
					KekKeyringId:   "kek-keyring-id",
					KekProjectId:   nil,
					KeyPayload:     new("bGVnYWN5LWtleS1wYXlsb2Fk"),
					ServiceAccount: "test-sa@sa.stackit.cloud",
				},
			},
			isValid: true,
		},
		{
			description: "with volume encryption including key payload via write-only field together with write-only version",
			args: args{
				planModel: &Model{
					Labels: types.MapNull(types.StringType),
					EncryptionParameters: &encryptionParametersModel{
						KekKeyId:                         types.StringValue("kek-key-id"),
						KekKeyVersion:                    types.Int64Value(int64(1)),
						KekKeyringId:                     types.StringValue("kek-keyring-id"),
						KeyPayloadBase64:                 types.StringNull(),
						KeyPayloadBase64WriteOnly:        types.StringNull(),
						KeyPayloadBase64WriteOnlyVersion: types.Int64Value(1),
						ServiceAccount:                   types.StringValue("test-sa@sa.stackit.cloud"),
					},
				},
				configModel: &Model{
					EncryptionParameters: &encryptionParametersModel{
						KeyPayloadBase64WriteOnly: types.StringValue("VGhlIHF1aWNrIGJyb3duIGZveCBqdW1wcyBvdmVyIDEzIGxhenkgZG9ncy4="), // The quick brown fox jumps over 13 lazy dogs.
					},
				},
				source: &sourceModel{
					Type: types.StringValue("volume"),
					Id:   types.StringValue("id"),
				},
			},
			expected: &iaas.CreateVolumePayload{
				Source: &iaas.VolumeSource{
					Type: "volume",
					Id:   "id",
				},
				Labels: map[string]any{},
				EncryptionParameters: &iaas.VolumeEncryptionParameter{
					KekKeyId:       "kek-key-id",
					KekKeyVersion:  int64(1),
					KekKeyringId:   "kek-keyring-id",
					KekProjectId:   nil,
					KeyPayload:     new("VGhlIHF1aWNrIGJyb3duIGZveCBqdW1wcyBvdmVyIDEzIGxhenkgZG9ncy4="),
					ServiceAccount: "test-sa@sa.stackit.cloud",
				},
			},
			isValid: true,
		},
		{
			description: "with volume encryption including key payload via write-only field but write-only version not set",
			args: args{
				planModel: &Model{
					Labels: types.MapNull(types.StringType),
					EncryptionParameters: &encryptionParametersModel{
						KekKeyId:                         types.StringValue("kek-key-id"),
						KekKeyVersion:                    types.Int64Value(int64(1)),
						KekKeyringId:                     types.StringValue("kek-keyring-id"),
						KeyPayloadBase64:                 types.StringNull(),
						KeyPayloadBase64WriteOnly:        types.StringNull(),
						KeyPayloadBase64WriteOnlyVersion: types.Int64Null(),
						ServiceAccount:                   types.StringValue("test-sa@sa.stackit.cloud"),
					},
				},
				configModel: &Model{
					EncryptionParameters: &encryptionParametersModel{
						KeyPayloadBase64WriteOnly: types.StringValue("VGhlIHF1aWNrIGJyb3duIGZveCBqdW1wcyBvdmVyIDEzIGxhenkgZG9ncy4="), // The quick brown fox jumps over 13 lazy dogs.
					},
				},
				source: &sourceModel{
					Type: types.StringValue("volume"),
					Id:   types.StringValue("id"),
				},
			},
			expected: &iaas.CreateVolumePayload{
				Source: &iaas.VolumeSource{
					Type: "volume",
					Id:   "id",
				},
				Labels: map[string]any{},
				EncryptionParameters: &iaas.VolumeEncryptionParameter{
					KekKeyId:      "kek-key-id",
					KekKeyVersion: int64(1),
					KekKeyringId:  "kek-keyring-id",
					KekProjectId:  nil,
					// must be nil because the write-only version is not set
					KeyPayload:     nil,
					ServiceAccount: "test-sa@sa.stackit.cloud",
				},
			},
			isValid: true,
		},
		{
			description: "plan model is nil",
			args: args{
				planModel:   nil,
				configModel: &Model{},
				source:      &sourceModel{},
			},
			expected: nil,
			isValid:  false,
		},
		{
			description: "config model is nil",
			args: args{
				planModel:   &Model{},
				configModel: nil,
				source:      &sourceModel{},
			},
			expected: nil,
			isValid:  false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			output, err := toCreatePayload(context.Background(), tt.args.planModel, tt.args.configModel, tt.args.source)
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
		expected    *iaas.UpdateVolumePayload
		isValid     bool
	}{
		{
			description: "default_ok",
			input: &Model{
				Name: types.StringValue("name"),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"key": types.StringValue("value"),
				}),
				Description: types.StringValue("desc"),
			},
			expected: &iaas.UpdateVolumePayload{
				Name: new("name"),
				Labels: map[string]any{
					"key": "value",
				},
				Description: new("desc"),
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
