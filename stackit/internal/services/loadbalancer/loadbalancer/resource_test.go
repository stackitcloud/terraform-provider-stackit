package loadbalancer

import (
	"context"
	"encoding/base64"
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	loadbalancer "github.com/stackitcloud/stackit-sdk-go/services/loadbalancer/v2api"
)

const (
	testExternalAddress = "95.46.74.109"
)

func TestToCreatePayload(t *testing.T) {
	tests := []struct {
		description string
		input       *Model
		expected    *loadbalancer.CreateLoadBalancerPayload
		isValid     bool
	}{
		{
			description: "default_values_ok",
			input:       &Model{},
			expected: &loadbalancer.CreateLoadBalancerPayload{
				ExternalAddress: nil,
				Listeners:       nil,
				Name:            nil,
				Networks:        nil,
				Options: &loadbalancer.LoadBalancerOptions{
					AccessControl: &loadbalancer.LoadbalancerOptionAccessControl{
						AllowedSourceRanges: nil,
					},
					PrivateNetworkOnly: nil,
					Observability:      &loadbalancer.LoadbalancerOptionObservability{},
				},
				TargetPools: nil,
			},
			isValid: true,
		},
		{
			description: "simple_values_ok",
			input: &Model{
				ExternalAddress: types.StringValue("external_address"),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"env": types.StringValue("prod"),
				}),
				Listeners: types.ListValueMust(types.ObjectType{AttrTypes: listenerTypes}, []attr.Value{
					types.ObjectValueMust(listenerTypes, map[string]attr.Value{
						"display_name": types.StringValue("display_name"),
						"port":         types.Int32Value(80),
						"protocol":     types.StringValue(string(loadbalancer.LISTENERPROTOCOL_PROTOCOL_TCP)),
						"server_name_indicators": types.ListValueMust(types.ObjectType{AttrTypes: serverNameIndicatorTypes}, []attr.Value{
							types.ObjectValueMust(
								serverNameIndicatorTypes,
								map[string]attr.Value{
									"name": types.StringValue("domain.com"),
								},
							),
						},
						),
						"target_pool": types.StringValue("target_pool"),
						"tcp": types.ObjectValueMust(tcpTypes, map[string]attr.Value{
							"idle_timeout": types.StringValue("50s"),
						}),
						"udp": types.ObjectValueMust(udpTypes, map[string]attr.Value{
							"idle_timeout": types.StringValue("50s"),
						}),
					}),
				}),
				Name: types.StringValue("name"),
				Networks: types.ListValueMust(types.ObjectType{AttrTypes: networkTypes}, []attr.Value{
					types.ObjectValueMust(networkTypes, map[string]attr.Value{
						"network_id": types.StringValue("network_id"),
						"role":       types.StringValue(string(loadbalancer.NETWORKROLE_ROLE_LISTENERS_AND_TARGETS)),
					}),
					types.ObjectValueMust(networkTypes, map[string]attr.Value{
						"network_id": types.StringValue("network_id_2"),
						"role":       types.StringValue(string(loadbalancer.NETWORKROLE_ROLE_LISTENERS_AND_TARGETS)),
					}),
				}),
				Options: types.ObjectValueMust(
					optionsTypes,
					map[string]attr.Value{
						"acl": types.SetValueMust(
							types.StringType,
							[]attr.Value{types.StringValue("cidr")}),
						"access_logs":          types.BoolValue(true),
						"ephemeral_address":    types.BoolValue(false),
						"private_network_only": types.BoolValue(false),
						"observability": types.ObjectValueMust(observabilityTypes, map[string]attr.Value{
							"logs": types.ObjectValueMust(observabilityOptionTypes, map[string]attr.Value{
								"credentials_ref": types.StringValue("logs-credentials_ref"),
								"push_url":        types.StringValue("logs-push_url"),
							}),
							"metrics": types.ObjectValueMust(observabilityOptionTypes, map[string]attr.Value{
								"credentials_ref": types.StringValue("metrics-credentials_ref"),
								"push_url":        types.StringValue("metrics-push_url"),
							}),
						}),
					},
				),
				TargetPools: types.ListValueMust(types.ObjectType{AttrTypes: targetPoolTypes}, []attr.Value{
					types.ObjectValueMust(targetPoolTypes, map[string]attr.Value{
						"active_health_check": types.ObjectValueMust(activeHealthCheckTypes, map[string]attr.Value{
							"alt_port":          types.Int32Value(8080),
							"healthy_threshold": types.Int32Value(1),
							"http_health_checks": types.ObjectValueMust(httpHealthChecksTypes, map[string]attr.Value{
								"ok_status": types.SetValueMust(types.StringType, []attr.Value{types.StringValue("200")}),
								"path":      types.StringValue("/health"),
								"tls": types.ObjectValueMust(tlsConfigTypes, map[string]attr.Value{
									"custom_ca":                   types.StringValue("pem-cert"),
									"enabled":                     types.BoolValue(true),
									"skip_certificate_validation": types.BoolValue(false),
								}),
							}),
							"interval":            types.StringValue("2s"),
							"interval_jitter":     types.StringValue("3s"),
							"timeout":             types.StringValue("4s"),
							"unhealthy_threshold": types.Int32Value(5),
						}),
						"name":        types.StringValue("name"),
						"target_port": types.Int32Value(80),
						"targets": types.ListValueMust(types.ObjectType{AttrTypes: targetTypes}, []attr.Value{
							types.ObjectValueMust(targetTypes, map[string]attr.Value{
								"display_name": types.StringValue("display_name"),
								"ip":           types.StringValue("ip"),
							}),
						}),
						"session_persistence": types.ObjectValueMust(sessionPersistenceTypes, map[string]attr.Value{
							"use_source_ip_address": types.BoolValue(true),
						}),
					}),
				}),
			},
			expected: &loadbalancer.CreateLoadBalancerPayload{
				ExternalAddress: new("external_address"),
				Labels:          new(map[string]string{"env": "prod"}),
				Listeners: []loadbalancer.Listener{
					{
						DisplayName: new("display_name"),
						Port:        new(int32(80)),
						Protocol:    new(loadbalancer.LISTENERPROTOCOL_PROTOCOL_TCP),
						ServerNameIndicators: []loadbalancer.ServerNameIndicator{
							{
								Name: new("domain.com"),
							},
						},
						TargetPool: new("target_pool"),
						Tcp: new(loadbalancer.OptionsTCP{
							IdleTimeout: new("50s"),
						}),
						Udp: new(loadbalancer.OptionsUDP{
							IdleTimeout: new("50s"),
						}),
					},
				},
				Name: new("name"),
				Networks: []loadbalancer.Network{
					{
						NetworkId: new("network_id"),
						Role:      new(loadbalancer.NETWORKROLE_ROLE_LISTENERS_AND_TARGETS),
					},
					{
						NetworkId: new("network_id_2"),
						Role:      new(loadbalancer.NETWORKROLE_ROLE_LISTENERS_AND_TARGETS),
					},
				},
				Options: &loadbalancer.LoadBalancerOptions{
					AccessControl: &loadbalancer.LoadbalancerOptionAccessControl{
						AllowedSourceRanges: []string{"cidr"},
					},
					AccessLogs:         new(true),
					EphemeralAddress:   new(false),
					PrivateNetworkOnly: new(false),
					Observability: &loadbalancer.LoadbalancerOptionObservability{
						Logs: &loadbalancer.LoadbalancerOptionLogs{
							CredentialsRef: new("logs-credentials_ref"),
							PushUrl:        new("logs-push_url"),
						},
						Metrics: &loadbalancer.LoadbalancerOptionMetrics{
							CredentialsRef: new("metrics-credentials_ref"),
							PushUrl:        new("metrics-push_url"),
						},
					},
				},
				TargetPools: []loadbalancer.TargetPool{
					{
						ActiveHealthCheck: &loadbalancer.ActiveHealthCheck{
							AltPort:          new(int32(8080)),
							HealthyThreshold: new(int32(1)),
							HttpHealthChecks: &loadbalancer.HttpHealthChecks{
								OkStatuses: []string{"200"},
								Path:       new("/health"),
								Tls: &loadbalancer.TlsConfig{
									CustomCa:                  new(base64.StdEncoding.EncodeToString([]byte("pem-cert"))),
									Enabled:                   new(true),
									SkipCertificateValidation: new(false),
								},
							},
							Interval:           new("2s"),
							IntervalJitter:     new("3s"),
							Timeout:            new("4s"),
							UnhealthyThreshold: new(int32(5)),
						},
						Name:       new("name"),
						TargetPort: new(int32(80)),
						Targets: []loadbalancer.Target{
							{
								DisplayName: new("display_name"),
								Ip:          new("ip"),
							},
						},
						SessionPersistence: &loadbalancer.SessionPersistence{
							UseSourceIpAddress: new(true),
						},
					},
				},
			},
			isValid: true,
		},
		{
			description: "ephemeral_address_omits_external_address",
			input: &Model{
				ExternalAddress: types.StringValue("external_address"),
				Options: types.ObjectValueMust(
					optionsTypes,
					map[string]attr.Value{
						"acl":                  types.SetNull(types.StringType),
						"access_logs":          types.BoolNull(),
						"ephemeral_address":    types.BoolValue(true),
						"private_network_only": types.BoolNull(),
						"observability":        types.ObjectNull(observabilityTypes),
					},
				),
			},
			expected: &loadbalancer.CreateLoadBalancerPayload{
				ExternalAddress: nil,
				Options: &loadbalancer.LoadBalancerOptions{
					AccessControl:    &loadbalancer.LoadbalancerOptionAccessControl{},
					EphemeralAddress: new(true),
				},
			},
			isValid: true,
		},
		{
			description: "service_plan_ok",
			input: &Model{
				PlanId:          types.StringValue("p10"),
				ExternalAddress: types.StringValue("external_address"),
				Listeners: types.ListValueMust(types.ObjectType{AttrTypes: listenerTypes}, []attr.Value{
					types.ObjectValueMust(listenerTypes, map[string]attr.Value{
						"display_name": types.StringValue("display_name"),
						"port":         types.Int32Value(80),
						"protocol":     types.StringValue(string(loadbalancer.LISTENERPROTOCOL_PROTOCOL_TCP)),
						"server_name_indicators": types.ListValueMust(types.ObjectType{AttrTypes: serverNameIndicatorTypes}, []attr.Value{
							types.ObjectValueMust(
								serverNameIndicatorTypes,
								map[string]attr.Value{
									"name": types.StringValue("domain.com"),
								},
							),
						},
						),
						"target_pool": types.StringValue("target_pool"),
						"tcp":         types.ObjectNull(tcpTypes),
						"udp":         types.ObjectNull(udpTypes),
					}),
				}),
				Name: types.StringValue("name"),
				Networks: types.ListValueMust(types.ObjectType{AttrTypes: networkTypes}, []attr.Value{
					types.ObjectValueMust(networkTypes, map[string]attr.Value{
						"network_id": types.StringValue("network_id"),
						"role":       types.StringValue(string(loadbalancer.NETWORKROLE_ROLE_LISTENERS_AND_TARGETS)),
					}),
					types.ObjectValueMust(networkTypes, map[string]attr.Value{
						"network_id": types.StringValue("network_id_2"),
						"role":       types.StringValue(string(loadbalancer.NETWORKROLE_ROLE_LISTENERS_AND_TARGETS)),
					}),
				}),
				Options: types.ObjectValueMust(
					optionsTypes,
					map[string]attr.Value{
						"acl": types.SetValueMust(
							types.StringType,
							[]attr.Value{types.StringValue("cidr")}),
						"access_logs":          types.BoolNull(),
						"ephemeral_address":    types.BoolNull(),
						"private_network_only": types.BoolValue(true),
						"observability": types.ObjectValueMust(observabilityTypes, map[string]attr.Value{
							"logs": types.ObjectValueMust(observabilityOptionTypes, map[string]attr.Value{
								"credentials_ref": types.StringValue("logs-credentials_ref"),
								"push_url":        types.StringValue("logs-push_url"),
							}),
							"metrics": types.ObjectValueMust(observabilityOptionTypes, map[string]attr.Value{
								"credentials_ref": types.StringValue("metrics-credentials_ref"),
								"push_url":        types.StringValue("metrics-push_url"),
							}),
						}),
					},
				),
				TargetPools: types.ListValueMust(types.ObjectType{AttrTypes: targetPoolTypes}, []attr.Value{
					types.ObjectValueMust(targetPoolTypes, map[string]attr.Value{
						"active_health_check": types.ObjectValueMust(activeHealthCheckTypes, map[string]attr.Value{
							"alt_port":            types.Int32Null(),
							"healthy_threshold":   types.Int32Value(1),
							"http_health_checks":  types.ObjectNull(httpHealthChecksTypes),
							"interval":            types.StringValue("2s"),
							"interval_jitter":     types.StringValue("3s"),
							"timeout":             types.StringValue("4s"),
							"unhealthy_threshold": types.Int32Value(5),
						}),
						"name":        types.StringValue("name"),
						"target_port": types.Int32Value(80),
						"targets": types.ListValueMust(types.ObjectType{AttrTypes: targetTypes}, []attr.Value{
							types.ObjectValueMust(targetTypes, map[string]attr.Value{
								"display_name": types.StringValue("display_name"),
								"ip":           types.StringValue("ip"),
							}),
						}),
						"session_persistence": types.ObjectValueMust(sessionPersistenceTypes, map[string]attr.Value{
							"use_source_ip_address": types.BoolValue(true),
						}),
					}),
				}),
			},
			expected: &loadbalancer.CreateLoadBalancerPayload{
				PlanId:          new("p10"),
				ExternalAddress: nil,
				Listeners: []loadbalancer.Listener{
					{
						DisplayName: new("display_name"),
						Port:        new(int32(80)),
						Protocol:    new(loadbalancer.LISTENERPROTOCOL_PROTOCOL_TCP),
						ServerNameIndicators: []loadbalancer.ServerNameIndicator{
							{
								Name: new("domain.com"),
							},
						},
						TargetPool: new("target_pool"),
					},
				},
				Name: new("name"),
				Networks: []loadbalancer.Network{
					{
						NetworkId: new("network_id"),
						Role:      new(loadbalancer.NETWORKROLE_ROLE_LISTENERS_AND_TARGETS),
					},
					{
						NetworkId: new("network_id_2"),
						Role:      new(loadbalancer.NETWORKROLE_ROLE_LISTENERS_AND_TARGETS),
					},
				},
				Options: &loadbalancer.LoadBalancerOptions{
					AccessControl: &loadbalancer.LoadbalancerOptionAccessControl{
						AllowedSourceRanges: []string{"cidr"},
					},
					PrivateNetworkOnly: new(true),
					Observability: &loadbalancer.LoadbalancerOptionObservability{
						Logs: &loadbalancer.LoadbalancerOptionLogs{
							CredentialsRef: new("logs-credentials_ref"),
							PushUrl:        new("logs-push_url"),
						},
						Metrics: &loadbalancer.LoadbalancerOptionMetrics{
							CredentialsRef: new("metrics-credentials_ref"),
							PushUrl:        new("metrics-push_url"),
						},
					},
				},
				TargetPools: []loadbalancer.TargetPool{
					{
						ActiveHealthCheck: &loadbalancer.ActiveHealthCheck{
							HealthyThreshold:   new(int32(1)),
							Interval:           new("2s"),
							IntervalJitter:     new("3s"),
							Timeout:            new("4s"),
							UnhealthyThreshold: new(int32(5)),
						},
						Name:       new("name"),
						TargetPort: new(int32(80)),
						Targets: []loadbalancer.Target{
							{
								DisplayName: new("display_name"),
								Ip:          new("ip"),
							},
						},
						SessionPersistence: &loadbalancer.SessionPersistence{
							UseSourceIpAddress: new(true),
						},
					},
				},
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

func TestMapFields(t *testing.T) {
	const testRegion = "eu01"

	id := fmt.Sprintf("%s,%s,%s", "pid", testRegion, "name")

	tests := []struct {
		description             string
		input                   *loadbalancer.LoadBalancer
		modelPrivateNetworkOnly *bool
		region                  string
		expected                *Model
		isValid                 bool
	}{
		{
			description: "default_values_ok",
			input: &loadbalancer.LoadBalancer{
				ExternalAddress: nil,
				Listeners:       nil,
				Name:            new("name"),
				Networks:        nil,
				Options: &loadbalancer.LoadBalancerOptions{
					AccessControl: &loadbalancer.LoadbalancerOptionAccessControl{
						AllowedSourceRanges: nil,
					},
					PrivateNetworkOnly: nil,
					Observability: &loadbalancer.LoadbalancerOptionObservability{
						Logs:    &loadbalancer.LoadbalancerOptionLogs{},
						Metrics: &loadbalancer.LoadbalancerOptionMetrics{},
					},
				},
				TargetPools: nil,
			},
			modelPrivateNetworkOnly: nil,
			region:                  testRegion,
			expected: &Model{
				Id:              types.StringValue(id),
				ProjectId:       types.StringValue("pid"),
				Errors:          types.SetNull(types.ObjectType{AttrTypes: errorsTypes}),
				ExternalAddress: types.StringNull(),
				Labels:          types.MapNull(types.StringType),
				Listeners:       types.ListNull(types.ObjectType{AttrTypes: listenerTypes}),
				Name:            types.StringValue("name"),
				Networks:        types.ListNull(types.ObjectType{AttrTypes: networkTypes}),
				Options: types.ObjectValueMust(optionsTypes, map[string]attr.Value{
					"acl":                  types.SetNull(types.StringType),
					"access_logs":          types.BoolNull(),
					"ephemeral_address":    types.BoolNull(),
					"private_network_only": types.BoolNull(),
					"observability": types.ObjectValueMust(observabilityTypes, map[string]attr.Value{
						"logs": types.ObjectValueMust(observabilityOptionTypes, map[string]attr.Value{
							"credentials_ref": types.StringNull(),
							"push_url":        types.StringNull(),
						}),
						"metrics": types.ObjectValueMust(observabilityOptionTypes, map[string]attr.Value{
							"credentials_ref": types.StringNull(),
							"push_url":        types.StringNull(),
						}),
					}),
				}),
				PrivateAddress:              types.StringNull(),
				SecurityGroupId:             types.StringNull(),
				LoadBalancerSecurityGroupId: types.StringNull(),
				Status:                      types.StringNull(),
				TargetPools:                 types.ListNull(types.ObjectType{AttrTypes: targetPoolTypes}),
				Region:                      types.StringValue(testRegion),
			},
			isValid: true,
		},
		{
			description: "simple_values_ok",
			input: &loadbalancer.LoadBalancer{
				ExternalAddress: new("external_address"),
				Labels:          new(map[string]string{"env": "prod"}),
				Listeners: []loadbalancer.Listener{
					{
						DisplayName: new("display_name"),
						Port:        new(int32(80)),
						Protocol:    new(loadbalancer.LISTENERPROTOCOL_PROTOCOL_TCP),
						ServerNameIndicators: []loadbalancer.ServerNameIndicator{
							{
								Name: new("domain.com"),
							},
						},
						TargetPool: new("target_pool"),
						Tcp: &loadbalancer.OptionsTCP{
							IdleTimeout: new("50s"),
						},
						Udp: &loadbalancer.OptionsUDP{
							IdleTimeout: new("50s"),
						},
					},
				},
				Name: new("name"),
				Networks: []loadbalancer.Network{
					{
						NetworkId: new("network_id"),
						Role:      new(loadbalancer.NETWORKROLE_ROLE_LISTENERS_AND_TARGETS),
					},
					{
						NetworkId: new("network_id_2"),
						Role:      new(loadbalancer.NETWORKROLE_ROLE_LISTENERS_AND_TARGETS),
					},
				},
				Options: new(loadbalancer.LoadBalancerOptions{
					AccessLogs:         new(true),
					EphemeralAddress:   new(false),
					PrivateNetworkOnly: new(true),
					Observability: &loadbalancer.LoadbalancerOptionObservability{
						Logs: &loadbalancer.LoadbalancerOptionLogs{
							CredentialsRef: new("logs_credentials_ref"),
							PushUrl:        new("logs_push_url"),
						},
						Metrics: &loadbalancer.LoadbalancerOptionMetrics{
							CredentialsRef: new("metrics_credentials_ref"),
							PushUrl:        new("metrics_push_url"),
						},
					},
				}),
				Status: new(loadbalancer.LOADBALANCERSTATUS_STATUS_READY),
				TargetSecurityGroup: new(loadbalancer.SecurityGroup{
					Id:   new("sg-id-12345"),
					Name: new("sg-name-abcde"),
				}),
				LoadBalancerSecurityGroup: new(loadbalancer.SecurityGroup{
					Id:   new("lb-sg-id-12345"),
					Name: new("lb-sg-name-abcde"),
				}),
				TargetPools: []loadbalancer.TargetPool{
					{
						ActiveHealthCheck: new(loadbalancer.ActiveHealthCheck{
							AltPort:          new(int32(8080)),
							HealthyThreshold: new(int32(1)),
							HttpHealthChecks: &loadbalancer.HttpHealthChecks{
								OkStatuses: []string{"200"},
								Path:       new("/health"),
								Tls: &loadbalancer.TlsConfig{
									CustomCa:                  new(base64.StdEncoding.EncodeToString([]byte("pem-cert"))),
									Enabled:                   new(true),
									SkipCertificateValidation: new(false),
								},
							},
							Interval:           new("2s"),
							IntervalJitter:     new("3s"),
							Timeout:            new("4s"),
							UnhealthyThreshold: new(int32(5)),
						}),
						Name:       new("name"),
						TargetPort: new(int32(80)),
						Targets: []loadbalancer.Target{
							{
								DisplayName: new("display_name"),
								Ip:          new("ip"),
							},
						},
						SessionPersistence: new(loadbalancer.SessionPersistence{
							UseSourceIpAddress: new(true),
						}),
					},
				},
			},
			modelPrivateNetworkOnly: nil,
			region:                  testRegion,
			expected: &Model{
				Id:              types.StringValue(id),
				ProjectId:       types.StringValue("pid"),
				Errors:          types.SetNull(types.ObjectType{AttrTypes: errorsTypes}),
				ExternalAddress: types.StringValue("external_address"),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"env": types.StringValue("prod"),
				}),
				SecurityGroupId:             types.StringValue("sg-id-12345"),
				LoadBalancerSecurityGroupId: types.StringValue("lb-sg-id-12345"),
				Status:                      types.StringValue(string(loadbalancer.LOADBALANCERSTATUS_STATUS_READY)),
				Listeners: types.ListValueMust(types.ObjectType{AttrTypes: listenerTypes}, []attr.Value{
					types.ObjectValueMust(listenerTypes, map[string]attr.Value{
						"display_name": types.StringValue("display_name"),
						"port":         types.Int32Value(80),
						"protocol":     types.StringValue(string(loadbalancer.LISTENERPROTOCOL_PROTOCOL_TCP)),
						"server_name_indicators": types.ListValueMust(types.ObjectType{AttrTypes: serverNameIndicatorTypes}, []attr.Value{
							types.ObjectValueMust(
								serverNameIndicatorTypes,
								map[string]attr.Value{
									"name": types.StringValue("domain.com"),
								},
							),
						},
						),
						"target_pool": types.StringValue("target_pool"),
						"tcp": types.ObjectValueMust(tcpTypes, map[string]attr.Value{
							"idle_timeout": types.StringValue("50s"),
						}),
						"udp": types.ObjectValueMust(udpTypes, map[string]attr.Value{
							"idle_timeout": types.StringValue("50s"),
						}),
					}),
				}),
				Name: types.StringValue("name"),
				Networks: types.ListValueMust(types.ObjectType{AttrTypes: networkTypes}, []attr.Value{
					types.ObjectValueMust(networkTypes, map[string]attr.Value{
						"network_id": types.StringValue("network_id"),
						"role":       types.StringValue(string(loadbalancer.NETWORKROLE_ROLE_LISTENERS_AND_TARGETS)),
					}),
					types.ObjectValueMust(networkTypes, map[string]attr.Value{
						"network_id": types.StringValue("network_id_2"),
						"role":       types.StringValue(string(loadbalancer.NETWORKROLE_ROLE_LISTENERS_AND_TARGETS)),
					}),
				}),
				Options: types.ObjectValueMust(
					optionsTypes,
					map[string]attr.Value{
						"access_logs":          types.BoolValue(true),
						"ephemeral_address":    types.BoolValue(false),
						"private_network_only": types.BoolValue(true),
						"acl":                  types.SetNull(types.StringType),
						"observability": types.ObjectValueMust(observabilityTypes, map[string]attr.Value{
							"logs": types.ObjectValueMust(observabilityOptionTypes, map[string]attr.Value{
								"credentials_ref": types.StringValue("logs_credentials_ref"),
								"push_url":        types.StringValue("logs_push_url"),
							}),
							"metrics": types.ObjectValueMust(observabilityOptionTypes, map[string]attr.Value{
								"credentials_ref": types.StringValue("metrics_credentials_ref"),
								"push_url":        types.StringValue("metrics_push_url"),
							}),
						}),
					},
				),
				TargetPools: types.ListValueMust(types.ObjectType{AttrTypes: targetPoolTypes}, []attr.Value{
					types.ObjectValueMust(targetPoolTypes, map[string]attr.Value{
						"active_health_check": types.ObjectValueMust(activeHealthCheckTypes, map[string]attr.Value{
							"alt_port":          types.Int32Value(8080),
							"healthy_threshold": types.Int32Value(1),
							"http_health_checks": types.ObjectValueMust(httpHealthChecksTypes, map[string]attr.Value{
								"ok_status": types.SetValueMust(types.StringType, []attr.Value{types.StringValue("200")}),
								"path":      types.StringValue("/health"),
								"tls": types.ObjectValueMust(tlsConfigTypes, map[string]attr.Value{
									"custom_ca":                   types.StringValue("pem-cert"),
									"enabled":                     types.BoolValue(true),
									"skip_certificate_validation": types.BoolValue(false),
								}),
							}),
							"interval":            types.StringValue("2s"),
							"interval_jitter":     types.StringValue("3s"),
							"timeout":             types.StringValue("4s"),
							"unhealthy_threshold": types.Int32Value(5),
						}),
						"name":        types.StringValue("name"),
						"target_port": types.Int32Value(80),
						"targets": types.ListValueMust(types.ObjectType{AttrTypes: targetTypes}, []attr.Value{
							types.ObjectValueMust(targetTypes, map[string]attr.Value{
								"display_name": types.StringValue("display_name"),
								"ip":           types.StringValue("ip"),
							}),
						}),
						"session_persistence": types.ObjectValueMust(sessionPersistenceTypes, map[string]attr.Value{
							"use_source_ip_address": types.BoolValue(true),
						}),
					}),
				}),
				Region: types.StringValue(testRegion),
			},
			isValid: true,
		},
		{
			description: "errors_mapped_ok",
			input: &loadbalancer.LoadBalancer{
				Errors: []loadbalancer.LoadBalancerError{
					{
						Description: new("floating ip missing"),
						Type:        new(loadbalancer.LOADBALANCERERRORTYPE_TYPE_FIP_NOT_FOUND),
					},
				},
				Name: new("name"),
				Options: &loadbalancer.LoadBalancerOptions{
					AccessControl: &loadbalancer.LoadbalancerOptionAccessControl{},
					Observability: &loadbalancer.LoadbalancerOptionObservability{},
				},
			},
			modelPrivateNetworkOnly: nil,
			region:                  testRegion,
			expected: &Model{
				Id:        types.StringValue(id),
				ProjectId: types.StringValue("pid"),
				Errors: types.SetValueMust(types.ObjectType{AttrTypes: errorsTypes}, []attr.Value{
					types.ObjectValueMust(errorsTypes, map[string]attr.Value{
						"description": types.StringValue("floating ip missing"),
						"type":        types.StringValue(string(loadbalancer.LOADBALANCERERRORTYPE_TYPE_FIP_NOT_FOUND)),
					}),
				}),
				ExternalAddress:             types.StringNull(),
				Labels:                      types.MapNull(types.StringType),
				Listeners:                   types.ListNull(types.ObjectType{AttrTypes: listenerTypes}),
				Name:                        types.StringValue("name"),
				Networks:                    types.ListNull(types.ObjectType{AttrTypes: networkTypes}),
				PrivateAddress:              types.StringNull(),
				SecurityGroupId:             types.StringNull(),
				LoadBalancerSecurityGroupId: types.StringNull(),
				Status:                      types.StringNull(),
				TargetPools:                 types.ListNull(types.ObjectType{AttrTypes: targetPoolTypes}),
				Region:                      types.StringValue(testRegion),
				Options: types.ObjectValueMust(optionsTypes, map[string]attr.Value{
					"acl":                  types.SetNull(types.StringType),
					"access_logs":          types.BoolNull(),
					"ephemeral_address":    types.BoolNull(),
					"private_network_only": types.BoolNull(),
					"observability": types.ObjectValueMust(observabilityTypes, map[string]attr.Value{
						"logs": types.ObjectValueMust(observabilityOptionTypes, map[string]attr.Value{
							"credentials_ref": types.StringNull(),
							"push_url":        types.StringNull(),
						}),
						"metrics": types.ObjectValueMust(observabilityOptionTypes, map[string]attr.Value{
							"credentials_ref": types.StringNull(),
							"push_url":        types.StringNull(),
						}),
					}),
				}),
			},
			isValid: true,
		},
		{
			description: "simple_values_ok_with_null_private_network_only_response",
			input: &loadbalancer.LoadBalancer{
				ExternalAddress: new("external_address"),
				Listeners: []loadbalancer.Listener{
					{
						DisplayName: new("display_name"),
						Port:        new(int32(80)),
						Protocol:    new(loadbalancer.LISTENERPROTOCOL_PROTOCOL_TCP),
						ServerNameIndicators: []loadbalancer.ServerNameIndicator{
							{
								Name: new("domain.com"),
							},
						},
						TargetPool: new("target_pool"),
					},
				},
				Name: new("name"),
				Networks: []loadbalancer.Network{
					{
						NetworkId: new("network_id"),
						Role:      new(loadbalancer.NETWORKROLE_ROLE_LISTENERS_AND_TARGETS),
					},
					{
						NetworkId: new("network_id_2"),
						Role:      new(loadbalancer.NETWORKROLE_ROLE_LISTENERS_AND_TARGETS),
					},
				},
				Options: new(loadbalancer.LoadBalancerOptions{
					AccessControl: &loadbalancer.LoadbalancerOptionAccessControl{
						AllowedSourceRanges: []string{"cidr"},
					},
					PrivateNetworkOnly: nil, // API sets this to nil if it's false in the request
					Observability: &loadbalancer.LoadbalancerOptionObservability{
						Logs: &loadbalancer.LoadbalancerOptionLogs{
							CredentialsRef: new("logs_credentials_ref"),
							PushUrl:        new("logs_push_url"),
						},
						Metrics: &loadbalancer.LoadbalancerOptionMetrics{
							CredentialsRef: new("metrics_credentials_ref"),
							PushUrl:        new("metrics_push_url"),
						},
					},
				}),
				TargetPools: []loadbalancer.TargetPool{
					{
						ActiveHealthCheck: new(loadbalancer.ActiveHealthCheck{
							HealthyThreshold:   new(int32(1)),
							Interval:           new("2s"),
							IntervalJitter:     new("3s"),
							Timeout:            new("4s"),
							UnhealthyThreshold: new(int32(5)),
						}),
						Name:       new("name"),
						TargetPort: new(int32(80)),
						Targets: []loadbalancer.Target{
							{
								DisplayName: new("display_name"),
								Ip:          new("ip"),
							},
						},
						SessionPersistence: new(loadbalancer.SessionPersistence{
							UseSourceIpAddress: new(true),
						}),
					},
				},
			},
			modelPrivateNetworkOnly: new(false),
			region:                  testRegion,
			expected: &Model{
				Id:              types.StringValue(id),
				ProjectId:       types.StringValue("pid"),
				Errors:          types.SetNull(types.ObjectType{AttrTypes: errorsTypes}),
				ExternalAddress: types.StringValue("external_address"),
				Labels:          types.MapNull(types.StringType),
				Listeners: types.ListValueMust(types.ObjectType{AttrTypes: listenerTypes}, []attr.Value{
					types.ObjectValueMust(listenerTypes, map[string]attr.Value{
						"display_name": types.StringValue("display_name"),
						"port":         types.Int32Value(80),
						"protocol":     types.StringValue(string(loadbalancer.LISTENERPROTOCOL_PROTOCOL_TCP)),
						"server_name_indicators": types.ListValueMust(types.ObjectType{AttrTypes: serverNameIndicatorTypes}, []attr.Value{
							types.ObjectValueMust(
								serverNameIndicatorTypes,
								map[string]attr.Value{
									"name": types.StringValue("domain.com"),
								},
							),
						},
						),
						"target_pool": types.StringValue("target_pool"),
						"tcp":         types.ObjectNull(tcpTypes),
						"udp":         types.ObjectNull(udpTypes),
					}),
				}),
				Name: types.StringValue("name"),
				Networks: types.ListValueMust(types.ObjectType{AttrTypes: networkTypes}, []attr.Value{
					types.ObjectValueMust(networkTypes, map[string]attr.Value{
						"network_id": types.StringValue("network_id"),
						"role":       types.StringValue(string(loadbalancer.NETWORKROLE_ROLE_LISTENERS_AND_TARGETS)),
					}),
					types.ObjectValueMust(networkTypes, map[string]attr.Value{
						"network_id": types.StringValue("network_id_2"),
						"role":       types.StringValue(string(loadbalancer.NETWORKROLE_ROLE_LISTENERS_AND_TARGETS)),
					}),
				}),
				Options: types.ObjectValueMust(
					optionsTypes,
					map[string]attr.Value{
						"acl": types.SetValueMust(
							types.StringType,
							[]attr.Value{types.StringValue("cidr")}),
						"access_logs":          types.BoolValue(false),
						"ephemeral_address":    types.BoolValue(false),
						"private_network_only": types.BoolValue(false),
						"observability": types.ObjectValueMust(observabilityTypes, map[string]attr.Value{
							"logs": types.ObjectValueMust(observabilityOptionTypes, map[string]attr.Value{
								"credentials_ref": types.StringValue("logs_credentials_ref"),
								"push_url":        types.StringValue("logs_push_url"),
							}),
							"metrics": types.ObjectValueMust(observabilityOptionTypes, map[string]attr.Value{
								"credentials_ref": types.StringValue("metrics_credentials_ref"),
								"push_url":        types.StringValue("metrics_push_url"),
							}),
						}),
					},
				),
				Status: types.StringNull(),
				TargetPools: types.ListValueMust(types.ObjectType{AttrTypes: targetPoolTypes}, []attr.Value{
					types.ObjectValueMust(targetPoolTypes, map[string]attr.Value{
						"active_health_check": types.ObjectValueMust(activeHealthCheckTypes, map[string]attr.Value{
							"alt_port":            types.Int32Null(),
							"healthy_threshold":   types.Int32Value(1),
							"http_health_checks":  types.ObjectNull(httpHealthChecksTypes),
							"interval":            types.StringValue("2s"),
							"interval_jitter":     types.StringValue("3s"),
							"timeout":             types.StringValue("4s"),
							"unhealthy_threshold": types.Int32Value(5),
						}),
						"name":        types.StringValue("name"),
						"target_port": types.Int32Value(80),
						"targets": types.ListValueMust(types.ObjectType{AttrTypes: targetTypes}, []attr.Value{
							types.ObjectValueMust(targetTypes, map[string]attr.Value{
								"display_name": types.StringValue("display_name"),
								"ip":           types.StringValue("ip"),
							}),
						}),
						"session_persistence": types.ObjectValueMust(sessionPersistenceTypes, map[string]attr.Value{
							"use_source_ip_address": types.BoolValue(true),
						}),
					}),
				}),
				Region: types.StringValue(testRegion),
			},
			isValid: true,
		},
		{
			description:             "nil_response",
			input:                   nil,
			modelPrivateNetworkOnly: nil,
			region:                  testRegion,
			expected:                &Model{},
			isValid:                 false,
		},
		{
			description:             "no_name",
			input:                   &loadbalancer.LoadBalancer{},
			modelPrivateNetworkOnly: nil,
			region:                  testRegion,
			expected:                &Model{},
			isValid:                 false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			model := &Model{
				ProjectId: tt.expected.ProjectId,
			}
			if tt.modelPrivateNetworkOnly != nil {
				model.Options = types.ObjectValueMust(optionsTypes, map[string]attr.Value{
					"access_logs":          types.BoolValue(false),
					"ephemeral_address":    types.BoolValue(false),
					"private_network_only": types.BoolValue(*tt.modelPrivateNetworkOnly),
					"acl":                  types.SetNull(types.StringType),
					"observability": types.ObjectValueMust(observabilityTypes, map[string]attr.Value{
						"logs": types.ObjectValueMust(observabilityOptionTypes, map[string]attr.Value{
							"credentials_ref": types.StringNull(),
							"push_url":        types.StringNull(),
						}),
						"metrics": types.ObjectValueMust(observabilityOptionTypes, map[string]attr.Value{
							"credentials_ref": types.StringNull(),
							"push_url":        types.StringNull(),
						}),
					}),
				})
			}

			err := mapFields(context.Background(), tt.input, model, tt.region)
			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}

			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}

			if tt.isValid {
				diff := cmp.Diff(model, tt.expected)
				if diff != "" {
					t.Fatalf("Data does not match: %s", diff)
				}
			}
		})
	}
}

