package ske

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/stackitcloud/stackit-sdk-go/core/oapierror"
	ske "github.com/stackitcloud/stackit-sdk-go/services/ske/v2api"

	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/conversion"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/core"
)

const testRegion = "region"

func TestMapFields(t *testing.T) {
	cs := ske.ClusterStatusState("OK")

	tests := []struct {
		description     string
		stateExtensions types.Object
		stateNodePools  types.List
		input           *ske.Cluster
		region          string
		expected        Model
		isValid         bool
	}{
		{
			description:     "default_values",
			stateExtensions: types.ObjectNull(extensionsTypes),
			stateNodePools:  types.ListNull(types.ObjectType{AttrTypes: nodePoolTypes}),
			input: &ske.Cluster{
				Name: new("name"),
				Access: &ske.Access{
					Idp: &ske.IDP{
						Enabled: false,
						Type:    "stackit",
					},
				},
			},
			region: testRegion,
			expected: Model{
				Id:                    types.StringValue("pid,region,name"),
				ProjectId:             types.StringValue("pid"),
				Name:                  types.StringValue("name"),
				NodePools:             types.ListNull(types.ObjectType{AttrTypes: nodePoolTypes}),
				Maintenance:           types.ObjectNull(maintenanceTypes),
				Network:               types.ObjectNull(networkTypes),
				Hibernations:          types.ListNull(types.ObjectType{AttrTypes: hibernationTypes}),
				Extensions:            types.ObjectNull(extensionsTypes),
				EgressAddressRanges:   types.ListNull(types.StringType),
				PodAddressRanges:      types.ListNull(types.StringType),
				ServiceAccountIssuer:  types.StringNull(),
				Region:                types.StringValue(testRegion),
				KubernetesVersionUsed: types.StringValue(""),
				Access:                defaultAccess,
			},
			isValid: true,
		},
		{
			description:     "simple_values",
			stateExtensions: types.ObjectNull(extensionsTypes),
			stateNodePools:  types.ListNull(types.ObjectType{AttrTypes: nodePoolTypes}),
			input: &ske.Cluster{
				Extensions: &ske.Extension{
					Acl: &ske.ACL{
						AllowedCidrs: []string{"cidr1"},
						Enabled:      true,
					},
					Observability: &ske.Observability{
						InstanceId: "aid",
						Enabled:    true,
					},
					Dns: &ske.DNS{
						Zones:      []string{"foo.onstackit.cloud"},
						Enabled:    true,
						GatewayApi: new(true),
					},
					ApplicationLoadBalancer: &ske.ApplicationLoadBalancer{
						Enabled: true,
					},
				},
				Hibernation: &ske.Hibernation{
					Schedules: []ske.HibernationSchedule{
						{
							End:      "2",
							Start:    "1",
							Timezone: new("CET"),
						},
					},
				},
				Kubernetes: ske.Kubernetes{
					Version: "1.2.3",
				},
				Maintenance: &ske.Maintenance{
					AutoUpdate: &ske.MaintenanceAutoUpdate{
						KubernetesVersion:   new(true),
						MachineImageVersion: new(true),
					},
					TimeWindow: &ske.TimeWindow{
						Start: time.Date(0, 1, 2, 3, 4, 5, 6, time.FixedZone("UTC+6:00", 6*60*60)),
						End:   time.Date(10, 11, 12, 13, 14, 15, 0, time.UTC),
					},
				},
				Network: &ske.Network{
					Id: new("nid"),
					ControlPlane: &ske.V2ControlPlaneNetwork{
						AccessScope: ske.ACCESSSCOPE_SNA.Ptr(),
					},
				},
				Name: new("name"),
				Nodepools: []ske.Nodepool{
					{
						AllowSystemComponents: new(true),
						AvailabilityZones:     []string{"z1", "z2"},
						Cri: &ske.CRI{
							Name: new(ske.NAMEOFTHECRILIBRARY_CONTAINERD),
						},
						Labels: &map[string]string{"k": "v"},
						Machine: ske.Machine{
							Image: ske.Image{
								Name:    "os",
								Version: "os-ver",
							},
							Type: "B",
						},
						MaxSurge:       new(int32(3)),
						MaxUnavailable: nil,
						Maximum:        5,
						Minimum:        1,
						Name:           "node",
						Taints: []ske.Taint{
							{
								Effect: "NoExecute",
								Key:    "key",
								Value:  new("value"),
							},
						},
						Volume: ske.Volume{
							Size: 3,
							Type: new("type"),
						},
					},
				},
				Status: &ske.ClusterStatus{
					Aggregated:           &cs,
					Error:                nil,
					Hibernated:           nil,
					EgressAddressRanges:  []string{"0.0.0.0/32", "1.1.1.1/32"},
					PodAddressRanges:     []string{"0.0.0.0/32", "1.1.1.1/32"},
					ServiceAccountIssuer: new("issuer"),
				},
				Access: &ske.Access{
					Idp: &ske.IDP{
						Enabled: true,
						Type:    "stackit",
					},
				},
			},
			region: testRegion,
			expected: Model{
				Id:                    types.StringValue("pid,region,name"),
				ProjectId:             types.StringValue("pid"),
				Name:                  types.StringValue("name"),
				KubernetesVersionUsed: types.StringValue("1.2.3"),
				EgressAddressRanges: types.ListValueMust(
					types.StringType,
					[]attr.Value{
						types.StringValue("0.0.0.0/32"),
						types.StringValue("1.1.1.1/32"),
					},
				),
				PodAddressRanges: types.ListValueMust(
					types.StringType,
					[]attr.Value{
						types.StringValue("0.0.0.0/32"),
						types.StringValue("1.1.1.1/32"),
					},
				),
				ServiceAccountIssuer: types.StringValue("issuer"),
				NodePools: types.ListValueMust(
					types.ObjectType{AttrTypes: nodePoolTypes},
					[]attr.Value{
						types.ObjectValueMust(
							nodePoolTypes,
							map[string]attr.Value{
								"name":            types.StringValue("node"),
								"machine_type":    types.StringValue("B"),
								"os_name":         types.StringValue("os"),
								"os_version":      types.StringNull(),
								"os_version_min":  types.StringNull(),
								"os_version_used": types.StringValue("os-ver"),
								"minimum":         types.Int32Value(1),
								"maximum":         types.Int32Value(5),
								"max_surge":       types.Int32Value(3),
								"max_unavailable": types.Int32Null(),
								"volume_type":     types.StringValue("type"),
								"volume_size":     types.Int32Value(3),
								"labels": types.MapValueMust(
									types.StringType,
									map[string]attr.Value{
										"k": types.StringValue("v"),
									},
								),
								"taints": types.ListValueMust(
									types.ObjectType{AttrTypes: taintTypes},
									[]attr.Value{
										types.ObjectValueMust(
											taintTypes,
											map[string]attr.Value{
												"effect": types.StringValue("NoExecute"),
												"key":    types.StringValue("key"),
												"value":  types.StringValue("value"),
											},
										),
									},
								),
								"cri":  types.StringValue("containerd"),
								"kata": types.BoolValue(false),
								"availability_zones": types.ListValueMust(
									types.StringType,
									[]attr.Value{
										types.StringValue("z1"),
										types.StringValue("z2"),
									},
								),
								"allow_system_components": types.BoolValue(true),
							},
						),
					},
				),
				Maintenance: types.ObjectValueMust(maintenanceTypes, map[string]attr.Value{
					"enable_kubernetes_version_updates":    types.BoolValue(true),
					"enable_machine_image_version_updates": types.BoolValue(true),
					"start":                                types.StringValue("03:04:05+06:00"),
					"end":                                  types.StringValue("13:14:15Z"),
				}),
				Network: types.ObjectValueMust(networkTypes, map[string]attr.Value{
					"id": types.StringValue("nid"),
					"control_plane": types.ObjectValueMust(controlPlaneTypes, map[string]attr.Value{
						"access_scope": types.StringValue("SNA"),
					}),
				}),
				Hibernations: types.ListValueMust(
					types.ObjectType{AttrTypes: hibernationTypes},
					[]attr.Value{
						types.ObjectValueMust(
							hibernationTypes,
							map[string]attr.Value{
								"start":    types.StringValue("1"),
								"end":      types.StringValue("2"),
								"timezone": types.StringValue("CET"),
							},
						),
					},
				),
				Extensions: types.ObjectValueMust(extensionsTypes, map[string]attr.Value{
					"acl": types.ObjectValueMust(aclTypes, map[string]attr.Value{
						"enabled": types.BoolValue(true),
						"allowed_cidrs": types.ListValueMust(types.StringType, []attr.Value{
							types.StringValue("cidr1"),
						}),
					}),
					"argus": types.ObjectNull(argusTypes),
					"observability": types.ObjectValueMust(observabilityTypes, map[string]attr.Value{
						"enabled":     types.BoolValue(true),
						"instance_id": types.StringValue("aid"),
					}),
					"dns": types.ObjectValueMust(dnsTypes, map[string]attr.Value{
						"enabled": types.BoolValue(true),
						"zones": types.ListValueMust(types.StringType, []attr.Value{
							types.StringValue("foo.onstackit.cloud"),
						}),
						"gateway_api": types.BoolValue(true),
					}),
					"application_load_balancer": types.ObjectValueMust(applicationLoadBalancerTypes, map[string]attr.Value{
						"enabled": types.BoolValue(true),
					}),
				}),
				Region: types.StringValue(testRegion),
				Access: types.ObjectValueMust(accessTypes, map[string]attr.Value{
					"idp": types.ObjectValueMust(idpTypes, map[string]attr.Value{
						"enabled": types.BoolValue(true),
						"type":    types.StringValue("stackit"),
					}),
				}),
			},
			isValid: true,
		},
		{
			description:     "empty_network",
			stateExtensions: types.ObjectNull(extensionsTypes),
			stateNodePools:  types.ListNull(types.ObjectType{AttrTypes: nodePoolTypes}),
			input: &ske.Cluster{
				Name:    new("name"),
				Network: &ske.Network{},
				Access: &ske.Access{
					Idp: &ske.IDP{
						Enabled: false,
						Type:    "stackit",
					},
				},
			},
			region: testRegion,
			expected: Model{
				Id:                    types.StringValue("pid,region,name"),
				ProjectId:             types.StringValue("pid"),
				Name:                  types.StringValue("name"),
				NodePools:             types.ListNull(types.ObjectType{AttrTypes: nodePoolTypes}),
				Maintenance:           types.ObjectNull(maintenanceTypes),
				Network:               types.ObjectNull(networkTypes),
				Hibernations:          types.ListNull(types.ObjectType{AttrTypes: hibernationTypes}),
				Extensions:            types.ObjectNull(extensionsTypes),
				EgressAddressRanges:   types.ListNull(types.StringType),
				PodAddressRanges:      types.ListNull(types.StringType),
				ServiceAccountIssuer:  types.StringNull(),
				KubernetesVersionUsed: types.StringValue(""),
				Region:                types.StringValue(testRegion),
				Access:                defaultAccess,
			},
			isValid: true,
		},
		{
			description:     "extensions_mixed_values",
			stateExtensions: types.ObjectNull(extensionsTypes),
			stateNodePools:  types.ListNull(types.ObjectType{AttrTypes: nodePoolTypes}),
			input: &ske.Cluster{
				Extensions: &ske.Extension{
					Acl: &ske.ACL{
						AllowedCidrs: nil,
						Enabled:      true,
					},
					Observability: &ske.Observability{
						InstanceId: "",
						Enabled:    true,
					},
					Dns: &ske.DNS{
						Zones:   nil,
						Enabled: true,
					},
					ApplicationLoadBalancer: &ske.ApplicationLoadBalancer{
						Enabled: true,
					},
				},
				Name: new("name"),
				Access: &ske.Access{
					Idp: &ske.IDP{
						Enabled: false,
						Type:    "stackit",
					},
				},
			},
			region: testRegion,
			expected: Model{
				Id:                   types.StringValue("pid,region,name"),
				ProjectId:            types.StringValue("pid"),
				Name:                 types.StringValue("name"),
				NodePools:            types.ListNull(types.ObjectType{AttrTypes: nodePoolTypes}),
				Maintenance:          types.ObjectNull(maintenanceTypes),
				Hibernations:         types.ListNull(types.ObjectType{AttrTypes: hibernationTypes}),
				EgressAddressRanges:  types.ListNull(types.StringType),
				PodAddressRanges:     types.ListNull(types.StringType),
				ServiceAccountIssuer: types.StringNull(),
				Extensions: types.ObjectValueMust(extensionsTypes, map[string]attr.Value{
					"acl": types.ObjectValueMust(aclTypes, map[string]attr.Value{
						"enabled":       types.BoolValue(true),
						"allowed_cidrs": types.ListNull(types.StringType),
					}),
					"argus": types.ObjectNull(argusTypes),
					"observability": types.ObjectValueMust(observabilityTypes, map[string]attr.Value{
						"enabled":     types.BoolValue(true),
						"instance_id": types.StringValue(""),
					}),
					"dns": types.ObjectValueMust(dnsTypes, map[string]attr.Value{
						"enabled":     types.BoolValue(true),
						"zones":       types.ListNull(types.StringType),
						"gateway_api": types.BoolNull(),
					}),
					"application_load_balancer": types.ObjectValueMust(applicationLoadBalancerTypes, map[string]attr.Value{
						"enabled": types.BoolValue(true),
					}),
				}),
				KubernetesVersionUsed: types.StringValue(""),
				Region:                types.StringValue(testRegion),
				Access:                defaultAccess,
			},
			isValid: true,
		},
		{
			description: "extensions_disabled",
			stateExtensions: types.ObjectValueMust(extensionsTypes, map[string]attr.Value{
				"acl": types.ObjectValueMust(aclTypes, map[string]attr.Value{
					"enabled":       types.BoolValue(false),
					"allowed_cidrs": types.ListNull(types.StringType),
				}),
				"argus": types.ObjectNull(argusTypes),
				"observability": types.ObjectValueMust(observabilityTypes, map[string]attr.Value{
					"enabled":     types.BoolValue(false),
					"instance_id": types.StringNull(),
				}),
				"dns": types.ObjectValueMust(dnsTypes, map[string]attr.Value{
					"enabled":     types.BoolValue(false),
					"zones":       types.ListNull(types.StringType),
					"gateway_api": types.BoolNull(),
				}),
				"application_load_balancer": types.ObjectValueMust(applicationLoadBalancerTypes, map[string]attr.Value{
					"enabled": types.BoolValue(false),
				}),
			}),
			stateNodePools: types.ListNull(types.ObjectType{AttrTypes: nodePoolTypes}),
			input: &ske.Cluster{
				Extensions: &ske.Extension{},
				Name:       new("name"),
				Access: &ske.Access{
					Idp: &ske.IDP{
						Enabled: false,
						Type:    "stackit",
					},
				},
			},
			region: testRegion,
			expected: Model{
				Id:                   types.StringValue("pid,region,name"),
				ProjectId:            types.StringValue("pid"),
				Name:                 types.StringValue("name"),
				NodePools:            types.ListNull(types.ObjectType{AttrTypes: nodePoolTypes}),
				Maintenance:          types.ObjectNull(maintenanceTypes),
				Hibernations:         types.ListNull(types.ObjectType{AttrTypes: hibernationTypes}),
				EgressAddressRanges:  types.ListNull(types.StringType),
				PodAddressRanges:     types.ListNull(types.StringType),
				ServiceAccountIssuer: types.StringNull(),
				Extensions: types.ObjectValueMust(extensionsTypes, map[string]attr.Value{
					"acl": types.ObjectValueMust(aclTypes, map[string]attr.Value{
						"enabled":       types.BoolValue(false),
						"allowed_cidrs": types.ListNull(types.StringType),
					}),
					"argus": types.ObjectNull(argusTypes),
					"observability": types.ObjectValueMust(observabilityTypes, map[string]attr.Value{
						"enabled":     types.BoolValue(false),
						"instance_id": types.StringNull(),
					}),
					"dns": types.ObjectValueMust(dnsTypes, map[string]attr.Value{
						"enabled":     types.BoolValue(false),
						"zones":       types.ListNull(types.StringType),
						"gateway_api": types.BoolNull(),
					}),
					"application_load_balancer": types.ObjectValueMust(applicationLoadBalancerTypes, map[string]attr.Value{
						"enabled": types.BoolValue(false),
					}),
				}),
				KubernetesVersionUsed: types.StringValue(""),
				Region:                types.StringValue(testRegion),
				Access:                defaultAccess,
			},
			isValid: true,
		},
		{
			description: "extensions_only_observability_disabled",
			stateExtensions: types.ObjectValueMust(extensionsTypes, map[string]attr.Value{
				"acl": types.ObjectValueMust(aclTypes, map[string]attr.Value{
					"enabled": types.BoolValue(true),
					"allowed_cidrs": types.ListValueMust(types.StringType, []attr.Value{
						types.StringValue("cidr1"),
					}),
				}),
				"argus": types.ObjectNull(argusTypes),
				"observability": types.ObjectValueMust(observabilityTypes, map[string]attr.Value{
					"enabled":     types.BoolValue(false),
					"instance_id": types.StringValue("id"),
				}),
				"dns": types.ObjectValueMust(dnsTypes, map[string]attr.Value{
					"enabled":     types.BoolValue(true),
					"zones":       types.ListNull(types.StringType),
					"gateway_api": types.BoolValue(true),
				}),
				"application_load_balancer": types.ObjectValueMust(applicationLoadBalancerTypes, map[string]attr.Value{
					"enabled": types.BoolValue(false),
				}),
			}),
			stateNodePools: types.ListNull(types.ObjectType{AttrTypes: nodePoolTypes}),
			input: &ske.Cluster{
				Extensions: &ske.Extension{
					Acl: &ske.ACL{
						AllowedCidrs: []string{"cidr1"},
						Enabled:      true,
					},
					Dns: &ske.DNS{
						Zones:      nil,
						Enabled:    true,
						GatewayApi: new(true),
					},
					ApplicationLoadBalancer: &ske.ApplicationLoadBalancer{
						Enabled: true,
					},
				},
				Name: new("name"),
				Access: &ske.Access{
					Idp: &ske.IDP{
						Enabled: false,
						Type:    "stackit",
					},
				},
			},
			region: testRegion,
			expected: Model{
				Id:                   types.StringValue("pid,region,name"),
				ProjectId:            types.StringValue("pid"),
				Name:                 types.StringValue("name"),
				NodePools:            types.ListNull(types.ObjectType{AttrTypes: nodePoolTypes}),
				Maintenance:          types.ObjectNull(maintenanceTypes),
				Hibernations:         types.ListNull(types.ObjectType{AttrTypes: hibernationTypes}),
				EgressAddressRanges:  types.ListNull(types.StringType),
				PodAddressRanges:     types.ListNull(types.StringType),
				ServiceAccountIssuer: types.StringNull(),
				Extensions: types.ObjectValueMust(extensionsTypes, map[string]attr.Value{
					"acl": types.ObjectValueMust(aclTypes, map[string]attr.Value{
						"enabled": types.BoolValue(true),
						"allowed_cidrs": types.ListValueMust(types.StringType, []attr.Value{
							types.StringValue("cidr1"),
						}),
					}),
					"argus": types.ObjectNull(argusTypes),
					"observability": types.ObjectValueMust(observabilityTypes, map[string]attr.Value{
						"enabled":     types.BoolValue(false),
						"instance_id": types.StringValue("id"),
					}),
					"dns": types.ObjectValueMust(dnsTypes, map[string]attr.Value{
						"enabled":     types.BoolValue(true),
						"zones":       types.ListNull(types.StringType),
						"gateway_api": types.BoolValue(true),
					}),
					"application_load_balancer": types.ObjectValueMust(applicationLoadBalancerTypes, map[string]attr.Value{
						"enabled": types.BoolValue(true),
					}),
				}),
				KubernetesVersionUsed: types.StringValue(""),
				Region:                types.StringValue(testRegion),
				Access:                defaultAccess,
			},
			isValid: true,
		},
		{
			description:     "extensions_not_set",
			stateExtensions: types.ObjectNull(extensionsTypes),
			stateNodePools:  types.ListNull(types.ObjectType{AttrTypes: nodePoolTypes}),
			input: &ske.Cluster{
				Extensions: &ske.Extension{},
				Name:       new("name"),
				Access: &ske.Access{
					Idp: &ske.IDP{
						Enabled: false,
						Type:    "stackit",
					},
				},
			},
			region: testRegion,
			expected: Model{
				Id:           types.StringValue("pid,region,name"),
				ProjectId:    types.StringValue("pid"),
				Name:         types.StringValue("name"),
				NodePools:    types.ListNull(types.ObjectType{AttrTypes: nodePoolTypes}),
				Maintenance:  types.ObjectNull(maintenanceTypes),
				Hibernations: types.ListNull(types.ObjectType{AttrTypes: hibernationTypes}),
				Extensions: types.ObjectValueMust(extensionsTypes, map[string]attr.Value{
					"argus":                     types.ObjectNull(argusTypes),
					"observability":             types.ObjectNull(observabilityTypes),
					"application_load_balancer": types.ObjectNull(applicationLoadBalancerTypes),
					"acl":                       types.ObjectNull(aclTypes),
					"dns":                       types.ObjectNull(dnsTypes),
				}),
				EgressAddressRanges:   types.ListNull(types.StringType),
				PodAddressRanges:      types.ListNull(types.StringType),
				ServiceAccountIssuer:  types.StringNull(),
				KubernetesVersionUsed: types.StringValue(""),
				Region:                types.StringValue(testRegion),
				Access:                defaultAccess,
			},
			isValid: true,
		},
		{
			description:     "nil_taints_when_empty_list_on_state",
			stateExtensions: types.ObjectNull(extensionsTypes),
			stateNodePools: types.ListValueMust(
				types.ObjectType{AttrTypes: nodePoolTypes},
				[]attr.Value{
					types.ObjectValueMust(
						nodePoolTypes,
						map[string]attr.Value{
							"name":            types.StringValue("node"),
							"machine_type":    types.StringValue("B"),
							"os_name":         types.StringValue("os"),
							"os_version":      types.StringNull(),
							"os_version_min":  types.StringNull(),
							"os_version_used": types.StringValue("os-ver"),
							"minimum":         types.Int32Value(1),
							"maximum":         types.Int32Value(5),
							"max_surge":       types.Int32Value(3),
							"max_unavailable": types.Int32Null(),
							"volume_type":     types.StringValue("type"),
							"volume_size":     types.Int32Value(3),
							"labels": types.MapValueMust(
								types.StringType,
								map[string]attr.Value{
									"k": types.StringValue("v"),
								},
							),
							"taints": types.ListValueMust(types.ObjectType{AttrTypes: taintTypes}, []attr.Value{}),
							"cri":    types.StringValue("containerd"),
							"kata":   types.BoolValue(true),
							"availability_zones": types.ListValueMust(
								types.StringType,
								[]attr.Value{
									types.StringValue("z1"),
									types.StringValue("z2"),
								},
							),
							"allow_system_components": types.BoolValue(true),
						},
					),
				},
			),
			input: &ske.Cluster{
				Extensions: &ske.Extension{
					Acl: &ske.ACL{
						AllowedCidrs: []string{"cidr1"},
						Enabled:      true,
					},
					Observability: &ske.Observability{
						InstanceId: "aid",
						Enabled:    true,
					},
					Dns: &ske.DNS{
						Zones:      []string{"zone1"},
						Enabled:    true,
						GatewayApi: new(true),
					},
					ApplicationLoadBalancer: &ske.ApplicationLoadBalancer{
						Enabled: true,
					},
				},
				Hibernation: &ske.Hibernation{
					Schedules: []ske.HibernationSchedule{
						{
							End:      "2",
							Start:    "1",
							Timezone: new("CET"),
						},
					},
				},
				Kubernetes: ske.Kubernetes{
					Version: "1.2.3",
				},
				Maintenance: &ske.Maintenance{
					AutoUpdate: &ske.MaintenanceAutoUpdate{
						KubernetesVersion:   new(true),
						MachineImageVersion: new(true),
					},
					TimeWindow: &ske.TimeWindow{
						Start: time.Date(0, 1, 2, 3, 4, 5, 6, time.FixedZone("UTC+6:00", 6*60*60)),
						End:   time.Date(10, 11, 12, 13, 14, 15, 0, time.UTC),
					},
				},
				Network: &ske.Network{
					Id: new("nid"),
					ControlPlane: &ske.V2ControlPlaneNetwork{
						AccessScope: ske.ACCESSSCOPE_SNA.Ptr(),
					},
				},
				Name: new("name"),
				Nodepools: []ske.Nodepool{
					{
						AvailabilityZones: []string{"z1", "z2"},
						Cri: &ske.CRI{
							Name: new(ske.NAMEOFTHECRILIBRARY_CONTAINERD),
							Kata: &ske.Kata{
								Enabled: true,
							},
						},
						Labels: &map[string]string{"k": "v"},
						Machine: ske.Machine{
							Image: ske.Image{
								Name:    "os",
								Version: "os-ver",
							},
							Type: "B",
						},
						MaxSurge:       new(int32(3)),
						MaxUnavailable: nil,
						Maximum:        5,
						Minimum:        1,
						Name:           "node",
						Taints:         nil,
						Volume: ske.Volume{
							Size: 3,
							Type: new("type"),
						},
					},
				},
				Status: &ske.ClusterStatus{
					Aggregated: &cs,
					Error:      nil,
					Hibernated: nil,
				},
				Access: &ske.Access{
					Idp: &ske.IDP{
						Enabled: false,
						Type:    "stackit",
					},
				},
			},
			region: testRegion,
			expected: Model{
				Id:                    types.StringValue("pid,region,name"),
				ProjectId:             types.StringValue("pid"),
				Name:                  types.StringValue("name"),
				KubernetesVersionUsed: types.StringValue("1.2.3"),
				EgressAddressRanges:   types.ListNull(types.StringType),
				PodAddressRanges:      types.ListNull(types.StringType),
				ServiceAccountIssuer:  types.StringNull(),
				NodePools: types.ListValueMust(
					types.ObjectType{AttrTypes: nodePoolTypes},
					[]attr.Value{
						types.ObjectValueMust(
							nodePoolTypes,
							map[string]attr.Value{
								"name":            types.StringValue("node"),
								"machine_type":    types.StringValue("B"),
								"os_name":         types.StringValue("os"),
								"os_version":      types.StringNull(),
								"os_version_min":  types.StringNull(),
								"os_version_used": types.StringValue("os-ver"),
								"minimum":         types.Int32Value(1),
								"maximum":         types.Int32Value(5),
								"max_surge":       types.Int32Value(3),
								"max_unavailable": types.Int32Null(),
								"volume_type":     types.StringValue("type"),
								"volume_size":     types.Int32Value(3),
								"labels": types.MapValueMust(
									types.StringType,
									map[string]attr.Value{
										"k": types.StringValue("v"),
									},
								),
								"taints": types.ListValueMust(types.ObjectType{AttrTypes: taintTypes}, []attr.Value{}),
								"cri":    types.StringValue("containerd"),
								"kata":   types.BoolValue(true),
								"availability_zones": types.ListValueMust(
									types.StringType,
									[]attr.Value{
										types.StringValue("z1"),
										types.StringValue("z2"),
									},
								),
								"allow_system_components": types.BoolNull(),
							},
						),
					},
				),
				Maintenance: types.ObjectValueMust(maintenanceTypes, map[string]attr.Value{
					"enable_kubernetes_version_updates":    types.BoolValue(true),
					"enable_machine_image_version_updates": types.BoolValue(true),
					"start":                                types.StringValue("03:04:05+06:00"),
					"end":                                  types.StringValue("13:14:15Z"),
				}),
				Network: types.ObjectValueMust(networkTypes, map[string]attr.Value{
					"id": types.StringValue("nid"),
					"control_plane": types.ObjectValueMust(controlPlaneTypes, map[string]attr.Value{
						"access_scope": types.StringValue("SNA"),
					}),
				}),
				Hibernations: types.ListValueMust(
					types.ObjectType{AttrTypes: hibernationTypes},
					[]attr.Value{
						types.ObjectValueMust(
							hibernationTypes,
							map[string]attr.Value{
								"start":    types.StringValue("1"),
								"end":      types.StringValue("2"),
								"timezone": types.StringValue("CET"),
							},
						),
					},
				),
				Extensions: types.ObjectValueMust(extensionsTypes, map[string]attr.Value{
					"acl": types.ObjectValueMust(aclTypes, map[string]attr.Value{
						"enabled": types.BoolValue(true),
						"allowed_cidrs": types.ListValueMust(types.StringType, []attr.Value{
							types.StringValue("cidr1"),
						}),
					}),
					"argus": types.ObjectNull(argusTypes),
					"observability": types.ObjectValueMust(observabilityTypes, map[string]attr.Value{
						"enabled":     types.BoolValue(true),
						"instance_id": types.StringValue("aid"),
					}),
					"dns": types.ObjectValueMust(dnsTypes, map[string]attr.Value{
						"enabled": types.BoolValue(true),
						"zones": types.ListValueMust(types.StringType, []attr.Value{
							types.StringValue("zone1"),
						}),
						"gateway_api": types.BoolValue(true),
					}),
					"application_load_balancer": types.ObjectValueMust(applicationLoadBalancerTypes, map[string]attr.Value{
						"enabled": types.BoolValue(true),
					}),
				}),
				Region: types.StringValue(testRegion),
				Access: defaultAccess,
			},
			isValid: true,
		},
		{
			description:     "nil_response",
			stateExtensions: types.ObjectNull(extensionsTypes),
			stateNodePools:  types.ListNull(types.ObjectType{AttrTypes: nodePoolTypes}),
			input:           nil,
			region:          testRegion,
			expected:        Model{},
			isValid:         false,
		},
		{
			description:     "no_resource_id",
			stateExtensions: types.ObjectNull(extensionsTypes),
			stateNodePools:  types.ListNull(types.ObjectType{AttrTypes: nodePoolTypes}),
			input:           &ske.Cluster{},
			region:          testRegion,
			expected:        Model{},
			isValid:         false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			state := &Model{
				ProjectId:  tt.expected.ProjectId,
				Extensions: tt.stateExtensions,
				NodePools:  tt.stateNodePools,
			}

			err := mapFields(context.Background(), tt.input, state, tt.region)
			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}

			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}

			if tt.isValid {
				if tt.expected.Audit.Attributes() == nil {
					tt.expected.Audit = types.ObjectNull(auditTypes)
				}

				diff := cmp.Diff(state, &tt.expected)
				if diff != "" {
					t.Fatalf("Data does not match: %s", diff)
				}
			}
		})
	}
}

