package nfsserver

import (
	"context"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	sfs "github.com/stackitcloud/stackit-sdk-go/services/sfs/v1api"
)

var (
	testProjectId        = types.StringValue(uuid.NewString())
	testNfsServerId      = types.StringValue(uuid.NewString())
	testVpcId            = types.StringValue(uuid.NewString())
	testSnaId            = types.StringValue(uuid.NewString())
	testRegion           = types.StringValue("eu01")
	testId               = types.StringValue(testProjectId.ValueString() + "," + testRegion.ValueString() + "," + testNfsServerId.ValueString())
	testAvailabilityZone = types.StringValue("eu01-m")
	testName             = types.StringValue("test-nfs-server")
	testDescription      = types.StringValue("test description")
)

func mustVpcNetworkObj(id string, address types.String) types.Object {
	return types.ObjectValueMust(networkTypes, map[string]attr.Value{
		"address": address,
		"vpc": types.ObjectValueMust(networkTargetTypes, map[string]attr.Value{
			"id": types.StringValue(id),
		}),
		"sna": types.ObjectNull(networkTargetTypes),
	})
}

func mustSnaNetworkObj(id string, address types.String) types.Object {
	return types.ObjectValueMust(networkTypes, map[string]attr.Value{
		"address": address,
		"vpc":     types.ObjectNull(networkTargetTypes),
		"sna": types.ObjectValueMust(networkTargetTypes, map[string]attr.Value{
			"id": types.StringValue(id),
		}),
	})
}

func mustPlatformManagedEncObj() types.Object {
	return types.ObjectValueMust(resourcePoolEncryptionTypes, map[string]attr.Value{
		"platform_managed": types.ObjectValueMust(platformManagedTypes, map[string]attr.Value{}),
		"kmip":             types.ObjectNull(kmipTypes),
	})
}

func mustKmipEncObj(
	primary []string,
	secondary types.List,
	caCerts types.List,
	caCertProps types.List,
	cert types.String,
	privateKeyWo types.String,
	woVersion types.Int64,
	expiresAt types.String,
	issuerName types.String,
	subjectName types.String,
) types.Object {
	primaryElems := make([]attr.Value, 0, len(primary))
	for _, s := range primary {
		primaryElems = append(primaryElems, types.StringValue(s))
	}

	return types.ObjectValueMust(resourcePoolEncryptionTypes, map[string]attr.Value{
		"platform_managed": types.ObjectNull(platformManagedTypes),
		"kmip": types.ObjectValueMust(kmipTypes, map[string]attr.Value{
			"primary_key_servers":       types.ListValueMust(types.StringType, primaryElems),
			"secondary_key_servers":     secondary,
			"server_ca_certs":           caCerts,
			"server_ca_cert_properties": caCertProps,
			"client_identity": types.ObjectValueMust(clientIdentityTypes, map[string]attr.Value{
				"cert":                   cert,
				"private_key_wo":         privateKeyWo,
				"private_key_wo_version": woVersion,
				"expires_at":             expiresAt,
				"issuer_name":            issuerName,
				"subject_name":           subjectName,
			}),
		}),
	})
}

