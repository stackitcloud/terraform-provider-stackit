package secretsmanager

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/gorilla/mux"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stackitcloud/stackit-sdk-go/core/config"
	secretsmanager "github.com/stackitcloud/stackit-sdk-go/services/secretsmanager/v1api"
)

func TestMapFields(t *testing.T) {
	tests := []struct {
		description     string
		input           *secretsmanager.Instance
		ListACLResponse *secretsmanager.ListACLsResponse
		expected        Model
		isValid         bool
	}{
		{
			description:     "default_values",
			input:           &secretsmanager.Instance{},
			ListACLResponse: &secretsmanager.ListACLsResponse{},
			expected: Model{
				Id:         types.StringValue("pid,iid"),
				InstanceId: types.StringValue("iid"),
				ProjectId:  types.StringValue("pid"),
				Name:       types.StringValue(""),
				ACLs:       types.SetNull(types.StringType),
			},
			isValid: true,
		},
		{
			description: "simple_values",
			input: &secretsmanager.Instance{
				Name: "name",
			},
			ListACLResponse: &secretsmanager.ListACLsResponse{
				Acls: []secretsmanager.ACL{
					{
						Cidr: "cidr-1",
						Id:   "id-cidr-1",
					},
					{
						Cidr: "cidr-2",
						Id:   "id-cidr-2",
					},
					{
						Cidr: "cidr-3",
						Id:   "id-cidr-3",
					},
				},
			},
			expected: Model{
				Id:         types.StringValue("pid,iid"),
				InstanceId: types.StringValue("iid"),
				ProjectId:  types.StringValue("pid"),
				Name:       types.StringValue("name"),
				ACLs: types.SetValueMust(types.StringType, []attr.Value{
					types.StringValue("cidr-1"),
					types.StringValue("cidr-2"),
					types.StringValue("cidr-3"),
				}),
			},
			isValid: true,
		},
		{
			description:     "nil_response",
			input:           nil,
			ListACLResponse: &secretsmanager.ListACLsResponse{},
			expected:        Model{},
			isValid:         false,
		},
		{
			description:     "nil_acli_list",
			input:           &secretsmanager.Instance{},
			ListACLResponse: nil,
			expected:        Model{},
			isValid:         false,
		},
		{
			description:     "no_resource_id",
			input:           &secretsmanager.Instance{},
			ListACLResponse: &secretsmanager.ListACLsResponse{},
			expected:        Model{},
			isValid:         false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			state := &Model{
				ProjectId:  tt.expected.ProjectId,
				InstanceId: tt.expected.InstanceId,
			}

			err := mapFields(tt.input, tt.ListACLResponse, state)
			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}

			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}

			if tt.isValid {
				diff := cmp.Diff(state, &tt.expected)
				if diff != "" {
					t.Fatalf("Data does not match: %s", diff)
				}
			}
		})
	}
}