func TestLatestMatchingKubernetesVersion(t *testing.T) {
	tests := []struct {
		description                  string
		availableVersions            []ske.KubernetesVersion
		kubernetesVersionMin         *string
		currentKubernetesVersion     *string
		expectedVersionUsed          *string
		expectedHasDeprecatedVersion bool
		expectedWarning              bool
		isValid                      bool
	}{
		{
			description: "ignore malformed versions when selecting latest supported version",
			availableVersions: []ske.KubernetesVersion{
				{Version: new("invalid"), State: new(VersionStateSupported)},
				{Version: new("1.20.1"), State: new(VersionStateSupported)},
				{Version: new("1.20.2"), State: new(VersionStateSupported)},
				{Version: new("also-invalid"), State: new(VersionStateSupported)},
			},
			expectedVersionUsed: new("1.20.2"),
			isValid:             true,
		},
		{
			description: "ignore malformed versions when selecting matching version",
			availableVersions: []ske.KubernetesVersion{
				{Version: new("1.20.1"), State: new(VersionStateSupported)},
				{Version: new("invalid"), State: new(VersionStateSupported)},
				{Version: new("1.20.2"), State: new(VersionStateSupported)},
			},
			kubernetesVersionMin: new("1.20"),
			expectedVersionUsed:  new("1.20.2"),
			isValid:              true,
		},
		{
			description: "available_version",
			availableVersions: []ske.KubernetesVersion{
				{
					Version: new("1.20.0"),
					State:   new(VersionStateSupported),
				},
				{
					Version: new("1.20.1"),
					State:   new(VersionStateSupported),
				},
				{
					Version: new("1.20.2"),
					State:   new(VersionStateSupported),
				},
				{
					Version: new("1.19.0"),
					State:   new(VersionStateSupported),
				},
			},
			kubernetesVersionMin:         new("1.20.1"),
			currentKubernetesVersion:     nil,
			expectedVersionUsed:          new("1.20.1"),
			expectedHasDeprecatedVersion: false,
			expectedWarning:              false,
			isValid:                      true,
		},
		{
			description: "available_version_zero_patch",
			availableVersions: []ske.KubernetesVersion{
				{
					Version: new("1.20.0"),
					State:   new(VersionStateSupported),
				},
				{
					Version: new("1.20.1"),
					State:   new(VersionStateSupported),
				},
				{
					Version: new("1.20.2"),
					State:   new(VersionStateSupported),
				},
				{
					Version: new("1.19.0"),
					State:   new(VersionStateSupported),
				},
			},
			kubernetesVersionMin:         new("1.20.0"),
			currentKubernetesVersion:     nil,
			expectedVersionUsed:          new("1.20.0"),
			expectedHasDeprecatedVersion: false,
			expectedWarning:              false,
			isValid:                      true,
		},
		{
			description: "available_version_with_no_provided_patch",
			availableVersions: []ske.KubernetesVersion{
				{
					Version: new("1.20.0"),
					State:   new(VersionStateSupported),
				},
				{
					Version: new("1.20.1"),
					State:   new(VersionStateSupported),
				},
				{
					Version: new("1.20.2"),
					State:   new(VersionStateSupported),
				},
				{
					Version: new("1.19.0"),
					State:   new(VersionStateSupported),
				},
			},
			kubernetesVersionMin:         new("1.20"),
			currentKubernetesVersion:     nil,
			expectedVersionUsed:          new("1.20.2"),
			expectedHasDeprecatedVersion: false,
			expectedWarning:              false,
			isValid:                      true,
		},
		{
			description: "available_version_with_higher_preview_patch_not_selected",
			availableVersions: []ske.KubernetesVersion{
				{
					Version: new("1.20.0"),
					State:   new(VersionStateSupported),
				},
				{
					Version: new("1.20.1"),
					State:   new(VersionStateSupported),
				},
				{
					Version: new("1.20.2"),
					State:   new(VersionStatePreview),
				},
				{
					Version: new("1.19.0"),
					State:   new(VersionStateSupported),
				},
			},
			kubernetesVersionMin:         new("1.20"),
			currentKubernetesVersion:     nil,
			expectedVersionUsed:          new("1.20.1"),
			expectedHasDeprecatedVersion: false,
			expectedWarning:              false,
			isValid:                      true,
		},
		{
			description: "available_version_no_provided_patch_2",
			availableVersions: []ske.KubernetesVersion{
				{
					Version: new("1.20.0"),
					State:   new(VersionStateSupported),
				},
				{
					Version: new("1.19.0"),
					State:   new(VersionStateSupported),
				},
			},
			kubernetesVersionMin:         new("1.20"),
			currentKubernetesVersion:     nil,
			expectedVersionUsed:          new("1.20.0"),
			expectedHasDeprecatedVersion: false,
			expectedWarning:              false,
			isValid:                      true,
		},
		{
			description: "deprecated_version",
			availableVersions: []ske.KubernetesVersion{
				{
					Version: new("1.20.0"),
					State:   new(VersionStateSupported),
				},
				{
					Version: new("1.19.0"),
					State:   new(VersionStateDeprecated),
				},
			},
			kubernetesVersionMin:         new("1.19"),
			currentKubernetesVersion:     nil,
			expectedVersionUsed:          new("1.19.0"),
			expectedHasDeprecatedVersion: true,
			expectedWarning:              false,
			isValid:                      true,
		},
		{
			description: "preview_version",
			availableVersions: []ske.KubernetesVersion{
				{
					Version: new("1.20.0"),
					State:   new(VersionStatePreview),
				},
				{
					Version: new("1.19.0"),
					State:   new(VersionStateSupported),
				},
			},
			kubernetesVersionMin:         new("1.20.0"),
			currentKubernetesVersion:     nil,
			expectedVersionUsed:          new("1.20.0"),
			expectedHasDeprecatedVersion: false,
			expectedWarning:              true,
			isValid:                      true,
		},
		{
			description: "nil_provided_version_get_latest",
			availableVersions: []ske.KubernetesVersion{
				{
					Version: new("1.20.0"),
					State:   new(VersionStateSupported),
				},
				{
					Version: new("1.19.0"),
					State:   new(VersionStateSupported),
				},
			},
			kubernetesVersionMin:         nil,
			currentKubernetesVersion:     nil,
			expectedVersionUsed:          new("1.20.0"),
			expectedHasDeprecatedVersion: false,
			expectedWarning:              false,
			isValid:                      true,
		},
		{
			description: "nil_provided_version_use_current",
			availableVersions: []ske.KubernetesVersion{
				{
					Version: new("1.20.0"),
					State:   new(VersionStateSupported),
				},
				{
					Version: new("1.19.0"),
					State:   new(VersionStateSupported),
				},
			},
			kubernetesVersionMin:         nil,
			currentKubernetesVersion:     new("1.19.0"),
			expectedVersionUsed:          new("1.19.0"),
			expectedHasDeprecatedVersion: false,
			expectedWarning:              false,
			isValid:                      true,
		},
		{
			description: "update_lower_min_provided",
			availableVersions: []ske.KubernetesVersion{
				{
					Version: new("1.20.0"),
					State:   new(VersionStateSupported),
				},
				{
					Version: new("1.19.0"),
					State:   new(VersionStateSupported),
				},
			},
			kubernetesVersionMin:         new("1.19"),
			currentKubernetesVersion:     new("1.20.0"),
			expectedVersionUsed:          new("1.20.0"),
			expectedHasDeprecatedVersion: false,
			expectedWarning:              false,
			isValid:                      true,
		},
		{
			description: "update_lower_min_provided_deprecated_version",
			availableVersions: []ske.KubernetesVersion{
				{
					Version: new("1.21.0"),
					State:   new(VersionStateSupported),
				},
				{
					Version: new("1.20.0"),
					State:   new(VersionStateDeprecated),
				},
				{
					Version: new("1.19.0"),
					State:   new(VersionStateDeprecated),
				},
			},
			kubernetesVersionMin:         new("1.19"),
			currentKubernetesVersion:     new("1.20.0"),
			expectedVersionUsed:          new("1.20.0"),
			expectedHasDeprecatedVersion: true,
			expectedWarning:              false,
			isValid:                      true,
		},
		{
			description: "update_matching_min_provided",
			availableVersions: []ske.KubernetesVersion{
				{
					Version: new("1.20.0"),
					State:   new(VersionStateSupported),
				},
				{
					Version: new("1.19.0"),
					State:   new(VersionStateSupported),
				},
			},
			kubernetesVersionMin:         new("1.20"),
			currentKubernetesVersion:     new("1.20.0"),
			expectedVersionUsed:          new("1.20.0"),
			expectedHasDeprecatedVersion: false,
			expectedWarning:              false,
			isValid:                      true,
		},
		{
			description: "update_higher_min_provided",
			availableVersions: []ske.KubernetesVersion{
				{
					Version: new("1.20.0"),
					State:   new(VersionStateSupported),
				},
				{
					Version: new("1.19.0"),
					State:   new(VersionStateSupported),
				},
			},
			kubernetesVersionMin:         new("1.20"),
			currentKubernetesVersion:     new("1.19.0"),
			expectedVersionUsed:          new("1.20.0"),
			expectedHasDeprecatedVersion: false,
			expectedWarning:              false,
			isValid:                      true,
		},
		{
			description: "no_matching_available_versions",
			availableVersions: []ske.KubernetesVersion{
				{
					Version: new("1.20.0"),
					State:   new(VersionStateSupported),
				},
				{
					Version: new("1.19.0"),
					State:   new(VersionStateSupported),
				},
			},
			kubernetesVersionMin:         new("1.21"),
			currentKubernetesVersion:     nil,
			expectedVersionUsed:          nil,
			expectedHasDeprecatedVersion: false,
			expectedWarning:              false,
			isValid:                      false,
		},
		{
			description: "no_matching_available_versions_patch",
			availableVersions: []ske.KubernetesVersion{
				{
					Version: new("1.21.0"),
					State:   new(VersionStateSupported),
				},
				{
					Version: new("1.20.0"),
					State:   new(VersionStateSupported),
				},
				{
					Version: new("1.19.0"),
					State:   new(VersionStateSupported),
				},
			},
			kubernetesVersionMin:         new("1.21.1"),
			currentKubernetesVersion:     nil,
			expectedVersionUsed:          nil,
			expectedHasDeprecatedVersion: false,
			expectedWarning:              false,
			isValid:                      false,
		},
		{
			description: "no_matching_available_versions_patch_2",
			availableVersions: []ske.KubernetesVersion{
				{
					Version: new("1.21.2"),
					State:   new(VersionStateSupported),
				},
				{
					Version: new("1.20.0"),
					State:   new(VersionStateSupported),
				},
				{
					Version: new("1.19.0"),
					State:   new(VersionStateSupported),
				},
			},
			kubernetesVersionMin:         new("1.21.1"),
			currentKubernetesVersion:     nil,
			expectedVersionUsed:          nil,
			expectedHasDeprecatedVersion: false,
			expectedWarning:              false,
			isValid:                      false,
		},
		{
			description: "no_matching_available_versions_patch_current",
			availableVersions: []ske.KubernetesVersion{
				{
					Version: new("1.21.0"),
					State:   new(VersionStateSupported),
				},
				{
					Version: new("1.20.0"),
					State:   new(VersionStateSupported),
				},
				{
					Version: new("1.19.0"),
					State:   new(VersionStateSupported),
				},
			},
			kubernetesVersionMin:         nil,
			currentKubernetesVersion:     new("1.21.1"),
			expectedVersionUsed:          nil,
			expectedHasDeprecatedVersion: false,
			expectedWarning:              false,
			isValid:                      false,
		},
		{
			description: "no_matching_available_versions_patch_2_current",
			availableVersions: []ske.KubernetesVersion{
				{
					Version: new("1.21.2"),
					State:   new(VersionStateSupported),
				},
				{
					Version: new("1.20.0"),
					State:   new(VersionStateSupported),
				},
				{
					Version: new("1.19.0"),
					State:   new(VersionStateSupported),
				},
			},
			kubernetesVersionMin:         nil,
			currentKubernetesVersion:     new("1.21.1"),
			expectedVersionUsed:          nil,
			expectedHasDeprecatedVersion: false,
			expectedWarning:              false,
			isValid:                      false,
		},
		{
			description:                  "no_available_version",
			availableVersions:            []ske.KubernetesVersion{},
			kubernetesVersionMin:         new("1.20"),
			currentKubernetesVersion:     nil,
			expectedVersionUsed:          nil,
			expectedHasDeprecatedVersion: false,
			expectedWarning:              false,
			isValid:                      false,
		},
		{
			description:                  "nil_available_version",
			availableVersions:            nil,
			kubernetesVersionMin:         new("1.20"),
			currentKubernetesVersion:     nil,
			expectedVersionUsed:          nil,
			expectedHasDeprecatedVersion: false,
			expectedWarning:              false,
			isValid:                      false,
		},
		{
			description: "empty_provided_version",
			availableVersions: []ske.KubernetesVersion{
				{
					Version: new("1.20.0"),
					State:   new(VersionStateSupported),
				},
				{
					Version: new("1.19.0"),
					State:   new(VersionStateSupported),
				},
			},
			kubernetesVersionMin:         new(""),
			currentKubernetesVersion:     nil,
			expectedVersionUsed:          nil,
			expectedHasDeprecatedVersion: false,
			expectedWarning:              false,
			isValid:                      false,
		},
		{
			description: "minimum_version_without_patch_version_results_in_latest_supported_version,even_if_preview_is_available",
			availableVersions: []ske.KubernetesVersion{
				{Version: new("1.20.0"), State: new(VersionStateSupported)},
				{Version: new("1.20.1"), State: new(VersionStateSupported)},
				{Version: new("1.20.2"), State: new(VersionStateSupported)},
				{Version: new("1.20.3"), State: new(VersionStateSupported)},
				{Version: new("1.20.4"), State: new(VersionStatePreview)},
			},
			kubernetesVersionMin:         new("1.20"),
			currentKubernetesVersion:     nil,
			expectedVersionUsed:          new("1.20.3"),
			expectedHasDeprecatedVersion: false,
			expectedWarning:              false,
			isValid:                      true,
		},
		{
			description: "use_preview_when_no_supported_release_is_available",
			availableVersions: []ske.KubernetesVersion{
				{Version: new("1.19.5"), State: new(VersionStateSupported)},
				{Version: new("1.19.6"), State: new(VersionStateSupported)},
				{Version: new("1.19.7"), State: new(VersionStateSupported)},
				{Version: new("1.20.0"), State: new(VersionStateDeprecated)},
				{Version: new("1.20.1"), State: new(VersionStatePreview)},
			},
			kubernetesVersionMin:         new("1.20"),
			currentKubernetesVersion:     nil,
			expectedVersionUsed:          new("1.20.1"),
			expectedHasDeprecatedVersion: false,
			expectedWarning:              true,
			isValid:                      true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			var diags diag.Diagnostics

			versionUsed, hasDeprecatedVersion, err := latestMatchingKubernetesVersion(tt.availableVersions, tt.kubernetesVersionMin, tt.currentKubernetesVersion, &diags)
			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}

			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}

			if tt.isValid {
				if *versionUsed != *tt.expectedVersionUsed {
					t.Fatalf("Used version does not match: expecting %s, got %s", *tt.expectedVersionUsed, *versionUsed)
				}

				if tt.expectedHasDeprecatedVersion != hasDeprecatedVersion {
					t.Fatalf("hasDeprecatedVersion flag is wrong: expecting %t, got %t", tt.expectedHasDeprecatedVersion, hasDeprecatedVersion)
				}
			}

			if hasWarnings := len(diags.Warnings()) > 0; tt.expectedWarning != hasWarnings {
				t.Fatalf("Emitted warnings do not match. Expected %t but got %t", tt.expectedWarning, hasWarnings)
			}
		})
	}
}