func TestMapFields(t *testing.T) {
	testTime := time.Date(2027, 6, 15, 12, 0, 0, 0, time.UTC)
	testTimeStr := types.StringValue(testTime.Format(time.RFC3339))

	caCertsList := types.ListValueMust(types.StringType, []attr.Value{types.StringValue("ca-pem-1")})
	caPropsList := types.ListValueMust(types.ObjectType{AttrTypes: certPropertiesTypes}, []attr.Value{
		types.ObjectValueMust(certPropertiesTypes, map[string]attr.Value{
			"expires_at":   testTimeStr,
			"issuer_name":  types.StringValue("CN=CA"),
			"subject_name": types.StringValue("CN=CA"),
		}),
	})

	tests := []struct {
		name     string
		state    *Model
		region   string
		input    *sfs.NFSServer
		expected *Model
		isValid  bool
	}{
		{
			name: "vpc_platform_managed_omitted_stays_null",
			state: &Model{
				Id:                     testId,
				ProjectId:              testProjectId,
				Labels:                 types.MapNull(types.StringType),
				ResourcePoolEncryption: types.ObjectNull(resourcePoolEncryptionTypes),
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
					NFSServerResourcePoolEncryptionOutputPlatformManaged: &sfs.NFSServerResourcePoolEncryptionOutputPlatformManaged{
						Type: sfs.NFSSERVERRESOURCEPOOLENCRYPTIONOUTPUTPLATFORMMANAGEDTYPE_PLATFORM_MANAGED,
					},
				},
				State: sfs.NFSSERVERSTATE_CREATED,
			},
			expected: &Model{
				Id:                     testId,
				ProjectId:              testProjectId,
				Region:                 testRegion,
				NfsServerId:            testNfsServerId,
				Name:                   testName,
				AvailabilityZone:       testAvailabilityZone,
				Description:            types.StringNull(),
				Labels:                 types.MapNull(types.StringType),
				Network:                mustVpcNetworkObj(testVpcId.ValueString(), types.StringNull()),
				ResourcePoolEncryption: types.ObjectNull(resourcePoolEncryptionTypes),
			},
			isValid: true,
		},
		{
			name: "sna_with_address_explicit_platform_managed_and_labels",
			state: &Model{
				Id:                     testId,
				ProjectId:              testProjectId,
				Labels:                 types.MapNull(types.StringType),
				ResourcePoolEncryption: mustPlatformManagedEncObj(),
			},
			region: testRegion.ValueString(),
			input: &sfs.NFSServer{
				Id:               testNfsServerId.ValueString(),
				Name:             testName.ValueString(),
				AvailabilityZone: testAvailabilityZone.ValueString(),
				Description:      new(testDescription.ValueString()),
				Labels:           &map[string]string{"env": "dev"},
				Network: sfs.NFSServerNetworkOutput{
					NFSServerNetworkOutputSNA: &sfs.NFSServerNetworkOutputSNA{
						Id:      testSnaId.ValueString(),
						Type:    sfs.NFSSERVERNETWORKOUTPUTSNATYPE_SNA,
						Address: new("10.0.0.42"),
					},
				},
				ResourcePoolEncryption: &sfs.NFSServerResourcePoolEncryptionOutput{
					NFSServerResourcePoolEncryptionOutputPlatformManaged: &sfs.NFSServerResourcePoolEncryptionOutputPlatformManaged{
						Type: sfs.NFSSERVERRESOURCEPOOLENCRYPTIONOUTPUTPLATFORMMANAGEDTYPE_PLATFORM_MANAGED,
					},
				},
				State: sfs.NFSSERVERSTATE_CREATED,
			},
			expected: &Model{
				Id:               testId,
				ProjectId:        testProjectId,
				Region:           testRegion,
				NfsServerId:      testNfsServerId,
				Name:             testName,
				AvailabilityZone: testAvailabilityZone,
				Description:      testDescription,
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"env": types.StringValue("dev"),
				}),
				Network:                mustSnaNetworkObj(testSnaId.ValueString(), types.StringValue("10.0.0.42")),
				ResourcePoolEncryption: mustPlatformManagedEncObj(),
			},
			isValid: true,
		},
		{
			name: "kmip_preserves_inputs_and_clears_write_only",
			state: &Model{
				Id:        testId,
				ProjectId: testProjectId,
				Labels:    types.MapNull(types.StringType),
				ResourcePoolEncryption: mustKmipEncObj(
					[]string{"kmip1.example.com:5696"},
					types.ListNull(types.StringType),
					caCertsList,
					types.ListNull(types.ObjectType{AttrTypes: certPropertiesTypes}),
					types.StringValue("client-cert-pem"),
					types.StringNull(),
					types.Int64Value(2),
					types.StringNull(),
					types.StringNull(),
					types.StringNull(),
				),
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
						Address: new("10.1.2.3"),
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
							SubjectName: "CN=client",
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
				State: sfs.NFSSERVERSTATE_CREATED,
			},
			expected: &Model{
				Id:               testId,
				ProjectId:        testProjectId,
				Region:           testRegion,
				NfsServerId:      testNfsServerId,
				Name:             testName,
				AvailabilityZone: testAvailabilityZone,
				Description:      types.StringNull(),
				Labels:           types.MapNull(types.StringType),
				Network:          mustVpcNetworkObj(testVpcId.ValueString(), types.StringValue("10.1.2.3")),
				ResourcePoolEncryption: mustKmipEncObj(
					[]string{"kmip1.example.com:5696"},
					types.ListValueMust(types.StringType, []attr.Value{types.StringValue("kmip2.example.com:5696")}),
					caCertsList,
					caPropsList,
					types.StringValue("client-cert-pem"),
					types.StringNull(),
					types.Int64Value(2),
					testTimeStr,
					types.StringValue("CN=CA"),
					types.StringValue("CN=client"),
				),
			},
			isValid: true,
		},
		{
			name: "empty_description_from_api_stays_null_when_unset",
			state: &Model{
				Id:                     testId,
				ProjectId:              testProjectId,
				Description:            types.StringNull(),
				Labels:                 types.MapNull(types.StringType),
				ResourcePoolEncryption: types.ObjectNull(resourcePoolEncryptionTypes),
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
				State: sfs.NFSSERVERSTATE_CREATED,
			},
			expected: &Model{
				Id:                     testId,
				ProjectId:              testProjectId,
				Region:                 testRegion,
				NfsServerId:            testNfsServerId,
				Name:                   testName,
				AvailabilityZone:       testAvailabilityZone,
				Description:            types.StringNull(),
				Labels:                 types.MapNull(types.StringType),
				Network:                mustVpcNetworkObj(testVpcId.ValueString(), types.StringNull()),
				ResourcePoolEncryption: types.ObjectNull(resourcePoolEncryptionTypes),
			},
			isValid: true,
		},
		{
			name: "empty_description_preserved_when_explicitly_empty",
			state: &Model{
				Id:                     testId,
				ProjectId:              testProjectId,
				Description:            types.StringValue(""),
				Labels:                 types.MapNull(types.StringType),
				ResourcePoolEncryption: types.ObjectNull(resourcePoolEncryptionTypes),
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
				State: sfs.NFSSERVERSTATE_CREATED,
			},
			expected: &Model{
				Id:                     testId,
				ProjectId:              testProjectId,
				Region:                 testRegion,
				NfsServerId:            testNfsServerId,
				Name:                   testName,
				AvailabilityZone:       testAvailabilityZone,
				Description:            types.StringValue(""),
				Labels:                 types.MapNull(types.StringType),
				Network:                mustVpcNetworkObj(testVpcId.ValueString(), types.StringNull()),
				ResourcePoolEncryption: types.ObjectNull(resourcePoolEncryptionTypes),
			},
			isValid: true,
		},
		{
			name:    "nil_response",
			state:   &Model{},
			region:  testRegion.ValueString(),
			input:   nil,
			isValid: false,
		},
		{
			name:    "nil_model",
			state:   nil,
			region:  testRegion.ValueString(),
			input:   &sfs.NFSServer{Id: testNfsServerId.ValueString()},
			isValid: false,
		},
		{
			name:    "missing_id",
			state:   &Model{},
			region:  testRegion.ValueString(),
			input:   &sfs.NFSServer{},
			isValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := mapFields(context.Background(), tt.region, tt.input, tt.state)
			if !tt.isValid && err == nil {
				t.Fatalf("expected error, got nil")
			}

			if tt.isValid && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.isValid {
				if diff := cmp.Diff(tt.expected, tt.state); diff != "" {
					t.Fatalf("mapped model mismatch (-want +got):\n%s", diff)
				}
			}
		})
	}
}