func Test_validateConfig(t *testing.T) {
	type args struct {
		ExternalAddress    *string
		PrivateNetworkOnly *bool
		EphemeralAddress   *bool
	}

	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name: "happy case 1: private_network_only is not set and external_address is set",
			args: args{
				ExternalAddress:    new(testExternalAddress),
				PrivateNetworkOnly: nil,
			},
			wantErr: false,
		},
		{
			name: "happy case 2: private_network_only is set to false and external_address is set",
			args: args{
				ExternalAddress:    new(testExternalAddress),
				PrivateNetworkOnly: new(false),
			},
			wantErr: false,
		},
		{
			name: "happy case 3: private_network_only is set to true and external_address is not set",
			args: args{
				ExternalAddress:    nil,
				PrivateNetworkOnly: new(true),
			},
			wantErr: false,
		},
		{
			name: "happy case 4: ephemeral_address is set to true and others are not set",
			args: args{
				ExternalAddress:    nil,
				PrivateNetworkOnly: nil,
				EphemeralAddress:   new(true),
			},
			wantErr: false,
		},
		{
			name: "error case 1: private_network_only and external_address are set",
			args: args{
				ExternalAddress:    new(testExternalAddress),
				PrivateNetworkOnly: new(true),
			},
			wantErr: true,
		},
		{
			name: "error case 2: private_network_only is not set and external_address is not set",
			args: args{
				ExternalAddress:    nil,
				PrivateNetworkOnly: nil,
			},
			wantErr: true,
		},
		{
			name: "error case 3: private_network_only is set to false and external_address is not set",
			args: args{
				ExternalAddress:    nil,
				PrivateNetworkOnly: new(false),
			},
			wantErr: true,
		},
		{
			name: "error case 4: ephemeral_address and external_address are set",
			args: args{
				ExternalAddress:  new(testExternalAddress),
				EphemeralAddress: new(true),
			},
			wantErr: true,
		},
		{
			name: "error case 5: ephemeral_address and private_network_only are set",
			args: args{
				PrivateNetworkOnly: new(true),
				EphemeralAddress:   new(true),
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			diags := diag.Diagnostics{}
			model := &Model{
				ExternalAddress: types.StringPointerValue(tt.args.ExternalAddress),
				Options: types.ObjectValueMust(optionsTypes, map[string]attr.Value{
					"acl":                  types.SetNull(types.StringType),
					"access_logs":          types.BoolNull(),
					"ephemeral_address":    types.BoolPointerValue(tt.args.EphemeralAddress),
					"observability":        types.ObjectNull(observabilityTypes),
					"private_network_only": types.BoolPointerValue(tt.args.PrivateNetworkOnly),
				}),
			}

			validateConfig(ctx, &diags, model)

			if diags.HasError() != tt.wantErr {
				t.Errorf("validateConfig() = %v, want %v", diags.HasError(), tt.wantErr)
			}
		})
	}
}