func TestLatestMatchingMachineVersion(t *testing.T) {
	tests := []struct {
		description                  string
		availableVersions            []ske.MachineImage
		machineVersionMin            *string
		machineName                  string
		currentMachineImage          *ske.Image
		expectedVersionUsed          *string
		expectedHasDeprecatedVersion bool
		isValid                      bool
	}{
		{
			description: "available_version",
			availableVersions: []ske.MachineImage{
				{
					Name: new("foo"),
					Versions: []ske.MachineImageVersion{
						{
							Version: new("1.20.0"),
							State:   new(VersionStateSupported),
						},
						{
							Version: new("1.20.1"),
							State:   new(VersionStateSupported),
						},
						{
							Version: new("1.20.2"),
							State:   new(VersionStateSupported),
						},
						{
							Version: new("1.19.0"),
							State:   new(VersionStateSupported),
						},
					},
				},
			},
			machineVersionMin:            new("1.20.1"),
			machineName:                  "foo",
			currentMachineImage:          nil,
			expectedVersionUsed:          new("1.20.1"),
			expectedHasDeprecatedVersion: false,
			isValid:                      true,
		},
		{
			description: "available_version_zero_patch",
			availableVersions: []ske.MachineImage{
				{
					Name: new("foo"),
					Versions: []ske.MachineImageVersion{
						{
							Version: new("1.20.0"),
							State:   new(VersionStateSupported),
						},
						{
							Version: new("1.20.1"),
							State:   new(VersionStateSupported),
						},
						{
							Version: new("1.20.2"),
							State:   new(VersionStateSupported),
						},
						{
							Version: new("1.19.0"),
							State:   new(VersionStateSupported),
						},
					},
				},
			},
			machineVersionMin:            new("1.20.0"),
			machineName:                  "foo",
			currentMachineImage:          nil,
			expectedVersionUsed:          new("1.20.0"),
			expectedHasDeprecatedVersion: false,
			isValid:                      true,
		},
		{
			description: "available_version_with_no_provided_patch",
			availableVersions: []ske.MachineImage{
				{
					Name: new("foo"),
					Versions: []ske.MachineImageVersion{
						{
							Version: new("1.20.0"),
							State:   new(VersionStateSupported),
						},
						{
							Version: new("1.20.1"),
							State:   new(VersionStateSupported),
						},
						{
							Version: new("1.20.2"),
							State:   new(VersionStateSupported),
						},
						{
							Version: new("1.19.0"),
							State:   new(VersionStateSupported),
						},
					},
				},
			},
			machineVersionMin:            new("1.20"),
			machineName:                  "foo",
			currentMachineImage:          nil,
			expectedVersionUsed:          new("1.20.2"),
			expectedHasDeprecatedVersion: false,
			isValid:                      true,
		},
		{
			description: "available_version_with_higher_preview_patch_not_selected",
			availableVersions: []ske.MachineImage{
				{
					Name: new("foo"),
					Versions: []ske.MachineImageVersion{
						{
							Version: new("1.20.0"),
							State:   new(VersionStateSupported),
						},
						{
							Version: new("1.20.1"),
							State:   new(VersionStateSupported),
						},
						{
							Version: new("1.20.2"),
							State:   new(VersionStatePreview),
						},
						{
							Version: new("1.19.0"),
							State:   new(VersionStateSupported),
						},
					},
				},
			},
			machineVersionMin:            new("1.20"),
			machineName:                  "foo",
			currentMachineImage:          nil,
			expectedVersionUsed:          new("1.20.1"),
			expectedHasDeprecatedVersion: false,
			isValid:                      true,
		},
		{
			description: "available_version_with_no_provided_patch_2",
			availableVersions: []ske.MachineImage{
				{
					Name: new("foo"),
					Versions: []ske.MachineImageVersion{
						{
							Version: new("1.20.0"),
							State:   new(VersionStateSupported),
						},
						{
							Version: new("1.19.0"),
							State:   new(VersionStateSupported),
						},
					},
				},
			},
			machineVersionMin:            new("1.20"),
			machineName:                  "foo",
			currentMachineImage:          nil,
			expectedVersionUsed:          new("1.20.0"),
			expectedHasDeprecatedVersion: false,
			isValid:                      true,
		},
		{
			description: "deprecated_version",
			availableVersions: []ske.MachineImage{
				{
					Name: new("foo"),
					Versions: []ske.MachineImageVersion{
						{
							Version: new("1.20.0"),
							State:   new(VersionStateSupported),
						},
						{
							Version: new("1.19.0"),
							State:   new(VersionStateDeprecated),
						},
					},
				},
			},
			machineVersionMin:            new("1.19"),
			machineName:                  "foo",
			currentMachineImage:          nil,
			expectedVersionUsed:          new("1.19.0"),
			expectedHasDeprecatedVersion: true,
			isValid:                      true,
		},
		{
			description: "preview_version_selected",
			availableVersions: []ske.MachineImage{
				{
					Name: new("foo"),
					Versions: []ske.MachineImageVersion{
						{
							Version: new("1.20.0"),
							State:   new(VersionStatePreview),
						},
						{
							Version: new("1.19.0"),
							State:   new(VersionStateDeprecated),
						},
					},
				},
			},
			machineVersionMin:            new("1.20.0"),
			machineName:                  "foo",
			currentMachineImage:          nil,
			expectedVersionUsed:          new("1.20.0"),
			expectedHasDeprecatedVersion: false,
			isValid:                      true,
		},
		{
			description: "nil_provided_version_get_latest",
			availableVersions: []ske.MachineImage{
				{
					Name: new("foo"),
					Versions: []ske.MachineImageVersion{
						{
							Version: new("1.20.0"),
							State:   new(VersionStateSupported),
						},
						{
							Version: new("1.19.0"),
							State:   new(VersionStateSupported),
						},
					},
				},
			},
			machineVersionMin:            nil,
			machineName:                  "foo",
			currentMachineImage:          nil,
			expectedVersionUsed:          new("1.20.0"),
			expectedHasDeprecatedVersion: false,
			isValid:                      true,
		},
		{
			description: "nil_provided_version_use_current",
			availableVersions: []ske.MachineImage{
				{
					Name: new("foo"),
					Versions: []ske.MachineImageVersion{
						{
							Version: new("1.20.0"),
							State:   new(VersionStateSupported),
						},
						{
							Version: new("1.19.0"),
							State:   new(VersionStateSupported),
						},
					},
				},
			},
			machineVersionMin: nil,
			machineName:       "foo",
			currentMachineImage: &ske.Image{
				Name:    "foo",
				Version: "1.19.0",
			},
			expectedVersionUsed:          new("1.19.0"),
			expectedHasDeprecatedVersion: false,
			isValid:                      true,
		},
		{
			description: "nil_provided_version_os_image_update_get_latest",
			availableVersions: []ske.MachineImage{
				{
					Name: new("foo"),
					Versions: []ske.MachineImageVersion{
						{
							Version: new("1.20.0"),
							State:   new(VersionStateSupported),
						},
						{
							Version: new("1.19.0"),
							State:   new(VersionStateSupported),
						},
					},
				},
			},
			machineVersionMin: nil,
			machineName:       "foo",
			currentMachineImage: &ske.Image{
				Name:    "bar",
				Version: "1.19.0",
			},
			expectedVersionUsed:          new("1.20.0"),
			expectedHasDeprecatedVersion: false,
			isValid:                      true,
		},
		{
			description: "update_lower_min_provided",
			availableVersions: []ske.MachineImage{
				{
					Name: new("foo"),
					Versions: []ske.MachineImageVersion{
						{
							Version: new("1.20.0"),
							State:   new(VersionStateSupported),
						},
						{
							Version: new("1.19.0"),
							State:   new(VersionStateSupported),
						},
					},
				},
			},
			machineVersionMin: new("1.19"),
			machineName:       "foo",
			currentMachineImage: &ske.Image{
				Name:    "foo",
				Version: "1.20.0",
			},
			expectedVersionUsed:          new("1.20.0"),
			expectedHasDeprecatedVersion: false,
			isValid:                      true,
		},
		{
			description: "update_lower_min_provided_deprecated_version",
			availableVersions: []ske.MachineImage{
				{
					Name: new("foo"),
					Versions: []ske.MachineImageVersion{
						{
							Version: new("1.21.0"),
							State:   new(VersionStateSupported),
						},
						{
							Version: new("1.20.0"),
							State:   new(VersionStateDeprecated),
						},
						{
							Version: new("1.19.0"),
							State:   new(VersionStateSupported),
						},
					},
				},
			},
			machineVersionMin: new("1.19"),
			machineName:       "foo",
			currentMachineImage: &ske.Image{
				Name:    "foo",
				Version: "1.20.0",
			},
			expectedVersionUsed:          new("1.20.0"),
			expectedHasDeprecatedVersion: true,
			isValid:                      true,
		},
		{
			description: "update_higher_min_provided",
			availableVersions: []ske.MachineImage{
				{
					Name: new("foo"),
					Versions: []ske.MachineImageVersion{
						{
							Version: new("1.20.0"),
							State:   new(VersionStateSupported),
						},
						{
							Version: new("1.19.0"),
							State:   new(VersionStateSupported),
						},
					},
				},
			},
			machineVersionMin: new("1.20"),
			machineName:       "foo",
			currentMachineImage: &ske.Image{
				Name:    "foo",
				Version: "1.19.0",
			},
			expectedVersionUsed:          new("1.20.0"),
			expectedHasDeprecatedVersion: false,
			isValid:                      true,
		},
		{
			description: "no_matching_available_versions",
			availableVersions: []ske.MachineImage{
				{
					Name: new("foo"),
					Versions: []ske.MachineImageVersion{
						{
							Version: new("1.20.0"),
							State:   new(VersionStateSupported),
						},
						{
							Version: new("1.19.0"),
							State:   new(VersionStateSupported),
						},
					},
				},
			},
			machineVersionMin:            new("1.21"),
			machineName:                  "foo",
			currentMachineImage:          nil,
			expectedVersionUsed:          nil,
			expectedHasDeprecatedVersion: false,
			isValid:                      false,
		},
		{
			description: "no_available_versions",
			availableVersions: []ske.MachineImage{
				{
					Name:     new("foo"),
					Versions: []ske.MachineImageVersion{},
				},
			},
			machineVersionMin:            new("1.20"),
			machineName:                  "foo",
			currentMachineImage:          nil,
			expectedVersionUsed:          nil,
			expectedHasDeprecatedVersion: false,
			isValid:                      false,
		},
		{
			description: "nil_available_versions",
			availableVersions: []ske.MachineImage{
				{
					Name:     new("foo"),
					Versions: nil,
				},
			},
			machineVersionMin:            new("1.20"),
			machineName:                  "foo",
			currentMachineImage:          nil,
			expectedVersionUsed:          nil,
			expectedHasDeprecatedVersion: false,
			isValid:                      false,
		},
		{
			description: "nil_name",
			availableVersions: []ske.MachineImage{
				{
					Name: nil,
					Versions: []ske.MachineImageVersion{
						{
							Version: new("1.20.0"),
							State:   new(VersionStateSupported),
						},
					},
				},
			},
			machineVersionMin:            new("1.20"),
			machineName:                  "foo",
			currentMachineImage:          nil,
			expectedVersionUsed:          nil,
			expectedHasDeprecatedVersion: false,
			isValid:                      false,
		},
		{
			description: "name_not_available",
			availableVersions: []ske.MachineImage{
				{
					Name: new("bar"),
					Versions: []ske.MachineImageVersion{
						{
							Version: new("1.20.0"),
							State:   new(VersionStateSupported),
						},
					},
				},
			},
			machineVersionMin:            new("1.20"),
			machineName:                  "foo",
			currentMachineImage:          nil,
			expectedVersionUsed:          nil,
			expectedHasDeprecatedVersion: false,
			isValid:                      false,
		},
		{
			description: "empty_provided_version",
			availableVersions: []ske.MachineImage{
				{
					Name: new("foo"),
					Versions: []ske.MachineImageVersion{
						{
							Version: new("1.20.0"),
							State:   new(VersionStateSupported),
						},
					},
				},
			},
			machineVersionMin:            new(""),
			machineName:                  "foo",
			currentMachineImage:          nil,
			expectedVersionUsed:          nil,
			expectedHasDeprecatedVersion: false,
			isValid:                      false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			versionUsed, hasDeprecatedVersion, err := latestMatchingMachineVersion(tt.availableVersions, tt.machineVersionMin, tt.machineName, tt.currentMachineImage)
			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}

			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}

			if tt.isValid {
				if *versionUsed != *tt.expectedVersionUsed {
					t.Fatalf("Used version does not match: expecting %s, got %s", *tt.expectedVersionUsed, *versionUsed)
				}

				if tt.expectedHasDeprecatedVersion != hasDeprecatedVersion {
					t.Fatalf("hasDeprecatedVersion flag is wrong: expecting %t, got %t", tt.expectedHasDeprecatedVersion, hasDeprecatedVersion)
				}
			}
		})
	}
}