func TestToCreatePayload(t *testing.T) {
	tests := []struct {
		description string
		input       *Model
		expected    *secretsmanager.CreateInstancePayload
		isValid     bool
	}{
		{
			description: "default_values",
			input:       &Model{},
			expected:    &secretsmanager.CreateInstancePayload{},
			isValid:     true,
		},
		{
			description: "simple_values",
			input: &Model{
				Name: types.StringValue("name"),
			},
			expected: &secretsmanager.CreateInstancePayload{
				Name: "name",
			},
			isValid: true,
		},
		{
			description: "with_kms_key",
			input: &Model{
				Name: types.StringValue("name"),
				KmsKey: &KmsKeyModel{
					KeyId:               types.StringValue("kid"),
					KeyRingId:           types.StringValue("key-ring-id"),
					KeyVersion:          types.Int64Value(1),
					ServiceAccountEmail: types.StringValue("service-account-email"),
				},
			},
			expected: &secretsmanager.CreateInstancePayload{
				Name: "name",
				KmsKey: &secretsmanager.KmsKeyPayload{
					KeyId:               "kid",
					KeyRingId:           "key-ring-id",
					KeyVersion:          int64(1),
					ServiceAccountEmail: "service-account-email",
				},
			},
			isValid: true,
		},
		{
			description: "null_fields_and_int_conversions",
			input: &Model{
				Name: types.StringValue(""),
			},
			expected: &secretsmanager.CreateInstancePayload{
				Name: "",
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
			output, err := toCreatePayload(tt.input)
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

func TestUpdateACL(t *testing.T) {
	// This is the response used when getting all ACL currently, across all tests
	getAllACLResp := secretsmanager.ListACLsResponse{
		Acls: []secretsmanager.ACL{
			{
				Cidr: "acl-1",
				Id:   "id-acl-1",
			},
			{
				Cidr: "acl-2",
				Id:   "id-acl-2",
			},
			{
				Cidr: "acl-3",
				Id:   "id-acl-3",
			},
			{
				Cidr: "acl-2",
				Id:   "id-acl-2-repeated",
			},
		},
	}

	getAllACLRespBytes, err := json.Marshal(getAllACLResp)
	if err != nil {
		t.Fatalf("Failed to marshal get all ACL response: %v", err)
	}

	// This is the response used whenever an API returns a failure response
	failureRespBytes := []byte("{\"message\": \"Something bad happened\"")

	tests := []struct {
		description       string
		acl               []string
		getAllACLFails    bool
		createACLFails    bool
		deleteACLFails    bool
		isValid           bool
		expectedACLStates map[string]bool // Keys are CIDR; value is true if CIDR should exist at the end, false if should be deleted
	}{
		{
			description: "no_changes",
			acl:         []string{"acl-3", "acl-2", "acl-1"},
			expectedACLStates: map[string]bool{
				"acl-1": true,
				"acl-2": true,
				"acl-3": true,
			},
			isValid: true,
		},
		{
			description: "create_acl",
			acl:         []string{"acl-1", "acl-2", "acl-3", "acl-4"},
			expectedACLStates: map[string]bool{
				"acl-1": true,
				"acl-2": true,
				"acl-3": true,
				"acl-4": true,
			},
			isValid: true,
		},
		{
			description: "delete_acl",
			acl:         []string{"acl-3", "acl-1"},
			expectedACLStates: map[string]bool{
				"acl-1": true,
				"acl-2": false,
				"acl-3": true,
			},
			isValid: true,
		},
		{
			description: "multiple_changes",
			acl:         []string{"acl-4", "acl-3", "acl-1", "acl-5"},
			expectedACLStates: map[string]bool{
				"acl-1": true,
				"acl-2": false,
				"acl-3": true,
				"acl-4": true,
				"acl-5": true,
			},
			isValid: true,
		},
		{
			description: "multiple_changes_repetition",
			acl:         []string{"acl-4", "acl-3", "acl-1", "acl-5", "acl-5"},
			expectedACLStates: map[string]bool{
				"acl-1": true,
				"acl-2": false,
				"acl-3": true,
				"acl-4": true,
				"acl-5": true,
			},
			isValid: true,
		},
		{
			description: "multiple_changes_2",
			acl:         []string{"acl-4", "acl-5"},
			expectedACLStates: map[string]bool{
				"acl-1": false,
				"acl-2": false,
				"acl-3": false,
				"acl-4": true,
				"acl-5": true,
			},
			isValid: true,
		},
		{
			description: "multiple_changes_3",
			acl:         []string{},
			expectedACLStates: map[string]bool{
				"acl-1": false,
				"acl-2": false,
				"acl-3": false,
			},
			isValid: true,
		},
		{
			description:    "get_fails",
			acl:            []string{"acl-1", "acl-2", "acl-3"},
			getAllACLFails: true,
			isValid:        false,
		},
		{
			description:    "create_fails_1",
			acl:            []string{"acl-1", "acl-2", "acl-3", "acl-4"},
			createACLFails: true,
			isValid:        false,
		},
		{
			description:    "create_fails_2",
			acl:            []string{"acl-1", "acl-2"},
			createACLFails: true,
			expectedACLStates: map[string]bool{
				"acl-1": true,
				"acl-2": true,
				"acl-3": false,
			},
			isValid: true,
		},
		{
			description:    "delete_fails_1",
			acl:            []string{"acl-1", "acl-2"},
			deleteACLFails: true,
			isValid:        false,
		},
		{
			description:    "delete_fails_2",
			acl:            []string{"acl-1", "acl-2", "acl-3", "acl-4"},
			deleteACLFails: true,
			expectedACLStates: map[string]bool{
				"acl-1": true,
				"acl-2": true,
				"acl-3": true,
				"acl-4": true,
			},
			isValid: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			// Will be compared to tt.expectedACLStates at the end
			aclStates := make(map[string]bool)
			aclStates["acl-1"] = true
			aclStates["acl-2"] = true
			aclStates["acl-3"] = true

			// Handler for getting all ACL
			getAllACLHandler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")

				if tt.getAllACLFails {
					w.WriteHeader(http.StatusInternalServerError)

					_, err := w.Write(failureRespBytes)
					if err != nil {
						t.Errorf("Get all ACL handler: failed to write bad response: %v", err)
					}

					return
				}

				_, err := w.Write(getAllACLRespBytes)
				if err != nil {
					t.Errorf("Get all ACL handler: failed to write response: %v", err)
				}
			})

			// Handler for creating ACL
			createACLHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				decoder := json.NewDecoder(r.Body)

				var payload secretsmanager.CreateACLPayload

				err := decoder.Decode(&payload)
				if err != nil {
					t.Errorf("Create ACL handler: failed to parse payload")
					return
				}

				if payload.Cidr == "" {
					t.Errorf("Create ACL handler: nil CIDR")
					return
				}

				cidr := payload.Cidr
				if cidrExists, cidrWasCreated := aclStates[cidr]; cidrWasCreated && cidrExists {
					t.Errorf("Create ACL handler: attempted to create CIDR '%v' that already exists", payload.Cidr)
					return
				}

				w.Header().Set("Content-Type", "application/json")

				if tt.createACLFails {
					w.WriteHeader(http.StatusInternalServerError)

					_, err := w.Write(failureRespBytes)
					if err != nil {
						t.Errorf("Create ACL handler: failed to write bad response: %v", err)
					}

					return
				}

				resp := secretsmanager.ACL{
					Cidr: cidr,
					Id:   fmt.Sprintf("id-%s", cidr),
				}

				respBytes, err := json.Marshal(resp)
				if err != nil {
					t.Errorf("Create ACL handler: failed to marshal response: %v", err)
					return
				}

				_, err = w.Write(respBytes)
				if err != nil {
					t.Errorf("Create ACL handler: failed to write response: %v", err)
				}

				aclStates[cidr] = true
			})

			// Handler for deleting ACL
			deleteACLHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				vars := mux.Vars(r)

				aclId, ok := vars["aclId"]
				if !ok {
					t.Errorf("Delete ACL handler: no ACL ID")
					return
				}

				cidr, ok := strings.CutPrefix(aclId, "id-")
				if !ok {
					t.Errorf("Delete ACL handler: got unexpected ACL ID '%v'", aclId)
					return
				}

				cidr, _ = strings.CutSuffix(cidr, "-repeated")

				cidrExists, cidrWasCreated := aclStates[cidr]
				if !cidrWasCreated {
					t.Errorf("Delete ACL handler: attempted to delete CIDR '%v' that wasn't created", cidr)
					return
				}

				if cidrWasCreated && !cidrExists {
					t.Errorf("Delete ACL handler: attempted to delete CIDR '%v' that was already deleted", cidr)
					return
				}

				w.Header().Set("Content-Type", "application/json")

				if tt.deleteACLFails {
					w.WriteHeader(http.StatusInternalServerError)

					_, err := w.Write(failureRespBytes)
					if err != nil {
						t.Errorf("Delete ACL handler: failed to write bad response: %v", err)
					}

					return
				}

				_, err = w.Write([]byte("{}"))
				if err != nil {
					t.Errorf("Delete ACL handler: failed to write response: %v", err)
				}

				aclStates[cidr] = false
			})

			// Setup server and client
			router := mux.NewRouter()
			router.HandleFunc("/v1/projects/{projectId}/instances/{instanceId}/acls", func(w http.ResponseWriter, r *http.Request) {
				switch r.Method {
				case http.MethodGet:
					getAllACLHandler(w, r)
				case http.MethodPost:
					createACLHandler(w, r)
				}
			})
			router.HandleFunc("/v1/projects/{projectId}/instances/{instanceId}/acls/{aclId}", deleteACLHandler)

			mockedServer := httptest.NewServer(router)
			defer mockedServer.Close()

			client, err := secretsmanager.NewAPIClient(
				config.WithEndpoint(mockedServer.URL),
				config.WithoutAuthentication(),
			)
			if err != nil {
				t.Fatalf("Failed to initialize client: %v", err)
			}

			// Run test
			err = updateACL(context.Background(), "pid", "iid", tt.acl, client.DefaultAPI)
			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}

			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}

			if tt.isValid {
				diff := cmp.Diff(aclStates, tt.expectedACLStates)
				if diff != "" {
					t.Fatalf("ACL states do not match: %s", diff)
				}
			}
		})
	}
}

