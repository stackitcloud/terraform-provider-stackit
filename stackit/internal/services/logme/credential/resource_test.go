package logme

import (
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/types"
	logmeSdk "github.com/stackitcloud/stackit-sdk-go/services/logme/v2api"
)

const testRegion = "eu02"

func TestMapFields(t *testing.T) {
	tests := []struct {
		description string
		input       *logmeSdk.CredentialsResponse
		expected    Model
		isValid     bool
	}{
		{
			description: "default_values",
			input: &logmeSdk.CredentialsResponse{
				Id:  "cid",
				Raw: &logmeSdk.RawCredentials{},
			},
			expected: Model{
				Id:           types.StringValue(fmt.Sprintf("pid,%s,iid,cid", testRegion)),
				CredentialId: types.StringValue("cid"),
				InstanceId:   types.StringValue("iid"),
				ProjectId:    types.StringValue("pid"),
				Host:         types.StringValue(""),
				Password:     types.StringValue(""),
				Port:         types.Int32Null(),
				Uri:          types.StringNull(),
				Username:     types.StringValue(""),
				Region:       types.StringValue(testRegion),
			},
			isValid: true,
		},
		{
			description: "simple_values",
			input: &logmeSdk.CredentialsResponse{
				Id: "cid",
				Raw: &logmeSdk.RawCredentials{
					Credentials: logmeSdk.Credentials{
						Host:     "host",
						Password: "password",
						Port:     new(int32(1234)),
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
				Password:     types.StringValue("password"),
				Port:         types.Int32Value(1234),
				Uri:          types.StringValue("uri"),
				Username:     types.StringValue("username"),
				Region:       types.StringValue(testRegion),
			},
			isValid: true,
		},
		{
			description: "null_fields_and_int_conversions",
			input: &logmeSdk.CredentialsResponse{
				Id: "cid",
				Raw: &logmeSdk.RawCredentials{
					Credentials: logmeSdk.Credentials{
						Host:     "",
						Password: "",
						Port:     new(int32(2123456789)),
						Uri:      nil,
						Username: "",
					},
				},
			},
			expected: Model{
				Id:           types.StringValue(fmt.Sprintf("pid,%s,iid,cid", testRegion)),
				CredentialId: types.StringValue("cid"),
				InstanceId:   types.StringValue("iid"),
				ProjectId:    types.StringValue("pid"),
				Host:         types.StringValue(""),
				Password:     types.StringValue(""),
				Port:         types.Int32Value(2123456789),
				Uri:          types.StringNull(),
				Username:     types.StringValue(""),
				Region:       types.StringValue(testRegion),
			},
			isValid: true,
		},
		{
			description: "nil_response",
			input:       nil,
			expected:    Model{},
			isValid:     false,
		},
		{
			description: "no_resource_id",
			input:       &logmeSdk.CredentialsResponse{},
			expected:    Model{},
			isValid:     false,
		},
		{
			description: "nil_raw_credential",
			input: &logmeSdk.CredentialsResponse{
				Id: "cid",
			},
			expected: Model{},
			isValid:  false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			model := &Model{
				ProjectId:  tt.expected.ProjectId,
				InstanceId: tt.expected.InstanceId,
			}

			err := mapFields(tt.input, model, testRegion)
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