func TestGetMaintenanceTimes(t *testing.T) {
	tests := []struct {
		description   string
		startAPI      time.Time
		startTF       *string
		endAPI        time.Time
		endTF         *string
		isValid       bool
		startExpected string
		endExpected   string
	}{
		{
			description:   "base",
			startAPI:      time.Date(1, 2, 3, 4, 5, 6, 7, time.FixedZone("UTC+7:08", 7*60*60+8*60)),
			endAPI:        time.Date(11, 12, 13, 14, 15, 16, 17, time.FixedZone("UTC+17:18", 17*60*60+18*60)),
			isValid:       true,
			startExpected: "04:05:06+07:08",
			endExpected:   "14:15:16+17:18",
		},
		{
			description:   "base_utc",
			startAPI:      time.Date(1, 2, 3, 4, 5, 6, 0, time.UTC),
			endAPI:        time.Date(11, 12, 13, 14, 15, 16, 0, time.UTC),
			isValid:       true,
			startExpected: "04:05:06Z",
			endExpected:   "14:15:16Z",
		},
		{
			description:   "tf_state_filled_in_1",
			startAPI:      time.Date(1, 2, 3, 4, 5, 6, 7, time.FixedZone("UTC+7:08", 7*60*60+8*60)),
			startTF:       new("04:05:06+07:08"),
			endAPI:        time.Date(11, 12, 13, 14, 15, 16, 17, time.FixedZone("UTC+17:18", 17*60*60+18*60)),
			endTF:         new("14:15:16+17:18"),
			isValid:       true,
			startExpected: "04:05:06+07:08",
			endExpected:   "14:15:16+17:18",
		},
		{
			description:   "tf_state_filled_in_2",
			startAPI:      time.Date(1, 2, 3, 4, 5, 6, 0, time.UTC),
			startTF:       new("04:05:06+00:00"),
			endAPI:        time.Date(11, 12, 13, 14, 15, 16, 0, time.UTC),
			endTF:         new("14:15:16+00:00"),
			isValid:       true,
			startExpected: "04:05:06+00:00",
			endExpected:   "14:15:16+00:00",
		},
		{
			description:   "tf_state_filled_in_3",
			startAPI:      time.Date(1, 2, 3, 4, 5, 6, 0, time.UTC),
			startTF:       new("04:05:06Z"),
			endAPI:        time.Date(11, 12, 13, 14, 15, 16, 0, time.UTC),
			endTF:         new("14:15:16Z"),
			isValid:       true,
			startExpected: "04:05:06Z",
			endExpected:   "14:15:16Z",
		},
		{
			description:   "api_takes_precedence_if_different_1",
			startAPI:      time.Date(1, 2, 3, 4, 5, 6, 7, time.FixedZone("UTC+7:08", 7*60*60+8*60)),
			startTF:       new("00:00:00+07:08"),
			endAPI:        time.Date(11, 12, 13, 14, 15, 16, 17, time.FixedZone("UTC+17:18", 17*60*60+18*60)),
			endTF:         new("14:15:16+17:18"),
			isValid:       true,
			startExpected: "04:05:06+07:08",
			endExpected:   "14:15:16+17:18",
		},
		{
			description:   "api_takes_precedence_if_different_2",
			startAPI:      time.Date(1, 2, 3, 4, 5, 6, 7, time.FixedZone("UTC+7:08", 7*60*60+8*60)),
			startTF:       new("04:05:06+07:08"),
			endAPI:        time.Date(11, 12, 13, 14, 15, 16, 17, time.FixedZone("UTC+17:18", 17*60*60+18*60)),
			endTF:         new("00:00:00+17:18"),
			isValid:       true,
			startExpected: "04:05:06+07:08",
			endExpected:   "14:15:16+17:18",
		},
		{
			description:   "api_takes_precedence_if_different_3",
			startAPI:      time.Date(1, 2, 3, 4, 5, 6, 7, time.FixedZone("UTC+7:08", 7*60*60+8*60)),
			startTF:       new("04:05:06Z"),
			endAPI:        time.Date(11, 12, 13, 14, 15, 16, 17, time.FixedZone("UTC+17:18", 17*60*60+18*60)),
			endTF:         new("14:15:16+17:18"),
			isValid:       true,
			startExpected: "04:05:06+07:08",
			endExpected:   "14:15:16+17:18",
		},
		{
			description:   "api_takes_precedence_if_different_3",
			startAPI:      time.Date(1, 2, 3, 4, 5, 6, 7, time.FixedZone("UTC+7:08", 7*60*60+8*60)),
			startTF:       new("04:05:06+07:08"),
			endAPI:        time.Date(11, 12, 13, 14, 15, 16, 17, time.FixedZone("UTC+17:18", 17*60*60+18*60)),
			endTF:         new("14:15:16Z"),
			isValid:       true,
			startExpected: "04:05:06+07:08",
			endExpected:   "14:15:16+17:18",
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			apiResponse := &ske.Cluster{
				Maintenance: &ske.Maintenance{
					TimeWindow: &ske.TimeWindow{
						Start: tt.startAPI,
						End:   tt.endAPI,
					},
				},
			}

			maintenanceValues := map[string]attr.Value{
				"enable_kubernetes_version_updates":    types.BoolNull(),
				"enable_machine_image_version_updates": types.BoolNull(),
				"start":                                types.StringPointerValue(tt.startTF),
				"end":                                  types.StringPointerValue(tt.endTF),
			}

			maintenanceObject, diags := types.ObjectValue(maintenanceTypes, maintenanceValues)
			if diags.HasError() {
				t.Fatalf("failed to create flavor: %v", core.DiagsToError(diags))
			}

			tfState := &Model{
				Maintenance: maintenanceObject,
			}

			start, end, err := getMaintenanceTimes(context.Background(), apiResponse, tfState)
			if err != nil {
				if tt.isValid {
					t.Errorf("getMaintenanceTimes failed on valid input: %v", err)
				}
				return
			}

			if !tt.isValid {
				t.Fatalf("getMaintenanceTimes didn't fail on invalid input")
			}

			if tt.startExpected != start {
				t.Errorf("expected start '%s', got '%s'", tt.startExpected, start)
			}

			if tt.endExpected != end {
				t.Errorf("expected end '%s', got '%s'", tt.endExpected, end)
			}
		})
	}
}

