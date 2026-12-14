package objectstorage

import (
	"fmt"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/types"
	objectstorage "github.com/stackitcloud/stackit-sdk-go/services/objectstorage/v2api"
)

func TestMapDatasourceFields(t *testing.T) {
	now := time.Now()

	const testRegion = "eu01"

	id := fmt.Sprintf("%s,%s,%s", "pid", testRegion, "cgid,cid")

	tests := []struct {
		description string
		input       *objectstorage.AccessKey
		expected    DataSourceModel
		isValid     bool
	}{
		{
			description: "default_values",
			input: &objectstorage.AccessKey{
				Expires: *objectstorage.NewNullableString(new(now.Format(time.RFC3339))),
			},
			expected: DataSourceModel{
				Id:                  types.StringValue(id),
				ProjectId:           types.StringValue("pid"),
				CredentialsGroupId:  types.StringValue("cgid"),
				CredentialId:        types.StringValue("cid"),
				Name:                types.StringValue(""),
				ExpirationTimestamp: types.StringValue(now.Format(time.RFC3339)),
				Region:              types.StringValue("eu01"),
			},
			isValid: true,
		},
		{
			description: "simple_values",
			input: &objectstorage.AccessKey{
				DisplayName: "name",
				Expires:     *objectstorage.NewNullableString(new(now.Format(time.RFC3339))),
			},
			expected: DataSourceModel{
				Id:                  types.StringValue(id),
				ProjectId:           types.StringValue("pid"),
				CredentialsGroupId:  types.StringValue("cgid"),
				CredentialId:        types.StringValue("cid"),
				Name:                types.StringValue("name"),
				ExpirationTimestamp: types.StringValue(now.Format(time.RFC3339)),
				Region:              types.StringValue("eu01"),
			},
			isValid: true,
		},
		{
			description: "empty_strings",
			input: &objectstorage.AccessKey{
				DisplayName: "",
				Expires:     *objectstorage.NewNullableString(new(now.Format(time.RFC3339))),
			},
			expected: DataSourceModel{
				Id:                  types.StringValue(id),
				ProjectId:           types.StringValue("pid"),
				CredentialsGroupId:  types.StringValue("cgid"),
				CredentialId:        types.StringValue("cid"),
				Name:                types.StringValue(""),
				ExpirationTimestamp: types.StringValue(now.Format(time.RFC3339)),
				Region:              types.StringValue("eu01"),
			},
			isValid: true,
		},
		{
			description: "expiration_timestamp_with_fractional_seconds",
			input: &objectstorage.AccessKey{
				Expires: *objectstorage.NewNullableString(new(now.Format(time.RFC3339))),
			},
			expected: DataSourceModel{
				Id:                  types.StringValue(id),
				ProjectId:           types.StringValue("pid"),
				CredentialsGroupId:  types.StringValue("cgid"),
				CredentialId:        types.StringValue("cid"),
				Name:                types.StringValue(""),
				ExpirationTimestamp: types.StringValue(now.Format(time.RFC3339)),
				Region:              types.StringValue("eu01"),
			},
			isValid: true,
		},
		{
			description: "nil_response",
			input:       nil,
			expected:    DataSourceModel{},
			isValid:     false,
		},
		{
			description: "bad_time",
			input: &objectstorage.AccessKey{
				Expires: *objectstorage.NewNullableString(new("foo-bar")),
			},
			expected: DataSourceModel{},
			isValid:  false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			model := &DataSourceModel{
				ProjectId:          tt.expected.ProjectId,
				CredentialsGroupId: tt.expected.CredentialsGroupId,
				CredentialId:       tt.expected.CredentialId,
			}

			err := mapDataSourceFields(tt.input, model, "eu01")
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
