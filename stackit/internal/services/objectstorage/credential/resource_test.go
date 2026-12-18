package objectstorage

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stackitcloud/stackit-sdk-go/core/config"
	objectstorage "github.com/stackitcloud/stackit-sdk-go/services/objectstorage/v2api"
)

func TestMapFields(t *testing.T) {
	now := time.Now()

	const testRegion = "eu01"

	id := fmt.Sprintf("%s,%s,%s", "pid", testRegion, "cgid,cid")

	tests := []struct {
		description string
		input       *objectstorage.CreateAccessKeyResponse
		expected    Model
		isValid     bool
	}{
		{
			description: "default_values",
			input:       &objectstorage.CreateAccessKeyResponse{},
			expected: Model{
				Id:                  types.StringValue(id),
				ProjectId:           types.StringValue("pid"),
				CredentialsGroupId:  types.StringValue("cgid"),
				CredentialId:        types.StringValue("cid"),
				Name:                types.StringValue(""),
				AccessKey:           types.StringValue(""),
				SecretAccessKey:     types.StringValue(""),
				ExpirationTimestamp: types.StringNull(),
				Region:              types.StringValue("eu01"),
				RotateWhenChanged:   types.MapNull(types.StringType),
			},
			isValid: true,
		},
		{
			description: "simple_values",
			input: &objectstorage.CreateAccessKeyResponse{
				AccessKey:       "key",
				DisplayName:     "name",
				Expires:         *objectstorage.NewNullableString(new(now.Format(time.RFC3339))),
				SecretAccessKey: "secret-key",
			},
			expected: Model{
				Id:                  types.StringValue(id),
				ProjectId:           types.StringValue("pid"),
				CredentialsGroupId:  types.StringValue("cgid"),
				CredentialId:        types.StringValue("cid"),
				Name:                types.StringValue("name"),
				AccessKey:           types.StringValue("key"),
				SecretAccessKey:     types.StringValue("secret-key"),
				ExpirationTimestamp: types.StringValue(now.Format(time.RFC3339)),
				Region:              types.StringValue("eu01"),
				RotateWhenChanged:   types.MapNull(types.StringType),
			},
			isValid: true,
		},
		{
			description: "empty_strings",
			input: &objectstorage.CreateAccessKeyResponse{
				AccessKey:       "",
				DisplayName:     "",
				SecretAccessKey: "",
			},
			expected: Model{
				Id:                  types.StringValue(id),
				ProjectId:           types.StringValue("pid"),
				CredentialsGroupId:  types.StringValue("cgid"),
				CredentialId:        types.StringValue("cid"),
				Name:                types.StringValue(""),
				AccessKey:           types.StringValue(""),
				SecretAccessKey:     types.StringValue(""),
				ExpirationTimestamp: types.StringNull(),
				Region:              types.StringValue("eu01"),
				RotateWhenChanged:   types.MapNull(types.StringType),
			},
			isValid: true,
		},
		{
			description: "expiration_timestamp_with_fractional_seconds",
			input: &objectstorage.CreateAccessKeyResponse{
				Expires: *objectstorage.NewNullableString(new(now.Format(time.RFC3339Nano))),
			},
			expected: Model{
				Id:                  types.StringValue(id),
				ProjectId:           types.StringValue("pid"),
				CredentialsGroupId:  types.StringValue("cgid"),
				CredentialId:        types.StringValue("cid"),
				Name:                types.StringValue(""),
				AccessKey:           types.StringValue(""),
				SecretAccessKey:     types.StringValue(""),
				ExpirationTimestamp: types.StringValue(now.Format(time.RFC3339)),
				Region:              types.StringValue("eu01"),
				RotateWhenChanged:   types.MapNull(types.StringType),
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
			description: "bad_time",
			input: &objectstorage.CreateAccessKeyResponse{
				Expires: *objectstorage.NewNullableString(new("foo-bar")),
			},
			expected: Model{},
			isValid:  false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			model := &Model{
				ProjectId:          tt.expected.ProjectId,
				CredentialsGroupId: tt.expected.CredentialsGroupId,
				CredentialId:       tt.expected.CredentialId,
				RotateWhenChanged:  types.MapNull(types.StringType),
			}

			err := mapFields(tt.input, model, "eu01")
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

func TestReadCredentials(t *testing.T) {
	now := time.Now()

	const testRegion = "eu01"

	id := fmt.Sprintf("%s,%s,%s", "pid", testRegion, "cgid,cid")
	tests := []struct {
		description         string
		mockedResp          *objectstorage.ListAccessKeysResponse
		expectedModel       Model
		expectedFound       bool
		getCredentialsFails bool
		isValid             bool
	}{
		{
			description: "default_values",
			mockedResp: &objectstorage.ListAccessKeysResponse{
				AccessKeys: []objectstorage.AccessKey{
					{
						KeyId: "foo-cid",
					},
					{
						KeyId: "bar-cid",
					},
					{
						KeyId:   "cid",
						Expires: *objectstorage.NewNullableString(new(now.Format(time.RFC3339Nano))),
					},
				},
			},
			expectedModel: Model{
				Id:                  types.StringValue(id),
				ProjectId:           types.StringValue("pid"),
				CredentialsGroupId:  types.StringValue("cgid"),
				CredentialId:        types.StringValue("cid"),
				Name:                types.StringValue(""),
				AccessKey:           types.StringNull(),
				SecretAccessKey:     types.StringNull(),
				ExpirationTimestamp: types.StringValue(now.Format(time.RFC3339)),
				Region:              types.StringValue("eu01"),
				RotateWhenChanged:   types.MapNull(types.StringType),
			},
			expectedFound:       true,
			getCredentialsFails: false,
			isValid:             true,
		},
		{
			description: "simple_values",
			mockedResp: &objectstorage.ListAccessKeysResponse{
				AccessKeys: []objectstorage.AccessKey{
					{
						KeyId:       "foo-cid",
						DisplayName: "foo-name",
						Expires:     *objectstorage.NewNullableString(new(now.Add(time.Hour).Format(time.RFC3339Nano))),
					},
					{
						KeyId:       "bar-cid",
						DisplayName: "bar-name",
						Expires:     *objectstorage.NewNullableString(new(now.Add(time.Minute).Format(time.RFC3339Nano))),
					},
					{
						KeyId:       "cid",
						DisplayName: "name",
						Expires:     *objectstorage.NewNullableString(new(now.Format(time.RFC3339Nano))),
					},
				},
			},
			expectedModel: Model{
				Id:                  types.StringValue(id),
				ProjectId:           types.StringValue("pid"),
				CredentialsGroupId:  types.StringValue("cgid"),
				CredentialId:        types.StringValue("cid"),
				Name:                types.StringValue("name"),
				AccessKey:           types.StringNull(),
				SecretAccessKey:     types.StringNull(),
				ExpirationTimestamp: types.StringValue(now.Format(time.RFC3339)),
				Region:              types.StringValue("eu01"),
				RotateWhenChanged:   types.MapNull(types.StringType),
			},
			expectedFound:       true,
			getCredentialsFails: false,
			isValid:             true,
		},
		{
			description: "expiration_timestamp_with_fractional_seconds",
			mockedResp: &objectstorage.ListAccessKeysResponse{
				AccessKeys: []objectstorage.AccessKey{
					{
						KeyId:       "foo-cid",
						DisplayName: "foo-name",
						Expires:     *objectstorage.NewNullableString(new(now.Add(time.Hour).Format(time.RFC3339Nano))),
					},
					{
						KeyId:       "bar-cid",
						DisplayName: "bar-name",
						Expires:     *objectstorage.NewNullableString(new(now.Add(time.Minute).Format(time.RFC3339Nano))),
					},
					{
						KeyId:       "cid",
						DisplayName: "name",
						Expires:     *objectstorage.NewNullableString(new(now.Format(time.RFC3339Nano))),
					},
				},
			},
			expectedModel: Model{
				Id:                  types.StringValue(id),
				ProjectId:           types.StringValue("pid"),
				CredentialsGroupId:  types.StringValue("cgid"),
				CredentialId:        types.StringValue("cid"),
				Name:                types.StringValue("name"),
				AccessKey:           types.StringNull(),
				SecretAccessKey:     types.StringNull(),
				ExpirationTimestamp: types.StringValue(now.Format(time.RFC3339)),
				Region:              types.StringValue("eu01"),
				RotateWhenChanged:   types.MapNull(types.StringType),
			},
			expectedFound:       true,
			getCredentialsFails: false,
			isValid:             true,
		},
		{
			description: "empty_credentials",
			mockedResp: &objectstorage.ListAccessKeysResponse{
				AccessKeys: []objectstorage.AccessKey{},
			},
			expectedModel: Model{
				Region:            types.StringValue("eu01"),
				RotateWhenChanged: types.MapNull(types.StringType),
			},
			expectedFound:       false,
			getCredentialsFails: false,
			isValid:             true,
		},
		{
			description:         "nil_response",
			mockedResp:          nil,
			expectedModel:       Model{},
			expectedFound:       false,
			getCredentialsFails: false,
			isValid:             false,
		},
		{
			description: "non_matching_credential",
			mockedResp: &objectstorage.ListAccessKeysResponse{
				AccessKeys: []objectstorage.AccessKey{
					{
						KeyId:       "foo-cid",
						DisplayName: "foo-name",
						Expires:     *objectstorage.NewNullableString(new(now.Add(time.Hour).Format(time.RFC3339Nano))),
					},
					{
						KeyId:       "bar-cid",
						DisplayName: "bar-name",
						Expires:     *objectstorage.NewNullableString(new(now.Add(time.Minute).Format(time.RFC3339Nano))),
					},
				},
			},
			expectedModel: Model{
				Region:            types.StringValue("eu01"),
				RotateWhenChanged: types.MapNull(types.StringType),
			},
			expectedFound:       false,
			getCredentialsFails: false,
			isValid:             true,
		},
		{
			description: "error_response",
			mockedResp: &objectstorage.ListAccessKeysResponse{
				AccessKeys: []objectstorage.AccessKey{
					{
						KeyId:       "cid",
						DisplayName: "name",
						Expires:     *objectstorage.NewNullableString(new(now.Format(time.RFC3339Nano))),
					},
				},
			},
			expectedModel:       Model{},
			expectedFound:       false,
			getCredentialsFails: true,
			isValid:             false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			mockedRespBytes, err := json.Marshal(tt.mockedResp)
			if err != nil {
				t.Fatalf("Failed to marshal mocked response: %v", err)
			}

			handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")

				if tt.getCredentialsFails {
					w.WriteHeader(http.StatusBadGateway)
					w.Header().Set("Content-Type", "application/json")

					_, err := w.Write([]byte("{\"message\": \"Something bad happened\""))
					if err != nil {
						t.Errorf("Failed to write bad response: %v", err)
					}

					return
				}

				_, err := w.Write(mockedRespBytes)
				if err != nil {
					t.Errorf("Failed to write response: %v", err)
				}
			})

			mockedServer := httptest.NewServer(handler)
			defer mockedServer.Close()

			client, err := objectstorage.NewAPIClient(
				config.WithEndpoint(mockedServer.URL),
				config.WithoutAuthentication(),
			)
			if err != nil {
				t.Fatalf("Failed to initialize client: %v", err)
			}

			model := &Model{
				ProjectId:          tt.expectedModel.ProjectId,
				CredentialsGroupId: tt.expectedModel.CredentialsGroupId,
				CredentialId:       tt.expectedModel.CredentialId,
				RotateWhenChanged:  types.MapNull(types.StringType),
			}

			found, err := readCredentials(context.Background(), model, "eu01", client.DefaultAPI)
			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}

			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}

			if tt.isValid {
				diff := cmp.Diff(model, &tt.expectedModel)
				if diff != "" {
					t.Fatalf("Data does not match: %s", diff)
				}

				if found != tt.expectedFound {
					t.Fatalf("Found does not match: %v", found)
				}
			}
		})
	}
}