func TestGetCurrentVersion(t *testing.T) {
	tests := []struct {
		description               string
		mockedResp                *ske.Cluster
		expectedKubernetesVersion *string
		expectedMachineImages     map[string]*ske.Image
		getClusterFails           bool
	}{
		{
			description: "ok",
			mockedResp: &ske.Cluster{
				Kubernetes: ske.Kubernetes{
					Version: "v1.0.0",
				},
				Nodepools: []ske.Nodepool{
					{
						Name: "foo",
						Machine: ske.Machine{
							Image: ske.Image{
								Name:    "foo",
								Version: "v1.0.0",
							},
						},
					},
					{
						Name: "bar",
						Machine: ske.Machine{
							Image: ske.Image{
								Name:    "bar",
								Version: "v2.0.0",
							},
						},
					},
				},
			},
			expectedKubernetesVersion: new("v1.0.0"),
			expectedMachineImages: map[string]*ske.Image{
				"foo": {
					Name:    "foo",
					Version: "v1.0.0",
				},
				"bar": {
					Name:    "bar",
					Version: "v2.0.0",
				},
			},
			getClusterFails: false,
		},
		{
			description:               "get fails",
			mockedResp:                nil,
			expectedKubernetesVersion: nil,
			expectedMachineImages:     nil,
			getClusterFails:           true,
		},
		{
			description: "kubernetes empty",
			mockedResp: &ske.Cluster{
				Kubernetes: ske.Kubernetes{},
			},
			expectedKubernetesVersion: new(""),
			expectedMachineImages:     nil,
			getClusterFails:           false,
		},
		{
			description: "kubernetes version empty",
			mockedResp: &ske.Cluster{
				Kubernetes: ske.Kubernetes{
					Version: "",
				},
			},
			expectedKubernetesVersion: new(""),
			expectedMachineImages:     nil,
			getClusterFails:           false,
		},
		{
			description: "nil nodepools",
			mockedResp: &ske.Cluster{
				Kubernetes: ske.Kubernetes{
					Version: "v1.0.0",
				},
				Nodepools: nil,
			},
			expectedKubernetesVersion: new("v1.0.0"),
			expectedMachineImages:     nil,
			getClusterFails:           false,
		},
		{
			description: "empty nodepools machine",
			mockedResp: &ske.Cluster{
				Kubernetes: ske.Kubernetes{
					Version: "v1.0.0",
				},
				Nodepools: []ske.Nodepool{
					{
						Name:    "foo",
						Machine: ske.Machine{},
					},
				},
			},
			expectedKubernetesVersion: new("v1.0.0"),
			expectedMachineImages: map[string]*ske.Image{
				"foo": {
					Name: "",
				},
			},
			getClusterFails: false,
		},
		{
			description: "empty nodepools machine image",
			mockedResp: &ske.Cluster{
				Kubernetes: ske.Kubernetes{
					Version: "v1.0.0",
				},
				Nodepools: []ske.Nodepool{
					{
						Name: "foo",
						Machine: ske.Machine{
							Image: ske.Image{},
						},
					},
				},
			},
			expectedKubernetesVersion: new("v1.0.0"),
			expectedMachineImages: map[string]*ske.Image{
				"foo": {},
			},
			getClusterFails: false,
		},
		{
			description: "empty nodepools machine image name",
			mockedResp: &ske.Cluster{
				Kubernetes: ske.Kubernetes{
					Version: "v1.0.0",
				},
				Nodepools: []ske.Nodepool{
					{
						Name: "foo",
						Machine: ske.Machine{
							Image: ske.Image{
								Name: "",
							},
						},
					},
				},
			},
			expectedKubernetesVersion: new("v1.0.0"),
			expectedMachineImages: map[string]*ske.Image{
				"foo": {
					Name: "",
				},
			},
			getClusterFails: false,
		},
		{
			description: "nil nodepools machine image version",
			mockedResp: &ske.Cluster{
				Kubernetes: ske.Kubernetes{
					Version: "v1.0.0",
				},
				Nodepools: []ske.Nodepool{
					{
						Name: "foo",
						Machine: ske.Machine{
							Image: ske.Image{
								Name:    "foo",
								Version: "",
							},
						},
					},
				},
			},
			expectedKubernetesVersion: new("v1.0.0"),
			expectedMachineImages: map[string]*ske.Image{
				"foo": {
					Name:    "foo",
					Version: "",
				},
			},
			getClusterFails: false,
		},
		{
			description:               "nil response",
			mockedResp:                nil,
			expectedKubernetesVersion: nil,
			expectedMachineImages:     nil,
			getClusterFails:           false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			client := &ske.DefaultAPIServiceMock{
				GetClusterExecuteMock: new(func(_ ske.ApiGetClusterRequest) (*ske.Cluster, error) {
					if tt.getClusterFails {
						return nil, &oapierror.GenericOpenAPIError{
							StatusCode: http.StatusInternalServerError,
						}
					}

					return tt.mockedResp, nil
				}),
			}
			model := &Model{
				ProjectId: types.StringValue("pid"),
				Name:      types.StringValue("name"),
			}
			kubernetesVersion, machineImageVersions := getCurrentVersions(context.Background(), client, model)

			diff := cmp.Diff(kubernetesVersion, tt.expectedKubernetesVersion)
			if diff != "" {
				t.Errorf("Kubernetes version does not match: %s", diff)
			}

			diff = cmp.Diff(machineImageVersions, tt.expectedMachineImages)
			if diff != "" {
				t.Errorf("Machine images do not match: %s", diff)
			}
		})
	}
}