func Test_validateConfigHealthCheckTLS(t *testing.T) {
	tests := []struct {
		name     string
		customCA *string
		enabled  bool
		skip     bool
		wantErr  bool
	}{
		{name: "custom CA requires TLS", customCA: new("pem"), wantErr: true},
		{name: "custom CA cannot skip validation", customCA: new("pem"), enabled: true, skip: true, wantErr: true},
		{name: "custom CA with verified TLS", customCA: new("pem"), enabled: true},
		{name: "no custom CA", enabled: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			customCA := types.StringPointerValue(tt.customCA)
			tls := types.ObjectValueMust(tlsConfigTypes, map[string]attr.Value{
				"custom_ca":                   customCA,
				"enabled":                     types.BoolValue(tt.enabled),
				"skip_certificate_validation": types.BoolValue(tt.skip),
			})
			httpHealthChecks := types.ObjectValueMust(httpHealthChecksTypes, map[string]attr.Value{
				"ok_status": types.SetValueMust(types.StringType, []attr.Value{types.StringValue("200")}),
				"path":      types.StringValue("/health"),
				"tls":       tls,
			})
			activeHealthCheck := types.ObjectValueMust(activeHealthCheckTypes, map[string]attr.Value{
				"alt_port":            types.Int32Null(),
				"healthy_threshold":   types.Int32Null(),
				"http_health_checks":  httpHealthChecks,
				"interval":            types.StringNull(),
				"interval_jitter":     types.StringNull(),
				"timeout":             types.StringNull(),
				"unhealthy_threshold": types.Int32Null(),
			})
			targetPool := types.ObjectValueMust(targetPoolTypes, map[string]attr.Value{
				"active_health_check": activeHealthCheck,
				"name":                types.StringValue("pool"),
				"target_port":         types.Int32Value(8080),
				"targets":             types.ListNull(types.ObjectType{AttrTypes: targetTypes}),
				"session_persistence": types.ObjectNull(sessionPersistenceTypes),
			})
			model := &Model{
				ExternalAddress: types.StringValue(testExternalAddress),
				TargetPools:     types.ListValueMust(types.ObjectType{AttrTypes: targetPoolTypes}, []attr.Value{targetPool}),
			}
			diags := diag.Diagnostics{}

			validateConfig(context.Background(), &diags, model)

			if diags.HasError() != tt.wantErr {
				t.Errorf("validateConfig() error = %v, wantErr %v", diags.HasError(), tt.wantErr)
			}
		})
	}
}