func TestToCreatePayload(t *testing.T) {
	caCertsList := types.ListValueMust(types.StringType, []attr.Value{types.StringValue("ca-pem-1")})
	emptyCertProps := types.ListNull(types.ObjectType{AttrTypes: certPropertiesTypes})

	tests := []struct {
		name        string
		planModel   *Model
		configModel *Model
		expected    *sfs.CreateNFSServerPayload
		isValid     bool
	}{
		{
			name: "vpc_platform_managed",
			planModel: &Model{
				Name:                   testName,
				AvailabilityZone:       testAvailabilityZone,
				Description:            testDescription,
				Labels:                 types.MapValueMust(types.StringType, map[string]attr.Value{"env": types.StringValue("dev")}),
				Network:                mustVpcNetworkObj(testVpcId.ValueString(), types.StringNull()),
				ResourcePoolEncryption: mustPlatformManagedEncObj(),
			},
			configModel: &Model{},
			expected: &sfs.CreateNFSServerPayload{
				AvailabilityZone: testAvailabilityZone.ValueString(),
				Description:      new(testDescription.ValueString()),
				Labels:           &map[string]string{"env": "dev"},
				Name:             testName.ValueString(),
				Network: sfs.CreateNFSServerNetworkInput{
					CreateNFSServerNetworkInputVPC: &sfs.CreateNFSServerNetworkInputVPC{
						Id:   testVpcId.ValueString(),
						Type: sfs.CREATENFSSERVERNETWORKINPUTVPCTYPE_VPC,
					},
				},
				ResourcePoolEncryption: &sfs.CreateNFSServerResourcePoolEncryptionInput{
					CreateNFSServerResourcePoolEncryptionInputPlatformManaged: &sfs.CreateNFSServerResourcePoolEncryptionInputPlatformManaged{
						Type: sfs.CREATENFSSERVERRESOURCEPOOLENCRYPTIONINPUTPLATFORMMANAGEDTYPE_PLATFORM_MANAGED,
					},
				},
			},
			isValid: true,
		},
		{
			name: "sna_kmip_write_only",
			planModel: &Model{
				Name:             testName,
				AvailabilityZone: testAvailabilityZone,
				Description:      types.StringNull(),
				Labels:           types.MapNull(types.StringType),
				Network:          mustSnaNetworkObj(testSnaId.ValueString(), types.StringNull()),
				ResourcePoolEncryption: mustKmipEncObj(
					[]string{"kmip1.example.com:5696"},
					types.ListValueMust(types.StringType, []attr.Value{types.StringValue("kmip2.example.com:5696")}),
					caCertsList,
					emptyCertProps,
					types.StringValue("client-cert-pem"),
					types.StringNull(), // plan never contains write-only value
					types.Int64Value(1),
					types.StringNull(),
					types.StringNull(),
					types.StringNull(),
				),
			},
			configModel: &Model{
				ResourcePoolEncryption: mustKmipEncObj(
					[]string{"kmip1.example.com:5696"},
					types.ListValueMust(types.StringType, []attr.Value{types.StringValue("kmip2.example.com:5696")}),
					caCertsList,
					emptyCertProps,
					types.StringValue("client-cert-pem"),
					types.StringValue("secret-private-key-pem"), // only in configModel
					types.Int64Value(1),
					types.StringNull(),
					types.StringNull(),
					types.StringNull(),
				),
			},
			expected: &sfs.CreateNFSServerPayload{
				AvailabilityZone: testAvailabilityZone.ValueString(),
				Name:             testName.ValueString(),
				Network: sfs.CreateNFSServerNetworkInput{
					CreateNFSServerNetworkInputSNA: &sfs.CreateNFSServerNetworkInputSNA{
						Id:   testSnaId.ValueString(),
						Type: sfs.CREATENFSSERVERNETWORKINPUTSNATYPE_SNA,
					},
				},
				ResourcePoolEncryption: &sfs.CreateNFSServerResourcePoolEncryptionInput{
					CreateNFSServerResourcePoolEncryptionInputKMIP: &sfs.CreateNFSServerResourcePoolEncryptionInputKMIP{
						Type: sfs.CREATENFSSERVERRESOURCEPOOLENCRYPTIONINPUTKMIPTYPE_KMIP,
						ClientIdentity: sfs.CertKeyPair{
							Cert:       "client-cert-pem",
							PrivateKey: "secret-private-key-pem",
						},
						PrimaryKeyServers:   []string{"kmip1.example.com:5696"},
						SecondaryKeyServers: []string{"kmip2.example.com:5696"},
						ServerCACerts:       []string{"ca-pem-1"},
					},
				},
			},
			isValid: true,
		},
		{
			name: "kmip_missing_private_key_wo_in_config",
			planModel: &Model{
				Name:             testName,
				AvailabilityZone: testAvailabilityZone,
				Network:          mustVpcNetworkObj(testVpcId.ValueString(), types.StringNull()),
				ResourcePoolEncryption: mustKmipEncObj(
					[]string{"kmip1.example.com:5696"},
					types.ListNull(types.StringType),
					caCertsList,
					emptyCertProps,
					types.StringValue("client-cert-pem"),
					types.StringNull(),
					types.Int64Value(1),
					types.StringNull(),
					types.StringNull(),
					types.StringNull(),
				),
			},
			configModel: &Model{
				ResourcePoolEncryption: types.ObjectNull(resourcePoolEncryptionTypes),
			},
			isValid: false,
		},
		{
			name:        "nil_plan_model",
			planModel:   nil,
			configModel: &Model{},
			isValid:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := toCreatePayload(context.Background(), tt.planModel, tt.configModel)
			if !tt.isValid && err == nil {
				t.Fatalf("expected error, got nil")
			}

			if tt.isValid && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.isValid {
				if diff := cmp.Diff(tt.expected, got); diff != "" {
					t.Fatalf("create payload mismatch (-want +got):\n%s", diff)
				}
			}
		})
	}
}