func TestGetLatestSupportedVersion(t *testing.T) {
	tests := []struct {
		description        string
		listMachineVersion []ske.MachineImageVersion
		isValid            bool
		expectedVersion    *string
	}{
		{
			description: "base",
			listMachineVersion: []ske.MachineImageVersion{
				{
					State:   new("supported"),
					Version: new("1.2.3"),
				},
				{
					State:   new("supported"),
					Version: new("3.2.1"),
				},
				{
					State:   new("not-supported"),
					Version: new("4.4.4"),
				},
			},
			isValid:         true,
			expectedVersion: new("3.2.1"),
		},
		{
			description: "ignore malformed supported versions",
			listMachineVersion: []ske.MachineImageVersion{
				{Version: new("invalid"), State: new(VersionStateSupported)},
				{Version: new("1.2.3"), State: new(VersionStateSupported)},
				{Version: new("3.2.1"), State: new(VersionStateSupported)},
				{Version: new("also-invalid"), State: new(VersionStateSupported)},
			},
			isValid:         true,
			expectedVersion: new("3.2.1"),
		},
		{
			description: "no valid supported versions",
			listMachineVersion: []ske.MachineImageVersion{
				{Version: new("invalid"), State: new(VersionStateSupported)},
				{Version: new(""), State: new(VersionStateSupported)},
				{State: new(VersionStateSupported)},
				{Version: new("3.2.1"), State: new(VersionStatePreview)},
			},
			isValid: false,
		},
		{
			description:        "no mchine versions 1",
			listMachineVersion: nil,
			isValid:            false,
		},
		{
			description:        "no machine versions 2",
			listMachineVersion: []ske.MachineImageVersion{},
			isValid:            false,
		},
		{
			description: "no supported machine versions",
			listMachineVersion: []ske.MachineImageVersion{
				{
					State:   new("not-supported"),
					Version: new("1.2.3"),
				},
			},
			isValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			versions := toVersionsWithState(tt.listMachineVersion, func(version *ske.MachineImageVersion) VersionWithState {
				return version
			})
			version, err := getLatestSupportedVersion(versions)

			if tt.isValid && err != nil {
				t.Errorf("failed on valid input")
			}

			if !tt.isValid && err == nil {
				t.Errorf("did not fail on invalid input")
			}

			if !tt.isValid {
				return
			}

			diff := cmp.Diff(version, tt.expectedVersion)
			if diff != "" {
				t.Fatalf("Output is not as expected: %s", diff)
			}
		})
	}
}