func TestToUpdatePayload(t *testing.T) {
	tests := []struct {
		description string
		input       *Model
		expected    *secretsmanager.UpdateInstancePayload
		isValid     bool
	}{
		{
			description: "default_values",
			input:       &Model{},
			expected:    &secretsmanager.UpdateInstancePayload{},
			isValid:     true,
		},
		{
			description: "simple_values",
			input: &Model{
				Name: types.StringValue("name"),
			},
			expected: &secretsmanager.UpdateInstancePayload{
				Name: "name",
			},
			isValid: true,
		},
		{
			description: "with_kms_key",
			input: &Model{
				Name: types.StringValue("name"),
				KmsKey: &KmsKeyModel{
					KeyId:               types.StringValue("kid"),
					KeyRingId:           types.StringValue("key-ring-id"),
					KeyVersion:          types.Int64Value(1),
					ServiceAccountEmail: types.StringValue("service-account-email"),
				},
			},
			expected: &secretsmanager.UpdateInstancePayload{
				Name: "name",
				KmsKey: &secretsmanager.KmsKeyPayload{
					KeyId:               "kid",
					KeyRingId:           "key-ring-id",
					KeyVersion:          int64(1),
					ServiceAccountEmail: "service-account-email",
				},
			},
			isValid: true,
		},
		{
			description: "null_fields_and_int_conversions",
			input: &Model{
				Name: types.StringValue(""),
			},
			expected: &secretsmanager.UpdateInstancePayload{
				Name: "",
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
			output, err := toUpdatePayload(tt.input)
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