func TestToUpdatePayload(t *testing.T) {
	caCertsV1 := types.ListValueMust(types.StringType, []attr.Value{types.StringValue("ca-pem-1")})
	caCertsV2 := types.ListValueMust(types.StringType, []attr.Value{types.StringValue("ca-pem-2")})
	emptyCertProps := types.ListNull(types.ObjectType{AttrTypes: certPropertiesTypes})

	baseKmipState := mustKmipEncObj(
		[]string{"kmip1.example.com:5696"},
		types.ListNull(types.StringType),
		caCertsV1,
		emptyCertProps,
		types.StringValue("client-cert-v1"),
		types.StringNull(),
		types.Int64Value(1),
		types.StringNull(),
		types.StringNull(),
		types.StringNull(),
	)

	tests := []struct {
		name        string
		planModel   *Model
		stateModel  *Model
		configModel *Model
		expected    *sfs.UpdateNFSServerPayload
		isValid     bool
	}{
		{
			name: "metadata_only_update_skips_kmip_payload",
			planModel: &Model{
				Name:                   types.StringValue("renamed"),
				Description:            types.StringValue("updated desc"),
				Labels:                 types.MapValueMust(types.StringType, map[string]attr.Value{"k": types.StringValue("v")}),
				ResourcePoolEncryption: baseKmipState,
			},
			stateModel: &Model{
				Name:                   testName,
				Description:            testDescription,
				Labels:                 types.MapNull(types.StringType),
				ResourcePoolEncryption: baseKmipState,
			},
			configModel: &Model{
				ResourcePoolEncryption: baseKmipState,
			},
			expected: &sfs.UpdateNFSServerPayload{
				Name:        new("renamed"),
				Description: new("updated desc"),
				Labels:      &map[string]string{"k": "v"},
			},
			isValid: true,
		},
		{
			name: "kmip_private_key_wo_version_bump_rotates_client_identity",
			planModel: &Model{
				Name:        testName,
				Description: types.StringNull(),
				Labels:      types.MapNull(types.StringType),
				ResourcePoolEncryption: mustKmipEncObj(
					[]string{"kmip1.example.com:5696"},
					types.ListNull(types.StringType),
					caCertsV1,
					emptyCertProps,
					types.StringValue("client-cert-v1"),
					types.StringNull(),
					types.Int64Value(2), // bumped from 1 to 2
					types.StringNull(),
					types.StringNull(),
					types.StringNull(),
				),
			},
			stateModel: &Model{
				Name:                   testName,
				ResourcePoolEncryption: baseKmipState,
			},
			configModel: &Model{
				ResourcePoolEncryption: mustKmipEncObj(
					[]string{"kmip1.example.com:5696"},
					types.ListNull(types.StringType),
					caCertsV1,
					emptyCertProps,
					types.StringValue("client-cert-v1"),
					types.StringValue("rotated-key-pem"),
					types.Int64Value(2),
					types.StringNull(),
					types.StringNull(),
					types.StringNull(),
				),
			},
			expected: &sfs.UpdateNFSServerPayload{
				Name:        new(testName.ValueString()),
				Description: new(""),
				Labels:      &map[string]string{},
				ResourcePoolEncryption: &sfs.UpdateNFSServerResourcePoolEncryptionInput{
					UpdateNFSServerResourcePoolEncryptionInputKMIP: &sfs.UpdateNFSServerResourcePoolEncryptionInputKMIP{
						Type: sfs.UPDATENFSSERVERRESOURCEPOOLENCRYPTIONINPUTKMIPTYPE_KMIP,
						ClientIdentity: &sfs.CertKeyPair{
							Cert:       "client-cert-v1",
							PrivateKey: "rotated-key-pem",
						},
					},
				},
			},
			isValid: true,
		},
		{
			name: "kmip_secondary_servers_and_ca_certs_update_without_client_identity",
			planModel: &Model{
				Name:        testName,
				Description: types.StringNull(),
				Labels:      types.MapNull(types.StringType),
				ResourcePoolEncryption: mustKmipEncObj(
					[]string{"kmip1.example.com:5696"},
					types.ListValueMust(types.StringType, []attr.Value{types.StringValue("kmip2.example.com:5696")}),
					caCertsV2,
					emptyCertProps,
					types.StringValue("client-cert-v1"),
					types.StringNull(),
					types.Int64Value(1), // unchanged
					types.StringNull(),
					types.StringNull(),
					types.StringNull(),
				),
			},
			stateModel: &Model{
				Name:                   testName,
				ResourcePoolEncryption: baseKmipState,
			},
			configModel: &Model{
				ResourcePoolEncryption: baseKmipState,
			},
			expected: &sfs.UpdateNFSServerPayload{
				Name:        new(testName.ValueString()),
				Description: new(""),
				Labels:      &map[string]string{},
				ResourcePoolEncryption: &sfs.UpdateNFSServerResourcePoolEncryptionInput{
					UpdateNFSServerResourcePoolEncryptionInputKMIP: &sfs.UpdateNFSServerResourcePoolEncryptionInputKMIP{
						Type:                sfs.UPDATENFSSERVERRESOURCEPOOLENCRYPTIONINPUTKMIPTYPE_KMIP,
						SecondaryKeyServers: []string{"kmip2.example.com:5696"},
						ServerCACerts:       []string{"ca-pem-2"},
					},
				},
			},
			isValid: true,
		},
		{
			name: "kmip_cert_change_includes_private_key_wo_from_config",
			planModel: &Model{
				Name:        testName,
				Description: types.StringNull(),
				Labels:      types.MapNull(types.StringType),
				ResourcePoolEncryption: mustKmipEncObj(
					[]string{"kmip1.example.com:5696"},
					types.ListNull(types.StringType),
					caCertsV1,
					emptyCertProps,
					types.StringValue("client-cert-v2"), // cert changed
					types.StringNull(),
					types.Int64Value(1),
					types.StringNull(),
					types.StringNull(),
					types.StringNull(),
				),
			},
			stateModel: &Model{
				Name:                   testName,
				ResourcePoolEncryption: baseKmipState,
			},
			configModel: &Model{
				ResourcePoolEncryption: mustKmipEncObj(
					[]string{"kmip1.example.com:5696"},
					types.ListNull(types.StringType),
					caCertsV1,
					emptyCertProps,
					types.StringValue("client-cert-v2"),
					types.StringValue("existing-key-pem"),
					types.Int64Value(1),
					types.StringNull(),
					types.StringNull(),
					types.StringNull(),
				),
			},
			expected: &sfs.UpdateNFSServerPayload{
				Name:        new(testName.ValueString()),
				Description: new(""),
				Labels:      &map[string]string{},
				ResourcePoolEncryption: &sfs.UpdateNFSServerResourcePoolEncryptionInput{
					UpdateNFSServerResourcePoolEncryptionInputKMIP: &sfs.UpdateNFSServerResourcePoolEncryptionInputKMIP{
						Type: sfs.UPDATENFSSERVERRESOURCEPOOLENCRYPTIONINPUTKMIPTYPE_KMIP,
						ClientIdentity: &sfs.CertKeyPair{
							Cert:       "client-cert-v2",
							PrivateKey: "existing-key-pem",
						},
					},
				},
			},
			isValid: true,
		},
		{
			name: "clearing_description_sends_empty_string",
			planModel: &Model{
				Name:                   testName,
				Description:            types.StringNull(),
				Labels:                 types.MapNull(types.StringType),
				ResourcePoolEncryption: types.ObjectNull(resourcePoolEncryptionTypes),
			},
			stateModel: &Model{
				Name:                   testName,
				Description:            testDescription,
				Labels:                 types.MapNull(types.StringType),
				ResourcePoolEncryption: types.ObjectNull(resourcePoolEncryptionTypes),
			},
			configModel: &Model{},
			expected: &sfs.UpdateNFSServerPayload{
				Name:        new(testName.ValueString()),
				Description: new(""),
				Labels:      &map[string]string{},
			},
			isValid: true,
		},
		{
			name: "clearing_secondary_key_servers_sends_empty_slice",
			planModel: &Model{
				Name:                   testName,
				Description:            types.StringNull(),
				Labels:                 types.MapNull(types.StringType),
				ResourcePoolEncryption: baseKmipState,
			},
			stateModel: &Model{
				Name: testName,
				ResourcePoolEncryption: mustKmipEncObj(
					[]string{"kmip1.example.com:5696"},
					types.ListValueMust(types.StringType, []attr.Value{types.StringValue("kmip2.example.com:5696")}),
					caCertsV1,
					emptyCertProps,
					types.StringValue("client-cert-v1"),
					types.StringNull(),
					types.Int64Value(1),
					types.StringNull(),
					types.StringNull(),
					types.StringNull(),
				),
			},
			configModel: &Model{
				ResourcePoolEncryption: baseKmipState,
			},
			expected: &sfs.UpdateNFSServerPayload{
				Name:        new(testName.ValueString()),
				Description: new(""),
				Labels:      &map[string]string{},
				ResourcePoolEncryption: &sfs.UpdateNFSServerResourcePoolEncryptionInput{
					UpdateNFSServerResourcePoolEncryptionInputKMIP: &sfs.UpdateNFSServerResourcePoolEncryptionInputKMIP{
						Type:                sfs.UPDATENFSSERVERRESOURCEPOOLENCRYPTIONINPUTKMIPTYPE_KMIP,
						SecondaryKeyServers: []string{},
					},
				},
			},
			isValid: true,
		},
		{
			name:        "nil_plan_model",
			planModel:   nil,
			stateModel:  &Model{},
			configModel: &Model{},
			isValid:     false,
		},
		{
			name:        "nil_state_model",
			planModel:   &Model{},
			stateModel:  nil,
			configModel: &Model{},
			isValid:     false,
		},
		{
			name:        "nil_config_model",
			planModel:   &Model{},
			stateModel:  &Model{},
			configModel: nil,
			isValid:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := toUpdatePayload(context.Background(), tt.planModel, tt.stateModel, tt.configModel)
			if !tt.isValid && err == nil {
				t.Fatalf("expected error, got nil")
			}

			if tt.isValid && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.isValid {
				if diff := cmp.Diff(tt.expected, got); diff != "" {
					t.Fatalf("update payload mismatch (-want +got):\n%s", diff)
				}
			}
		})
	}
}