func TestToNetworkPayload(t *testing.T) {
	tests := []struct {
		description string
		model       *Model
		expected    *ske.Network
		isValid     bool
	}{
		{
			description: "base",
			model: &Model{
				ProjectId: types.StringValue("pid"),
				Name:      types.StringValue("name"),
				Network: types.ObjectValueMust(networkTypes, map[string]attr.Value{
					"id": types.StringValue("nid"),
					"control_plane": types.ObjectValueMust(controlPlaneTypes, map[string]attr.Value{
						"access_scope": types.StringValue("SNA"),
					}),
				}),
			},
			expected: &ske.Network{
				Id: new("nid"),
				ControlPlane: &ske.V2ControlPlaneNetwork{
					AccessScope: ske.ACCESSSCOPE_SNA.Ptr(),
				},
			},
			isValid: true,
		},
		{
			description: "no_id",
			model: &Model{
				ProjectId: types.StringValue("pid"),
				Name:      types.StringValue("name"),
				Network: types.ObjectValueMust(networkTypes, map[string]attr.Value{
					"id":            types.StringNull(),
					"control_plane": types.ObjectNull(controlPlaneTypes),
				}),
			},
			expected: &ske.Network{},
			isValid:  true,
		},
		{
			description: "no_control_plane",
			model: &Model{
				ProjectId: types.StringValue("pid"),
				Name:      types.StringValue("name"),
				Network: types.ObjectValueMust(networkTypes, map[string]attr.Value{
					"id":            types.StringValue("nid"),
					"control_plane": types.ObjectNull(controlPlaneTypes),
				}),
			},
			expected: &ske.Network{
				Id:           new("nid"),
				ControlPlane: nil,
			},
			isValid: true,
		},
		{
			description: "no_network",
			model: &Model{
				ProjectId: types.StringValue("pid"),
				Name:      types.StringValue("name"),
				Network:   types.ObjectNull(networkTypes),
			},
			expected: nil,
			isValid:  true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			payload, err := toNetworkPayload(context.Background(), tt.model)
			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}

			if tt.isValid {
				diff := cmp.Diff(payload, tt.expected)
				if diff != "" {
					t.Fatalf("Data does not match: %s", diff)
				}
			}
		})
	}
}

