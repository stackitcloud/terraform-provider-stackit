package nfsserver

import (
	"context"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	sfs "github.com/stackitcloud/stackit-sdk-go/services/sfs/v1api"
)

func mustDataSourcePlatformManagedEncObj() types.Object {
	return types.ObjectValueMust(dataSourceResourcePoolEncryptionTypes, map[string]attr.Value{
		"platform_managed": types.ObjectValueMust(platformManagedTypes, map[string]attr.Value{}),
		"kmip":             types.ObjectNull(dataSourceKmipTypes),
	})
}

func mustDataSourceKmipEncObj(
	primary []string,
	secondary types.List,
	caCertProps types.List,
	expiresAt types.String,
	issuerName types.String,
	subjectName types.String,
) types.Object {
	primaryElems := make([]attr.Value, 0, len(primary))
	for _, s := range primary {
		primaryElems = append(primaryElems, types.StringValue(s))
	}

	return types.ObjectValueMust(dataSourceResourcePoolEncryptionTypes, map[string]attr.Value{
		"platform_managed": types.ObjectNull(platformManagedTypes),
		"kmip": types.ObjectValueMust(dataSourceKmipTypes, map[string]attr.Value{
			"primary_key_servers":   types.ListValueMust(types.StringType, primaryElems),
			"secondary_key_servers": secondary,
			"server_ca_certs":       caCertProps,
			"client_identity": types.ObjectValueMust(certPropertiesTypes, map[string]attr.Value{
				"expires_at":   expiresAt,
				"issuer_name":  issuerName,
				"subject_name": subjectName,
			}),
		}),
	})
}

