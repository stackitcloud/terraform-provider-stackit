package valkey

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	valkey "github.com/stackitcloud/stackit-sdk-go/services/valkey/v2api"
)

func TestMapDataSourceFields(t *testing.T) {
	const testRegion = "eu01"

	tests := []struct {
		description string
		state       DataSourceModel
		input       *valkey.CredentialsResponse
		expected    DataSourceModel
		isValid     bool
	}{
		{
			description: "default_values",
			state: DataSourceModel{
				InstanceId: types.StringValue("iid"),
				ProjectId:  types.StringValue("pid"),
			},
			input: &valkey.CredentialsResponse{
				Id:  "cid",
				Raw: &valkey.RawCredentials{},
			},
			expected: DataSourceModel{
				Id:               types.StringValue(fmt.Sprintf("pid,%s,iid,cid", testRegion)),
				CredentialId:     types.StringValue("cid"),
				InstanceId:       types.StringValue("iid"),
				ProjectId:        types.StringValue("pid"),
				Region:           types.StringValue(testRegion),
				Host:             types.StringValue(""),
				Hosts:            types.ListNull(types.StringType),
				LoadBalancedHost: types.StringNull(),
				Password:         types.StringValue(""),
				Port:             types.Int32Null(),
				Uri:              types.StringNull(),
				Username:         types.StringValue(""),
			},
			isValid: true,
		},
		{
			description: "simple_values",
			state: DataSourceModel{
				InstanceId: types.StringValue("iid"),
				ProjectId:  types.StringValue("pid"),
			},
			input: &valkey.CredentialsResponse{
				Id: "cid",
				Raw: &valkey.RawCredentials{
					Credentials: valkey.Credentials{
						Host: "host",
						Hosts: []string{
							"host_1",
							"",
						},
						LoadBalancedHost: new("load_balanced_host"),
						Password:         "password",
						Port:             new(int32(1234)),
						Uri:              new("uri"),
						Username:         "username",
					},
				},
			},
			expected: DataSourceModel{
				Id:           types.StringValue(fmt.Sprintf("pid,%s,iid,cid", testRegion)),
				CredentialId: types.StringValue("cid"),
				InstanceId:   types.StringValue("iid"),
				ProjectId:    types.StringValue("pid"),
				Region:       types.StringValue(testRegion),
				Host:         types.StringValue("host"),
				Hosts: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("host_1"),
					types.StringValue(""),
				}),
				LoadBalancedHost: types.StringValue("load_balanced_host"),
				Password:         types.StringValue("password"),
				Port:             types.Int32Value(1234),
				Uri:              types.StringValue("uri"),
				Username:         types.StringValue("username"),
			},
			isValid: true,
		},
		{
			description: "hosts_unordered",
			state: DataSourceModel{
				InstanceId: types.StringValue("iid"),
				ProjectId:  types.StringValue("pid"),
				Hosts: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("host_2"),
					types.StringValue(""),
					types.StringValue("host_1"),
				}),
			},
			input: &valkey.CredentialsResponse{
				Id: "cid",
				Raw: &valkey.RawCredentials{
					Credentials: valkey.Credentials{
						Host: "host",
						Hosts: []string{
							"",
							"host_1",
							"host_2",
						},
						LoadBalancedHost: new("load_balanced_host"),
						Password:         "password",
						Port:             new(int32(1234)),
						Uri:              new("uri"),
						Username:         "username",
					},
				},
			},
			expected: DataSourceModel{
				Id:           types.StringValue(fmt.Sprintf("pid,%s,iid,cid", testRegion)),
				CredentialId: types.StringValue("cid"),
				InstanceId:   types.StringValue("iid"),
				ProjectId:    types.StringValue("pid"),
				Region:       types.StringValue(testRegion),
				Host:         types.StringValue("host"),
				Hosts: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("host_2"),
					types.StringValue(""),
					types.StringValue("host_1"),
				}),
				LoadBalancedHost: types.StringValue("load_balanced_host"),
				Password:         types.StringValue("password"),
				Port:             types.Int32Value(1234),
				Uri:              types.StringValue("uri"),
				Username:         types.StringValue("username"),
			},
			isValid: true,
		},
		{
			description: "null_fields_and_int_conversions",
			state: DataSourceModel{
				InstanceId: types.StringValue("iid"),
				ProjectId:  types.StringValue("pid"),
			},
			input: &valkey.CredentialsResponse{
				Id: "cid",
				Raw: &valkey.RawCredentials{
					Credentials: valkey.Credentials{
						Host:             "",
						Hosts:            []string{},
						LoadBalancedHost: nil,
						Password:         "",
						Port:             new(int32(2123456789)),
						Uri:              nil,
						Username:         "",
					},
				},
			},
			expected: DataSourceModel{
				Id:               types.StringValue(fmt.Sprintf("pid,%s,iid,cid", testRegion)),
				CredentialId:     types.StringValue("cid"),
				InstanceId:       types.StringValue("iid"),
				ProjectId:        types.StringValue("pid"),
				Region:           types.StringValue(testRegion),
				Host:             types.StringValue(""),
				Hosts:            types.ListValueMust(types.StringType, []attr.Value{}),
				LoadBalancedHost: types.StringNull(),
				Password:         types.StringValue(""),
				Port:             types.Int32Value(2123456789),
				Uri:              types.StringNull(),
				Username:         types.StringValue(""),
			},
			isValid: true,
		},
		{
			description: "nil_response",
			state: DataSourceModel{
				InstanceId: types.StringValue("iid"),
				ProjectId:  types.StringValue("pid"),
			},
			input:    nil,
			expected: DataSourceModel{},
			isValid:  false,
		},
		{
			description: "no_resource_id",
			state: DataSourceModel{
				InstanceId: types.StringValue("iid"),
				ProjectId:  types.StringValue("pid"),
			},
			input:    &valkey.CredentialsResponse{},
			expected: DataSourceModel{},
			isValid:  false,
		},
		{
			description: "nil_raw_credential",
			state: DataSourceModel{
				InstanceId: types.StringValue("iid"),
				ProjectId:  types.StringValue("pid"),
			},
			input: &valkey.CredentialsResponse{
				Id: "cid",
			},
			expected: DataSourceModel{},
			isValid:  false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := mapDataSourceFields(context.Background(), tt.input, &tt.state, testRegion)
			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}

			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}

			if tt.isValid {
				diff := cmp.Diff(tt.state, tt.expected)
				if diff != "" {
					t.Fatalf("Data does not match: %s", diff)
				}
			}
		})
	}
}