func TestToAuditPayload(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input types.Object
		want  *ske.Audit
	}{
		{
			name:  "null audit",
			input: types.ObjectNull(auditTypes),
			want:  nil,
		},
		{
			name:  "unknown audit",
			input: types.ObjectUnknown(auditTypes),
			want:  nil,
		},
		{
			name: "audit enabled",
			input: types.ObjectValueMust(auditTypes, map[string]attr.Value{
				"enabled": types.BoolValue(true),
			}),
			want: &ske.Audit{
				Enabled: true,
			},
		},
		{
			name: "audit disabled",
			input: types.ObjectValueMust(auditTypes, map[string]attr.Value{
				"enabled": types.BoolValue(false),
			}),
			want: &ske.Audit{
				Enabled: false,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			m := &Model{
				Audit: tt.input,
			}

			got, err := toAuditPayload(t.Context(), m)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestVerifySystemComponentNodepools(t *testing.T) {
	tests := []struct {
		description string
		nodePools   []ske.Nodepool
		isValid     bool
	}{
		{
			description: "all pools allow system components",
			nodePools: []ske.Nodepool{
				{
					AllowSystemComponents: conversion.BoolValueToPointer(basetypes.NewBoolValue(true)),
				},
				{
					AllowSystemComponents: conversion.BoolValueToPointer(basetypes.NewBoolValue(true)),
				},
			},
			isValid: true,
		},
		{
			description: "one pool allows system components",
			nodePools: []ske.Nodepool{
				{
					AllowSystemComponents: conversion.BoolValueToPointer(basetypes.NewBoolValue(true)),
				},
				{
					AllowSystemComponents: conversion.BoolValueToPointer(basetypes.NewBoolValue(false)),
				},
			},
			isValid: true,
		},
		{
			description: "no pool allows system components",
			nodePools: []ske.Nodepool{
				{
					AllowSystemComponents: conversion.BoolValueToPointer(basetypes.NewBoolValue(false)),
				},
				{
					AllowSystemComponents: conversion.BoolValueToPointer(basetypes.NewBoolValue(false)),
				},
			},
			isValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := verifySystemComponentsInNodePools(tt.nodePools)
			if (err == nil) != tt.isValid {
				t.Errorf("expected validity to be %v, but got error: %v", tt.isValid, err)
			}
		})
	}
}

func TestMaintenanceWindow(t *testing.T) {
	tc := []struct {
		start     string
		end       string
		wantStart string
		wantEnd   string
	}{
		{start: "01:00:00Z", end: "02:00:00Z", wantStart: "01:00:00", wantEnd: "02:00:00"},
		{start: "01:00:00+00:00", end: "02:00:00+00:00", wantStart: "01:00:00", wantEnd: "02:00:00"},
		{start: "01:00:00+05:00", end: "02:00:00+05:00", wantStart: "01:00:00", wantEnd: "02:00:00"},
		{start: "01:00:00-05:00", end: "02:00:00-05:00", wantStart: "01:00:00", wantEnd: "02:00:00"},
	}
	for _, tt := range tc {
		t.Run(fmt.Sprintf("from %s to %s", tt.start, tt.end), func(t *testing.T) {
			attributeTypes := map[string]attr.Type{
				"start":                                types.StringType,
				"end":                                  types.StringType,
				"enable_kubernetes_version_updates":    types.BoolType,
				"enable_machine_image_version_updates": types.BoolType,
			}

			attributeValues := map[string]attr.Value{
				"start":                                basetypes.NewStringValue(tt.start),
				"end":                                  basetypes.NewStringValue(tt.end),
				"enable_kubernetes_version_updates":    basetypes.NewBoolValue(false),
				"enable_machine_image_version_updates": basetypes.NewBoolValue(false),
			}

			val, diags := basetypes.NewObjectValue(attributeTypes, attributeValues)
			if diags.HasError() {
				t.Fatalf("cannot create object value: %v", diags)
			}

			model := Model{
				Maintenance: val,
			}

			maintenance, err := toMaintenancePayload(context.Background(), &model)
			if err != nil {
				t.Fatalf("cannot create payload: %v", err)
			}

			startLocation := maintenance.TimeWindow.Start.Location()
			endLocation := maintenance.TimeWindow.End.Location()

			wantStart, err := time.ParseInLocation(time.TimeOnly, tt.wantStart, startLocation)
			if err != nil {
				t.Fatalf("cannot parse start date %q: %v", tt.wantStart, err)
			}

			wantEnd, err := time.ParseInLocation(time.TimeOnly, tt.wantEnd, endLocation)
			if err != nil {
				t.Fatalf("cannot parse end date %q: %v", tt.wantEnd, err)
			}

			if expected, actual := wantStart.In(startLocation), maintenance.TimeWindow.Start; expected != actual {
				t.Errorf("invalid start date. expected %s but got %s", expected, actual)
			}

			if expected, actual := wantEnd.In(endLocation), (maintenance.TimeWindow.End); expected != actual {
				t.Errorf("invalid End date. expected %s but got %s", expected, actual)
			}
		})
	}
}

func TestSortK8sVersion(t *testing.T) {
	testcases := []struct {
		description string
		versions    []ske.KubernetesVersion
		wantSorted  []ske.KubernetesVersion
	}{
		{
			description: "slice with well formed elements",
			versions: []ske.KubernetesVersion{
				{Version: new("v1.2.3")},
				{Version: new("v1.1.10")},
				{Version: new("v1.2.1")},
				{Version: new("v1.2.0")},
				{Version: new("v1.1")},
				{Version: new("v1.2.2")},
			},
			wantSorted: []ske.KubernetesVersion{
				{Version: new("v1.2.3")},
				{Version: new("v1.2.2")},
				{Version: new("v1.2.1")},
				{Version: new("v1.2.0")},
				{Version: new("v1.1.10")},
				{Version: new("v1.1")},
			},
		},
		{
			description: "slice with undefined elements",
			versions: []ske.KubernetesVersion{
				{Version: new("v1.2.3")},
				{Version: new("v1.1.10")},
				{},
				{Version: new("v1.2.0")},
				{Version: new("v1.1")},
				{Version: new("v1.2.2")},
			},
			wantSorted: []ske.KubernetesVersion{
				{Version: new("v1.2.3")},
				{Version: new("v1.2.2")},
				{Version: new("v1.2.0")},
				{Version: new("v1.1.10")},
				{Version: new("v1.1")},
				{Version: nil},
			},
		},
		{
			description: "malformed versions sort after valid versions",
			versions: []ske.KubernetesVersion{
				{Version: new("invalid")},
				{Version: new("1.20.0")},
				{Version: new("invalid")},
				{Version: new("1.20.2")},
				{Version: new("1.20.1")},
			},
			wantSorted: []ske.KubernetesVersion{
				{Version: new("1.20.2")},
				{Version: new("1.20.1")},
				{Version: new("1.20.0")},
				{Version: new("invalid")},
				{Version: new("invalid")},
			},
		},
		{
			description: "slice without prefix and minor version change",
			versions: []ske.KubernetesVersion{
				{Version: new("1.20.0")},
				{Version: new("1.19.0")},
				{Version: new("1.20.1")},
				{Version: new("1.20.2")},
			},
			wantSorted: []ske.KubernetesVersion{
				{Version: new("1.20.2")},
				{Version: new("1.20.1")},
				{Version: new("1.20.0")},
				{Version: new("1.19.0")},
			},
		},
		{
			description: "empty slice",
		},
	}
	for _, tc := range testcases {
		t.Run(tc.description, func(t *testing.T) {
			versions := toVersionsWithState(tc.versions, func(version *ske.KubernetesVersion) VersionWithState {
				return version
			})

			sortVersions(versions)

			expectedVersions := toVersionsWithState(tc.wantSorted, func(version *ske.KubernetesVersion) VersionWithState {
				return version
			})
			if diff := cmp.Diff(expectedVersions, versions); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestValidateConfig(t *testing.T) {
	tests := []struct {
		name    string
		model   *Model
		wantErr bool
	}{
		{
			name: "argus and observability null",
			model: &Model{
				Extensions: types.ObjectValueMust(extensionsTypes, map[string]attr.Value{
					"acl":                       types.ObjectNull(aclTypes),
					"dns":                       types.ObjectNull(dnsTypes),
					"argus":                     types.ObjectNull(argusTypes),
					"observability":             types.ObjectNull(observabilityTypes),
					"application_load_balancer": types.ObjectNull(applicationLoadBalancerTypes),
				}),
			},
			wantErr: false,
		},
		{
			name: "argus and observability unknown",
			model: &Model{
				Extensions: types.ObjectValueMust(extensionsTypes, map[string]attr.Value{
					"acl":                       types.ObjectNull(aclTypes),
					"dns":                       types.ObjectNull(dnsTypes),
					"argus":                     types.ObjectUnknown(argusTypes),
					"observability":             types.ObjectUnknown(observabilityTypes),
					"application_load_balancer": types.ObjectNull(applicationLoadBalancerTypes),
				}),
			},
			wantErr: false,
		},
		{
			name: "argus null and observability set",
			model: &Model{
				Extensions: types.ObjectValueMust(extensionsTypes, map[string]attr.Value{
					"acl":   types.ObjectNull(aclTypes),
					"dns":   types.ObjectNull(dnsTypes),
					"argus": types.ObjectNull(argusTypes),
					"observability": types.ObjectValueMust(observabilityTypes, map[string]attr.Value{
						"enabled":     types.BoolValue(true),
						"instance_id": types.StringValue("aid"),
					}),
					"application_load_balancer": types.ObjectNull(applicationLoadBalancerTypes),
				}),
			},
			wantErr: false,
		},
		{
			name: "argus null and observability unknown",
			model: &Model{
				Extensions: types.ObjectValueMust(extensionsTypes, map[string]attr.Value{
					"acl":                       types.ObjectNull(aclTypes),
					"dns":                       types.ObjectNull(dnsTypes),
					"argus":                     types.ObjectNull(argusTypes),
					"observability":             types.ObjectUnknown(observabilityTypes),
					"application_load_balancer": types.ObjectNull(applicationLoadBalancerTypes),
				}),
			},
			wantErr: false,
		},
		{
			name: "argus set and observability null",
			model: &Model{
				Extensions: types.ObjectValueMust(extensionsTypes, map[string]attr.Value{
					"acl": types.ObjectNull(aclTypes),
					"dns": types.ObjectNull(dnsTypes),
					"argus": types.ObjectValueMust(argusTypes, map[string]attr.Value{
						"enabled":           types.BoolValue(true),
						"argus_instance_id": types.StringValue("aid"),
					}),
					"observability":             types.ObjectNull(observabilityTypes),
					"application_load_balancer": types.ObjectNull(applicationLoadBalancerTypes),
				}),
			},
			wantErr: false,
		},
		{
			name: "argus set and observability unknown",
			model: &Model{
				Extensions: types.ObjectValueMust(extensionsTypes, map[string]attr.Value{
					"acl": types.ObjectNull(aclTypes),
					"dns": types.ObjectNull(dnsTypes),
					"argus": types.ObjectValueMust(argusTypes, map[string]attr.Value{
						"enabled":           types.BoolValue(true),
						"argus_instance_id": types.StringValue("aid"),
					}),
					"observability":             types.ObjectUnknown(observabilityTypes),
					"application_load_balancer": types.ObjectNull(applicationLoadBalancerTypes),
				}),
			},
			wantErr: false,
		},
		{
			name: "argus and observability both set",
			model: &Model{
				Extensions: types.ObjectValueMust(extensionsTypes, map[string]attr.Value{
					"acl": types.ObjectNull(aclTypes),
					"dns": types.ObjectNull(dnsTypes),
					"argus": types.ObjectValueMust(argusTypes, map[string]attr.Value{
						"enabled":           types.BoolValue(true),
						"argus_instance_id": types.StringValue("aid"),
					}),
					"observability": types.ObjectValueMust(observabilityTypes, map[string]attr.Value{
						"enabled":     types.BoolValue(true),
						"instance_id": types.StringValue("aid"),
					}),
					"application_load_balancer": types.ObjectNull(applicationLoadBalancerTypes),
				}),
			},
			wantErr: true,
		},
		{
			name: "argus unknown observability null",
			model: &Model{
				Extensions: types.ObjectValueMust(extensionsTypes, map[string]attr.Value{
					"acl":                       types.ObjectNull(aclTypes),
					"dns":                       types.ObjectNull(dnsTypes),
					"argus":                     types.ObjectUnknown(argusTypes),
					"observability":             types.ObjectNull(observabilityTypes),
					"application_load_balancer": types.ObjectNull(applicationLoadBalancerTypes),
				}),
			},
			wantErr: false,
		},
		{
			name: "argus unknown observability set",
			model: &Model{
				Extensions: types.ObjectValueMust(extensionsTypes, map[string]attr.Value{
					"acl":   types.ObjectNull(aclTypes),
					"dns":   types.ObjectNull(dnsTypes),
					"argus": types.ObjectUnknown(argusTypes),
					"observability": types.ObjectValueMust(observabilityTypes, map[string]attr.Value{
						"enabled":     types.BoolValue(true),
						"instance_id": types.StringValue("aid"),
					}),
					"application_load_balancer": types.ObjectNull(applicationLoadBalancerTypes),
				}),
			},
			wantErr: false,
		},
		{
			name: "application_load_balancer unknown",
			model: &Model{
				Extensions: types.ObjectValueMust(extensionsTypes, map[string]attr.Value{
					"acl":                       types.ObjectNull(aclTypes),
					"dns":                       types.ObjectNull(dnsTypes),
					"argus":                     types.ObjectNull(argusTypes),
					"observability":             types.ObjectNull(observabilityTypes),
					"application_load_balancer": types.ObjectUnknown(applicationLoadBalancerTypes),
				}),
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			diags := diag.Diagnostics{}

			validateConfig(ctx, &diags, tt.model)

			if diags.HasError() != tt.wantErr {
				t.Errorf("validateConfig() = %v, want %v", diags.HasError(), tt.wantErr)
			}
		})
	}
}

func TestMapAudit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		input      *ske.Audit
		stateAudit types.Object
		want       types.Object
	}{
		{
			name:       "nil audit",
			input:      nil,
			stateAudit: types.ObjectNull(auditTypes),
			want:       types.ObjectNull(auditTypes),
		},
		{
			name: "audit enabled",
			input: &ske.Audit{
				Enabled: true,
			},
			stateAudit: types.ObjectNull(auditTypes),
			want: types.ObjectValueMust(auditTypes, map[string]attr.Value{
				"enabled": types.BoolValue(true),
			}),
		},
		{
			name: "audit disabled echoed by API",
			input: &ske.Audit{
				Enabled: false,
			},
			stateAudit: types.ObjectNull(auditTypes),
			want: types.ObjectValueMust(auditTypes, map[string]attr.Value{
				"enabled": types.BoolValue(false),
			}),
		},
		{
			name:  "null when API omits audit despite state value",
			input: nil,
			stateAudit: types.ObjectValueMust(auditTypes, map[string]attr.Value{
				"enabled": types.BoolValue(false),
			}),
			want: types.ObjectNull(auditTypes),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			m := &Model{
				Audit: tt.stateAudit,
			}
			cluster := &ske.Cluster{
				Audit: tt.input,
			}

			err := mapAudit(cluster, m)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if diff := cmp.Diff(tt.want, m.Audit); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestMapAccess(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   *ske.Access
		want    basetypes.ObjectValue
		wantErr bool
	}{
		{
			name: "valid IDP",
			input: &ske.Access{
				Idp: &ske.IDP{
					Enabled: true,
					Type:    "stackit",
				},
			},
			want: types.ObjectValueMust(accessTypes, map[string]attr.Value{
				"idp": types.ObjectValueMust(idpTypes, map[string]attr.Value{
					"enabled": types.BoolValue(true),
					"type":    types.StringValue("stackit"),
				}),
			}),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			m := &Model{}
			cluster := &ske.Cluster{
				Access: tt.input,
			}

			err := mapAccess(t.Context(), cluster, m)
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.wantErr && err == nil {
				t.Fatalf("expected error, but got none")
			}

			if diff := cmp.Diff(tt.want, m.Access); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestToAccessPayload(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   basetypes.ObjectValue
		want    *ske.Access
		wantErr bool
	}{
		{
			name:  "null access",
			input: types.ObjectNull(accessTypes),
			want:  nil,
		},
		{
			name:  "unknown access",
			input: types.ObjectUnknown(accessTypes),
			want:  nil,
		},
		{
			name: "valid access",
			input: types.ObjectValueMust(accessTypes, map[string]attr.Value{
				"idp": types.ObjectValueMust(idpTypes, map[string]attr.Value{
					"enabled": types.BoolValue(true),
					"type":    types.StringValue("stackit"),
				}),
			}),
			want: &ske.Access{
				Idp: &ske.IDP{
					Enabled: true,
					Type:    "stackit",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			m := &Model{
				Access: tt.input,
			}

			got, err := toAccessPayload(t.Context(), m)
			if err != nil && !tt.wantErr {
				t.Fatalf("unexpected error: %v", err)
			}

			if err == nil && tt.wantErr {
				t.Fatalf("expected error, but got none")
			}

			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

var defaultIdp = types.ObjectValueMust(
	idpTypes,
	map[string]attr.Value{
		"enabled": types.BoolValue(false),
		"type":    types.StringValue("stackit"),
	},
)

var defaultAccess = types.ObjectValueMust(
	accessTypes,
	map[string]attr.Value{
		"idp": defaultIdp,
	},
)