func TestMapDataSourceFields(t *testing.T) {
	testTime := time.Date(2027, 6, 15, 12, 0, 0, 0, time.UTC)
	testTimeStr := types.StringValue(testTime.Format(time.RFC3339))

	caPropsList := types.ListValueMust(types.ObjectType{AttrTypes: certPropertiesTypes}, []attr.Value{
		types.ObjectValueMust(certPropertiesTypes, map[string]attr.Value{
			"expires_at":   testTimeStr,
			"issuer_name":  types.StringValue("CN=CA"),
			"subject_name": types.StringValue("CN=CA"),
		}),
	})

	tests := []struct {
		name     string
		state    *dataSourceModel
		region   string
		input    *sfs.NFSServer
		expected *dataSourceModel
		isValid  bool
	}{
		{
			name: "vpc_platform_managed_without_address",
			state: &dataSourceModel{
				ProjectId:   testProjectId,
				NfsServerId: testNfsServerId,
			},
			region: testRegion.ValueString(),
			input: &sfs.NFSServer{
				Id:               testNfsServerId.ValueString(),
				Name:             testName.ValueString(),
				AvailabilityZone: testAvailabilityZone.ValueString(),
				Description:      new(""),
				Network: sfs.NFSServerNetworkOutput{
					NFSServerNetworkOutputVPC: &sfs.NFSServerNetworkOutputVPC{
						Id:   testVpcId.ValueString(),
						Type: sfs.NFSSERVERNETWORKOUTPUTVPCTYPE_VPC,
					},
				},
				ResourcePoolEncryption: &sfs.NFSServerResourcePoolEncryptionOutput{
					NFSServerResourcePoolEncryptionOutputPlatformManaged: &sfs.NFSServerResourcePoolEncryptionOutputPlatformManaged{
						Type: sfs.NFSSERVERRESOURCEPOOLENCRYPTIONOUTPUTPLATFORMMANAGEDTYPE_PLATFORM_MANAGED,
					},
				},
			},
			expected: &dataSourceModel{
				Id:                     testId,
				ProjectId:              testProjectId,
				Region:                 testRegion,
				NfsServerId:            testNfsServerId,
				Name:                   testName,
				AvailabilityZone:       testAvailabilityZone,
				Description:            types.StringNull(),
				Labels:                 types.MapNull(types.StringType),
				Network:                mustVpcNetworkObj(testVpcId.ValueString(), types.StringNull()),
				ResourcePoolEncryption: mustDataSourcePlatformManagedEncObj(),
			},
			isValid: true,
		},
		{
			name: "sna_with_address_description_labels_and_nil_encryption",
			state: &dataSourceModel{
				ProjectId:   testProjectId,
				NfsServerId: testNfsServerId,
			},
			region: testRegion.ValueString(),
			input: &sfs.NFSServer{
				Id:               testNfsServerId.ValueString(),
				Name:             testName.ValueString(),
				AvailabilityZone: testAvailabilityZone.ValueString(),
				Description:      testDescription.ValueStringPointer(),
				Labels:           &map[string]string{"env": "prod", "team": "storage"},
				Network: sfs.NFSServerNetworkOutput{
					NFSServerNetworkOutputSNA: &sfs.NFSServerNetworkOutputSNA{
						Id:      testSnaId.ValueString(),
						Type:    sfs.NFSSERVERNETWORKOUTPUTSNATYPE_SNA,
						Address: new("10.20.30.40"),
					},
				},
			},
			expected: &dataSourceModel{
				Id:               testId,
				ProjectId:        testProjectId,
				Region:           testRegion,
				NfsServerId:      testNfsServerId,
				Name:             testName,
				AvailabilityZone: testAvailabilityZone,
				Description:      testDescription,
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"env":  types.StringValue("prod"),
					"team": types.StringValue("storage"),
				}),
				Network:                mustSnaNetworkObj(testSnaId.ValueString(), types.StringValue("10.20.30.40")),
				ResourcePoolEncryption: types.ObjectNull(dataSourceResourcePoolEncryptionTypes),
			},
			isValid: true,
		},
		{
			name: "vpc_kmip_with_all_fields",
			state: &dataSourceModel{
				ProjectId:   testProjectId,
				NfsServerId: testNfsServerId,
			},
			region: testRegion.ValueString(),
			input: &sfs.NFSServer{
				Id:               testNfsServerId.ValueString(),
				Name:             testName.ValueString(),
				AvailabilityZone: testAvailabilityZone.ValueString(),
				Network: sfs.NFSServerNetworkOutput{
					NFSServerNetworkOutputVPC: &sfs.NFSServerNetworkOutputVPC{
						Id:      testVpcId.ValueString(),
						Type:    sfs.NFSSERVERNETWORKOUTPUTVPCTYPE_VPC,
						Address: new("192.168.1.5"),
					},
				},
				ResourcePoolEncryption: &sfs.NFSServerResourcePoolEncryptionOutput{
					NFSServerResourcePoolEncryptionOutputKMIP: &sfs.NFSServerResourcePoolEncryptionOutputKMIP{
						Type:                sfs.NFSSERVERRESOURCEPOOLENCRYPTIONOUTPUTKMIPTYPE_KMIP,
						PrimaryKeyServers:   []string{"kmip1.example.com:5696"},
						SecondaryKeyServers: []string{"kmip2.example.com:5696"},
						ClientIdentity: sfs.CertProperties{
							ExpiresAt:   testTime,
							IssuerName:  "CN=CA",
							SubjectName: "CN=Client",
						},
						ServerCACerts: []sfs.CertProperties{
							{
								ExpiresAt:   testTime,
								IssuerName:  "CN=CA",
								SubjectName: "CN=CA",
							},
						},
					},
				},
			},
			expected: &dataSourceModel{
				Id:               testId,
				ProjectId:        testProjectId,
				Region:           testRegion,
				NfsServerId:      testNfsServerId,
				Name:             testName,
				AvailabilityZone: testAvailabilityZone,
				Description:      types.StringNull(),
				Labels:           types.MapNull(types.StringType),
				Network:          mustVpcNetworkObj(testVpcId.ValueString(), types.StringValue("192.168.1.5")),
				ResourcePoolEncryption: mustDataSourceKmipEncObj(
					[]string{"kmip1.example.com:5696"},
					types.ListValueMust(types.StringType, []attr.Value{types.StringValue("kmip2.example.com:5696")}),
					caPropsList,
					testTimeStr,
					types.StringValue("CN=CA"),
					types.StringValue("CN=Client"),
				),
			},
			isValid: true,
		},
		{
			name: "vpc_kmip_without_secondary_servers_and_zero_time",
			state: &dataSourceModel{
				ProjectId:   testProjectId,
				NfsServerId: testNfsServerId,
			},
			region: testRegion.ValueString(),
			input: &sfs.NFSServer{
				Id:               testNfsServerId.ValueString(),
				Name:             testName.ValueString(),
				AvailabilityZone: testAvailabilityZone.ValueString(),
				Network: sfs.NFSServerNetworkOutput{
					NFSServerNetworkOutputVPC: &sfs.NFSServerNetworkOutputVPC{
						Id:   testVpcId.ValueString(),
						Type: sfs.NFSSERVERNETWORKOUTPUTVPCTYPE_VPC,
					},
				},
				ResourcePoolEncryption: &sfs.NFSServerResourcePoolEncryptionOutput{
					NFSServerResourcePoolEncryptionOutputKMIP: &sfs.NFSServerResourcePoolEncryptionOutputKMIP{
						Type:              sfs.NFSSERVERRESOURCEPOOLENCRYPTIONOUTPUTKMIPTYPE_KMIP,
						PrimaryKeyServers: []string{"kmip1.example.com:5696"},
						ClientIdentity: sfs.CertProperties{
							IssuerName:  "CN=CA",
							SubjectName: "CN=Client",
						},
					},
				},
			},
			expected: &dataSourceModel{
				Id:               testId,
				ProjectId:        testProjectId,
				Region:           testRegion,
				NfsServerId:      testNfsServerId,
				Name:             testName,
				AvailabilityZone: testAvailabilityZone,
				Description:      types.StringNull(),
				Labels:           types.MapNull(types.StringType),
				Network:          mustVpcNetworkObj(testVpcId.ValueString(), types.StringNull()),
				ResourcePoolEncryption: mustDataSourceKmipEncObj(
					[]string{"kmip1.example.com:5696"},
					types.ListNull(types.StringType),
					types.ListValueMust(types.ObjectType{AttrTypes: certPropertiesTypes}, []attr.Value{}),
					types.StringNull(),
					types.StringValue("CN=CA"),
					types.StringValue("CN=Client"),
				),
			},
			isValid: true,
		},
		{
			name:    "nil_response",
			state:   &dataSourceModel{ProjectId: testProjectId},
			region:  testRegion.ValueString(),
			input:   nil,
			isValid: false,
		},
		{
			name:   "nil_model",
			state:  nil,
			region: testRegion.ValueString(),
			input: &sfs.NFSServer{
				Id: testNfsServerId.ValueString(),
			},
			isValid: false,
		},
		{
			name:    "empty_id",
			state:   &dataSourceModel{ProjectId: testProjectId},
			region:  testRegion.ValueString(),
			input:   &sfs.NFSServer{},
			isValid: false,
		},
		{
			name:   "empty_network_union",
			state:  &dataSourceModel{ProjectId: testProjectId},
			region: testRegion.ValueString(),
			input: &sfs.NFSServer{
				Id: testNfsServerId.ValueString(),
			},
			isValid: false,
		},
		{
			name:   "empty_encryption_union",
			state:  &dataSourceModel{ProjectId: testProjectId},
			region: testRegion.ValueString(),
			input: &sfs.NFSServer{
				Id: testNfsServerId.ValueString(),
				Network: sfs.NFSServerNetworkOutput{
					NFSServerNetworkOutputVPC: &sfs.NFSServerNetworkOutputVPC{
						Id:   testVpcId.ValueString(),
						Type: sfs.NFSSERVERNETWORKOUTPUTVPCTYPE_VPC,
					},
				},
				ResourcePoolEncryption: &sfs.NFSServerResourcePoolEncryptionOutput{},
			},
			isValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			err := mapDataSourceFields(ctx, tt.region, tt.input, tt.state)
			if (err == nil) != tt.isValid {
				t.Fatalf("unexpected error state: err=%v, wantValid=%v", err, tt.isValid)
			}

			if tt.isValid {
				if diff := cmp.Diff(tt.expected, tt.state); diff != "" {
					t.Fatalf("Data does not match (-want +got):\n%s", diff)
				}
			}
		})
	}
}