func Test_toUpdatePayload(t *testing.T) {
	tests := []struct {
		description string
		input       *Model
		expected    *loadbalancer.UpdateLoadBalancerPayload
		isValid     bool
	}{
		{
			description: "default_values_ok",
			input:       &Model{},
			expected: &loadbalancer.UpdateLoadBalancerPayload{
				ExternalAddress: nil,
				Listeners:       nil,
				Name:            nil,
				Networks:        nil,
				Options: &loadbalancer.LoadBalancerOptions{
					AccessControl: &loadbalancer.LoadbalancerOptionAccessControl{
						AllowedSourceRanges: nil,
					},
					PrivateNetworkOnly: nil,
					Observability:      &loadbalancer.LoadbalancerOptionObservability{},
				},
				TargetPools: nil,
			},
			isValid: true,
		},
		{
			description: "default_values_with_version_ok",
			input: &Model{
				Version: types.StringValue("lb-1"),
			},
			expected: &loadbalancer.UpdateLoadBalancerPayload{
				ExternalAddress: nil,
				Listeners:       nil,
				Name:            nil,
				Networks:        nil,
				Options: &loadbalancer.LoadBalancerOptions{
					AccessControl: &loadbalancer.LoadbalancerOptionAccessControl{
						AllowedSourceRanges: nil,
					},
					PrivateNetworkOnly: nil,
					Observability:      &loadbalancer.LoadbalancerOptionObservability{},
				},
				TargetPools: nil,
				Version:     new("lb-1"),
			},
			isValid: true,
		},
		{
			description: "simple_values_ok",
			input: &Model{
				ExternalAddress: types.StringValue("external_address"),
				Labels: types.MapValueMust(types.StringType, map[string]attr.Value{
					"env": types.StringValue("prod"),
				}),
				Listeners: types.ListValueMust(types.ObjectType{AttrTypes: listenerTypes}, []attr.Value{
					types.ObjectValueMust(listenerTypes, map[string]attr.Value{
						"display_name": types.StringValue("display_name"),
						"port":         types.Int32Value(80),
						"protocol":     types.StringValue(string(loadbalancer.LISTENERPROTOCOL_PROTOCOL_TCP)),
						"server_name_indicators": types.ListValueMust(types.ObjectType{AttrTypes: serverNameIndicatorTypes}, []attr.Value{
							types.ObjectValueMust(
								serverNameIndicatorTypes,
								map[string]attr.Value{
									"name": types.StringValue("domain.com"),
								},
							),
						},
						),
						"target_pool": types.StringValue("target_pool"),
						"tcp": types.ObjectValueMust(tcpTypes, map[string]attr.Value{
							"idle_timeout": types.StringValue("50s"),
						}),
						"udp": types.ObjectValueMust(udpTypes, map[string]attr.Value{
							"idle_timeout": types.StringValue("50s"),
						}),
					}),
				}),
				Name: types.StringValue("name"),
				Networks: types.ListValueMust(types.ObjectType{AttrTypes: networkTypes}, []attr.Value{
					types.ObjectValueMust(networkTypes, map[string]attr.Value{
						"network_id": types.StringValue("network_id"),
						"role":       types.StringValue(string(loadbalancer.NETWORKROLE_ROLE_LISTENERS_AND_TARGETS)),
					}),
					types.ObjectValueMust(networkTypes, map[string]attr.Value{
						"network_id": types.StringValue("network_id_2"),
						"role":       types.StringValue(string(loadbalancer.NETWORKROLE_ROLE_LISTENERS_AND_TARGETS)),
					}),
				}),
				Options: types.ObjectValueMust(
					optionsTypes,
					map[string]attr.Value{
						"acl": types.SetValueMust(
							types.StringType,
							[]attr.Value{types.StringValue("cidr")}),
						"access_logs":          types.BoolValue(true),
						"ephemeral_address":    types.BoolValue(false),
						"private_network_only": types.BoolValue(false),
						"observability": types.ObjectValueMust(observabilityTypes, map[string]attr.Value{
							"logs": types.ObjectValueMust(observabilityOptionTypes, map[string]attr.Value{
								"credentials_ref": types.StringValue("logs-credentials_ref"),
								"push_url":        types.StringValue("logs-push_url"),
							}),
							"metrics": types.ObjectValueMust(observabilityOptionTypes, map[string]attr.Value{
								"credentials_ref": types.StringValue("metrics-credentials_ref"),
								"push_url":        types.StringValue("metrics-push_url"),
							}),
						}),
					},
				),
				TargetPools: types.ListValueMust(types.ObjectType{AttrTypes: targetPoolTypes}, []attr.Value{
					types.ObjectValueMust(targetPoolTypes, map[string]attr.Value{
						"active_health_check": types.ObjectValueMust(activeHealthCheckTypes, map[string]attr.Value{
							"alt_port":          types.Int32Value(8080),
							"healthy_threshold": types.Int32Value(1),
							"http_health_checks": types.ObjectValueMust(httpHealthChecksTypes, map[string]attr.Value{
								"ok_status": types.SetValueMust(types.StringType, []attr.Value{types.StringValue("200")}),
								"path":      types.StringValue("/health"),
								"tls": types.ObjectValueMust(tlsConfigTypes, map[string]attr.Value{
									"custom_ca":                   types.StringValue("pem-cert"),
									"enabled":                     types.BoolValue(true),
									"skip_certificate_validation": types.BoolValue(false),
								}),
							}),
							"interval":            types.StringValue("2s"),
							"interval_jitter":     types.StringValue("3s"),
							"timeout":             types.StringValue("4s"),
							"unhealthy_threshold": types.Int32Value(5),
						}),
						"name":        types.StringValue("name"),
						"target_port": types.Int32Value(80),
						"targets": types.ListValueMust(types.ObjectType{AttrTypes: targetTypes}, []attr.Value{
							types.ObjectValueMust(targetTypes, map[string]attr.Value{
								"display_name": types.StringValue("display_name"),
								"ip":           types.StringValue("ip"),
							}),
						}),
						"session_persistence": types.ObjectValueMust(sessionPersistenceTypes, map[string]attr.Value{
							"use_source_ip_address": types.BoolValue(true),
						}),
					}),
				}),
			},
			expected: &loadbalancer.UpdateLoadBalancerPayload{
				ExternalAddress: new("external_address"),
				Labels:          new(map[string]string{"env": "prod"}),
				Listeners: []loadbalancer.Listener{
					{
						DisplayName: new("display_name"),
						Port:        new(int32(80)),
						Protocol:    new(loadbalancer.LISTENERPROTOCOL_PROTOCOL_TCP),
						ServerNameIndicators: []loadbalancer.ServerNameIndicator{
							{
								Name: new("domain.com"),
							},
						},
						TargetPool: new("target_pool"),
						Tcp: new(loadbalancer.OptionsTCP{
							IdleTimeout: new("50s"),
						}),
						Udp: new(loadbalancer.OptionsUDP{
							IdleTimeout: new("50s"),
						}),
					},
				},
				Name: new("name"),
				Networks: []loadbalancer.Network{
					{
						NetworkId: new("network_id"),
						Role:      new(loadbalancer.NETWORKROLE_ROLE_LISTENERS_AND_TARGETS),
					},
					{
						NetworkId: new("network_id_2"),
						Role:      new(loadbalancer.NETWORKROLE_ROLE_LISTENERS_AND_TARGETS),
					},
				},
				Options: &loadbalancer.LoadBalancerOptions{
					AccessControl: &loadbalancer.LoadbalancerOptionAccessControl{
						AllowedSourceRanges: []string{"cidr"},
					},
					AccessLogs:         new(true),
					EphemeralAddress:   new(false),
					PrivateNetworkOnly: new(false),
					Observability: &loadbalancer.LoadbalancerOptionObservability{
						Logs: &loadbalancer.LoadbalancerOptionLogs{
							CredentialsRef: new("logs-credentials_ref"),
							PushUrl:        new("logs-push_url"),
						},
						Metrics: &loadbalancer.LoadbalancerOptionMetrics{
							CredentialsRef: new("metrics-credentials_ref"),
							PushUrl:        new("metrics-push_url"),
						},
					},
				},
				TargetPools: []loadbalancer.TargetPool{
					{
						ActiveHealthCheck: &loadbalancer.ActiveHealthCheck{
							AltPort:          new(int32(8080)),
							HealthyThreshold: new(int32(1)),
							HttpHealthChecks: &loadbalancer.HttpHealthChecks{
								OkStatuses: []string{"200"},
								Path:       new("/health"),
								Tls: &loadbalancer.TlsConfig{
									CustomCa:                  new(base64.StdEncoding.EncodeToString([]byte("pem-cert"))),
									Enabled:                   new(true),
									SkipCertificateValidation: new(false),
								},
							},
							Interval:           new("2s"),
							IntervalJitter:     new("3s"),
							Timeout:            new("4s"),
							UnhealthyThreshold: new(int32(5)),
						},
						Name:       new("name"),
						TargetPort: new(int32(80)),
						Targets: []loadbalancer.Target{
							{
								DisplayName: new("display_name"),
								Ip:          new("ip"),
							},
						},
						SessionPersistence: &loadbalancer.SessionPersistence{
							UseSourceIpAddress: new(true),
						},
					},
				},
			},
			isValid: true,
		},
		{
			description: "ephemeral_address_omits_external_address_on_update",
			input: &Model{
				ExternalAddress: types.StringValue("1.2.3.4"),
				Options: types.ObjectValueMust(
					optionsTypes,
					map[string]attr.Value{
						"acl":                  types.SetNull(types.StringType),
						"access_logs":          types.BoolNull(),
						"ephemeral_address":    types.BoolValue(true),
						"private_network_only": types.BoolNull(),
						"observability":        types.ObjectNull(observabilityTypes),
					},
				),
			},
			expected: &loadbalancer.UpdateLoadBalancerPayload{
				ExternalAddress: nil,
				Options: &loadbalancer.LoadBalancerOptions{
					AccessControl:    &loadbalancer.LoadbalancerOptionAccessControl{},
					EphemeralAddress: new(true),
				},
			},
			isValid: true,
		},
		{
			description: "ephemeral_and_private_network_only_fails",
			input: &Model{
				Options: types.ObjectValueMust(
					optionsTypes,
					map[string]attr.Value{
						"acl":                  types.SetNull(types.StringType),
						"access_logs":          types.BoolNull(),
						"ephemeral_address":    types.BoolValue(true),
						"private_network_only": types.BoolValue(true),
						"observability":        types.ObjectNull(observabilityTypes),
					},
				),
			},
			expected: nil,
			isValid:  false,
		},
		{
			description: "service_plan_ok",
			input: &Model{
				PlanId:          types.StringValue("p10"),
				ExternalAddress: types.StringValue("external_address"),
				Listeners: types.ListValueMust(types.ObjectType{AttrTypes: listenerTypes}, []attr.Value{
					types.ObjectValueMust(listenerTypes, map[string]attr.Value{
						"display_name": types.StringValue("display_name"),
						"port":         types.Int32Value(80),
						"protocol":     types.StringValue(string(loadbalancer.LISTENERPROTOCOL_PROTOCOL_TCP)),
						"server_name_indicators": types.ListValueMust(types.ObjectType{AttrTypes: serverNameIndicatorTypes}, []attr.Value{
							types.ObjectValueMust(
								serverNameIndicatorTypes,
								map[string]attr.Value{
									"name": types.StringValue("domain.com"),
								},
							),
						},
						),
						"target_pool": types.StringValue("target_pool"),
						"tcp":         types.ObjectNull(tcpTypes),
						"udp":         types.ObjectNull(udpTypes),
					}),
				}),
				Name: types.StringValue("name"),
				Networks: types.ListValueMust(types.ObjectType{AttrTypes: networkTypes}, []attr.Value{
					types.ObjectValueMust(networkTypes, map[string]attr.Value{
						"network_id": types.StringValue("network_id"),
						"role":       types.StringValue(string(loadbalancer.NETWORKROLE_ROLE_LISTENERS_AND_TARGETS)),
					}),
					types.ObjectValueMust(networkTypes, map[string]attr.Value{
						"network_id": types.StringValue("network_id_2"),
						"role":       types.StringValue(string(loadbalancer.NETWORKROLE_ROLE_LISTENERS_AND_TARGETS)),
					}),
				}),
				Options: types.ObjectValueMust(
					optionsTypes,
					map[string]attr.Value{
						"acl": types.SetValueMust(
							types.StringType,
							[]attr.Value{types.StringValue("cidr")}),
						"access_logs":          types.BoolNull(),
						"ephemeral_address":    types.BoolNull(),
						"private_network_only": types.BoolValue(true),
						"observability": types.ObjectValueMust(observabilityTypes, map[string]attr.Value{
							"logs": types.ObjectValueMust(observabilityOptionTypes, map[string]attr.Value{
								"credentials_ref": types.StringValue("logs-credentials_ref"),
								"push_url":        types.StringValue("logs-push_url"),
							}),
							"metrics": types.ObjectValueMust(observabilityOptionTypes, map[string]attr.Value{
								"credentials_ref": types.StringValue("metrics-credentials_ref"),
								"push_url":        types.StringValue("metrics-push_url"),
							}),
						}),
					},
				),
				TargetPools: types.ListValueMust(types.ObjectType{AttrTypes: targetPoolTypes}, []attr.Value{
					types.ObjectValueMust(targetPoolTypes, map[string]attr.Value{
						"active_health_check": types.ObjectValueMust(activeHealthCheckTypes, map[string]attr.Value{
							"alt_port":            types.Int32Null(),
							"healthy_threshold":   types.Int32Value(1),
							"http_health_checks":  types.ObjectNull(httpHealthChecksTypes),
							"interval":            types.StringValue("2s"),
							"interval_jitter":     types.StringValue("3s"),
							"timeout":             types.StringValue("4s"),
							"unhealthy_threshold": types.Int32Value(5),
						}),
						"name":        types.StringValue("name"),
						"target_port": types.Int32Value(80),
						"targets": types.ListValueMust(types.ObjectType{AttrTypes: targetTypes}, []attr.Value{
							types.ObjectValueMust(targetTypes, map[string]attr.Value{
								"display_name": types.StringValue("display_name"),
								"ip":           types.StringValue("ip"),
							}),
						}),
						"session_persistence": types.ObjectValueMust(sessionPersistenceTypes, map[string]attr.Value{
							"use_source_ip_address": types.BoolValue(true),
						}),
					}),
				}),
			},
			expected: &loadbalancer.UpdateLoadBalancerPayload{
				PlanId:          new("p10"),
				ExternalAddress: nil,
				Listeners: []loadbalancer.Listener{
					{
						DisplayName: new("display_name"),
						Port:        new(int32(80)),
						Protocol:    new(loadbalancer.LISTENERPROTOCOL_PROTOCOL_TCP),
						ServerNameIndicators: []loadbalancer.ServerNameIndicator{
							{
								Name: new("domain.com"),
							},
						},
						TargetPool: new("target_pool"),
					},
				},
				Name: new("name"),
				Networks: []loadbalancer.Network{
					{
						NetworkId: new("network_id"),
						Role:      new(loadbalancer.NETWORKROLE_ROLE_LISTENERS_AND_TARGETS),
					},
					{
						NetworkId: new("network_id_2"),
						Role:      new(loadbalancer.NETWORKROLE_ROLE_LISTENERS_AND_TARGETS),
					},
				},
				Options: &loadbalancer.LoadBalancerOptions{
					AccessControl: &loadbalancer.LoadbalancerOptionAccessControl{
						AllowedSourceRanges: []string{"cidr"},
					},
					PrivateNetworkOnly: new(true),
					Observability: &loadbalancer.LoadbalancerOptionObservability{
						Logs: &loadbalancer.LoadbalancerOptionLogs{
							CredentialsRef: new("logs-credentials_ref"),
							PushUrl:        new("logs-push_url"),
						},
						Metrics: &loadbalancer.LoadbalancerOptionMetrics{
							CredentialsRef: new("metrics-credentials_ref"),
							PushUrl:        new("metrics-push_url"),
						},
					},
				},
				TargetPools: []loadbalancer.TargetPool{
					{
						ActiveHealthCheck: &loadbalancer.ActiveHealthCheck{
							HealthyThreshold:   new(int32(1)),
							Interval:           new("2s"),
							IntervalJitter:     new("3s"),
							Timeout:            new("4s"),
							UnhealthyThreshold: new(int32(5)),
						},
						Name:       new("name"),
						TargetPort: new(int32(80)),
						Targets: []loadbalancer.Target{
							{
								DisplayName: new("display_name"),
								Ip:          new("ip"),
							},
						},
						SessionPersistence: &loadbalancer.SessionPersistence{
							UseSourceIpAddress: new(true),
						},
					},
				},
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
			output, err := toUpdatePayload(context.Background(), tt.input)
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

func Test_mapSessionPersistence(t *testing.T) {
	tests := []struct {
		name                   string
		sessionPersistenceResp *loadbalancer.SessionPersistence
		wantTp                 map[string]attr.Value
		wantErr                bool
	}{
		{
			name:                   "session persistence is nil",
			sessionPersistenceResp: nil,
			wantTp: map[string]attr.Value{
				"session_persistence": types.ObjectValueMust(sessionPersistenceTypes,
					map[string]attr.Value{
						"use_source_ip_address": types.BoolValue(false),
					},
				),
			},
		},
		{
			name: "use source ip address is false",
			sessionPersistenceResp: &loadbalancer.SessionPersistence{
				UseSourceIpAddress: new(false),
			},
			wantTp: map[string]attr.Value{
				"session_persistence": types.ObjectValueMust(sessionPersistenceTypes,
					map[string]attr.Value{
						"use_source_ip_address": types.BoolValue(false),
					},
				),
			},
		},
		{
			name: "use source ip address is true",
			sessionPersistenceResp: &loadbalancer.SessionPersistence{
				UseSourceIpAddress: new(true),
			},
			wantTp: map[string]attr.Value{
				"session_persistence": types.ObjectValueMust(sessionPersistenceTypes,
					map[string]attr.Value{
						"use_source_ip_address": types.BoolValue(true),
					},
				),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resultTp := map[string]attr.Value{}

			gotErr := mapSessionPersistence(tt.sessionPersistenceResp, resultTp)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("mapSessionPersistence() failed: %v", gotErr)
				}
				return
			}

			if tt.wantErr {
				t.Fatal("mapSessionPersistence() succeeded unexpectedly")
			}

			if diff := cmp.Diff(tt.wantTp, resultTp); diff != "" {
				t.Fatalf("Data does not match: %s", diff)
			}
		})
	}
}
