package opensearch

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	opensearch "github.com/stackitcloud/stackit-sdk-go/services/opensearch/v2api"
)

const testRegion = "eu02"

func TestMapFields(t *testing.T) {
	tests := []struct {
		description string
		state       Model
		input       *opensearch.CredentialsResponse
		expected    Model
		isValid     bool
	}{
		{
			description: "default_values",
			state: Model{
				InstanceId:        types.StringValue("iid"),
				ProjectId:         types.StringValue("pid"),
				RotateWhenChanged: types.MapNull(types.StringType),
			},
			input: &opensearch.CredentialsResponse{
				Id:  "cid",
				Raw: &opensearch.RawCredentials{},
			},
			expected: Model{
				Id:                types.StringValue(fmt.Sprintf("pid,%s,iid,cid", testRegion)),
				CredentialId:      types.StringValue("cid"),
				InstanceId:        types.StringValue("iid"),
				ProjectId:         types.StringValue("pid"),
				Host:              types.StringValue(""),
				Hosts:             types.ListNull(types.StringType),
				Password:          types.StringValue(""),
				Port:              types.Int32Null(),
				Scheme:            types.StringNull(),
				Uri:               types.StringNull(),
				Username:          types.StringValue(""),
				RotateWhenChanged: types.MapNull(types.StringType),
				Region:            types.StringValue(testRegion),
			},
			isValid: true,
		},
		{
			description: "simple_values",
			state: Model{
				InstanceId:        types.StringValue("iid"),
				ProjectId:         types.StringValue("pid"),
				RotateWhenChanged: types.MapNull(types.StringType),
			},
			input: &opensearch.CredentialsResponse{
				Id: "cid",
				Raw: &opensearch.RawCredentials{
					Credentials: opensearch.Credentials{
						Host: "host",
						Hosts: []string{
							"host_1",
							"",
						},
						Password: "password",
						Port:     new(int32(1234)),
						Scheme:   new("scheme"),
						Uri:      new("uri"),
						Username: "username",
					},
				},
			},
			expected: Model{
				Id:           types.StringValue(fmt.Sprintf("pid,%s,iid,cid", testRegion)),
				CredentialId: types.StringValue("cid"),
				InstanceId:   types.StringValue("iid"),
				ProjectId:    types.StringValue("pid"),
				Host:         types.StringValue("host"),
				Hosts: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("host_1"),
					types.StringValue(""),
				}),
				Password:          types.StringValue("password"),
				Port:              types.Int32Value(1234),
				Scheme:            types.StringValue("scheme"),
				Uri:               types.StringValue("uri"),
				Username:          types.StringValue("username"),
				RotateWhenChanged: types.MapNull(types.StringType),
				Region:            types.StringValue(testRegion),
			},
			isValid: true,
		},
		{
			description: "hosts_unordered",
			state: Model{
				InstanceId: types.StringValue("iid"),
				ProjectId:  types.StringValue("pid"),
				Hosts: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("host_2"),
					types.StringValue(""),
					types.StringValue("host_1"),
				}),
				RotateWhenChanged: types.MapNull(types.StringType),
			},
			input: &opensearch.CredentialsResponse{
				Id: "cid",
				Raw: &opensearch.RawCredentials{
					Credentials: opensearch.Credentials{
						Host: "host",
						Hosts: []string{
							"",
							"host_1",
							"host_2",
						},
						Password: "password",
						Port:     new(int32(1234)),
						Scheme:   new("scheme"),
						Uri:      new("uri"),
						Username: "username",
					},
				},
			},
			expected: Model{
				Id:           types.StringValue(fmt.Sprintf("pid,%s,iid,cid", testRegion)),
				CredentialId: types.StringValue("cid"),
				InstanceId:   types.StringValue("iid"),
				ProjectId:    types.StringValue("pid"),
				Host:         types.StringValue("host"),
				Hosts: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("host_2"),
					types.StringValue(""),
					types.StringValue("host_1"),
				}),
				Password:          types.StringValue("password"),
				Port:              types.Int32Value(1234),
				Scheme:            types.StringValue("scheme"),
				Uri:               types.StringValue("uri"),
				Username:          types.StringValue("username"),
				RotateWhenChanged: types.MapNull(types.StringType),
				Region:            types.StringValue(testRegion),
			},
			isValid: true,
		},
		{
			description: "null_fields_and_int_conversions",
			state: Model{
				InstanceId:        types.StringValue("iid"),
				ProjectId:         types.StringValue("pid"),
				RotateWhenChanged: types.MapNull(types.StringType),
			},
			input: &opensearch.CredentialsResponse{
				Id: "cid",
				Raw: &opensearch.RawCredentials{
					Credentials: opensearch.Credentials{
						Host:     "",
						Hosts:    []string{},
						Password: "",
						Port:     new(int32(2123456789)),
						Scheme:   nil,
						Uri:      nil,
						Username: "",
					},
				},
			},
			expected: Model{
				Id:                types.StringValue(fmt.Sprintf("pid,%s,iid,cid", testRegion)),
				CredentialId:      types.StringValue("cid"),
				InstanceId:        types.StringValue("iid"),
				ProjectId:         types.StringValue("pid"),
				Host:              types.StringValue(""),
				Hosts:             types.ListValueMust(types.StringType, []attr.Value{}),
				Password:          types.StringValue(""),
				Port:              types.Int32Value(2123456789),
				Scheme:            types.StringNull(),
				Uri:               types.StringNull(),
				Username:          types.StringValue(""),
				RotateWhenChanged: types.MapNull(types.StringType),
				Region:            types.StringValue(testRegion),
			},
			isValid: true,
		},
		{
			description: "nil_response",
			state: Model{
				InstanceId:        types.StringValue("iid"),
				ProjectId:         types.StringValue("pid"),
				RotateWhenChanged: types.MapNull(types.StringType),
			},
			input:    nil,
			expected: Model{},
			isValid:  false,
		},
		{
			description: "no_resource_id",
			state: Model{
				InstanceId:        types.StringValue("iid"),
				ProjectId:         types.StringValue("pid"),
				RotateWhenChanged: types.MapNull(types.StringType),
			},
			input:    &opensearch.CredentialsResponse{},
			expected: Model{},
			isValid:  false,
		},
		{
			description: "nil_raw_credential",
			state: Model{
				InstanceId:        types.StringValue("iid"),
				ProjectId:         types.StringValue("pid"),
				RotateWhenChanged: types.MapNull(types.StringType),
			},
			input: &opensearch.CredentialsResponse{
				Id: "cid",
			},
			expected: Model{},
			isValid:  false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := mapFields(context.Background(), tt.input, &tt.state, testRegion)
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
