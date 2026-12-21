package objectstorage

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/types"
	objectstorage "github.com/stackitcloud/stackit-sdk-go/services/objectstorage/v2api"
)

type mockSettings struct {
	returnError               bool
	listCredentialsGroupsResp *objectstorage.ListCredentialsGroupsResponse
}

func newAPIMock(settings *mockSettings) objectstorage.DefaultAPI {
	return &objectstorage.DefaultAPIServiceMock{
		ListCredentialsGroupsExecuteMock: new(func(_ objectstorage.ApiListCredentialsGroupsRequest) (*objectstorage.ListCredentialsGroupsResponse, error) {
			if settings.returnError {
				return nil, fmt.Errorf("get credentials groups failed")
			}

			return settings.listCredentialsGroupsResp, nil
		}),
	}
}

func TestMapFields(t *testing.T) {
	const testRegion = "eu01"

	id := fmt.Sprintf("%s,%s,%s", "pid", testRegion, "cid")

	tests := []struct {
		description string
		input       *objectstorage.CreateCredentialsGroupResponse
		expected    Model
		isValid     bool
	}{
		{
			description: "default_values",
			input: &objectstorage.CreateCredentialsGroupResponse{
				CredentialsGroup: objectstorage.CredentialsGroup{},
			},
			expected: Model{
				Id:                 types.StringValue(id),
				Name:               types.StringValue(""),
				ProjectId:          types.StringValue("pid"),
				CredentialsGroupId: types.StringValue("cid"),
				URN:                types.StringValue(""),
				Region:             types.StringValue("eu01"),
			},
			isValid: true,
		},
		{
			description: "simple_values",
			input: &objectstorage.CreateCredentialsGroupResponse{
				CredentialsGroup: objectstorage.CredentialsGroup{
					DisplayName: "name",
					Urn:         "urn",
				},
			},
			expected: Model{
				Id:                 types.StringValue(id),
				Name:               types.StringValue("name"),
				ProjectId:          types.StringValue("pid"),
				CredentialsGroupId: types.StringValue("cid"),
				URN:                types.StringValue("urn"),
				Region:             types.StringValue("eu01"),
			},
			isValid: true,
		},
		{
			description: "empty_strings",
			input: &objectstorage.CreateCredentialsGroupResponse{
				CredentialsGroup: objectstorage.CredentialsGroup{
					DisplayName: "",
					Urn:         "",
				},
			},
			expected: Model{
				Id:                 types.StringValue(id),
				Name:               types.StringValue(""),
				ProjectId:          types.StringValue("pid"),
				CredentialsGroupId: types.StringValue("cid"),
				URN:                types.StringValue(""),
				Region:             types.StringValue("eu01"),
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
			description: "no_bucket",
			input:       &objectstorage.CreateCredentialsGroupResponse{},
			expected:    Model{},
			isValid:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			model := &Model{
				ProjectId:          tt.expected.ProjectId,
				CredentialsGroupId: tt.expected.CredentialsGroupId,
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

func TestReadCredentialsGroups(t *testing.T) {
	const testRegion = "eu01"

	id := fmt.Sprintf("%s,%s,%s", "pid", testRegion, "cid")

	tests := []struct {
		description               string
		mockedResp                *objectstorage.ListCredentialsGroupsResponse
		expectedModel             Model
		expectedFound             bool
		getCredentialsGroupsFails bool
		isValid                   bool
	}{
		{
			description: "default_values",
			mockedResp: &objectstorage.ListCredentialsGroupsResponse{
				CredentialsGroups: []objectstorage.CredentialsGroup{
					{
						CredentialsGroupId: "cid",
					},
					{
						CredentialsGroupId: "foo-id",
					},
				},
			},
			expectedModel: Model{
				Id:                 types.StringValue(id),
				Name:               types.StringValue(""),
				ProjectId:          types.StringValue("pid"),
				CredentialsGroupId: types.StringValue("cid"),
				URN:                types.StringValue(""),
			},
			expectedFound:             true,
			getCredentialsGroupsFails: false,
			isValid:                   true,
		},
		{
			description: "simple_values",
			mockedResp: &objectstorage.ListCredentialsGroupsResponse{
				CredentialsGroups: []objectstorage.CredentialsGroup{
					{
						CredentialsGroupId: "cid",
						DisplayName:        "name",
						Urn:                "urn",
					},
					{
						CredentialsGroupId: "foo-cid",
						DisplayName:        "foo-name",
						Urn:                "foo-urn",
					},
				},
			},
			expectedModel: Model{
				Id:                 types.StringValue(id),
				Name:               types.StringValue("name"),
				ProjectId:          types.StringValue("pid"),
				CredentialsGroupId: types.StringValue("cid"),
				URN:                types.StringValue("urn"),
			},
			expectedFound:             true,
			getCredentialsGroupsFails: false,
			isValid:                   true,
		},
		{
			description: "empty_credentials_groups",
			mockedResp: &objectstorage.ListCredentialsGroupsResponse{
				CredentialsGroups: []objectstorage.CredentialsGroup{},
			},
			expectedModel:             Model{},
			expectedFound:             false,
			getCredentialsGroupsFails: false,
			isValid:                   false,
		},
		{
			description: "nil_credentials_groups",
			mockedResp: &objectstorage.ListCredentialsGroupsResponse{
				CredentialsGroups: nil,
			},
			expectedModel:             Model{},
			expectedFound:             false,
			getCredentialsGroupsFails: false,
			isValid:                   false,
		},
		{
			description:               "nil_response",
			mockedResp:                nil,
			expectedModel:             Model{},
			expectedFound:             false,
			getCredentialsGroupsFails: false,
			isValid:                   false,
		},
		{
			description: "non_matching_credentials_group",
			mockedResp: &objectstorage.ListCredentialsGroupsResponse{
				CredentialsGroups: []objectstorage.CredentialsGroup{
					{
						CredentialsGroupId: "foo-other",
						DisplayName:        "foo-name",
						Urn:                "foo-urn",
					},
				},
			},
			expectedModel:             Model{},
			expectedFound:             false,
			getCredentialsGroupsFails: false,
			isValid:                   false,
		},
		{
			description: "error_response",
			mockedResp: &objectstorage.ListCredentialsGroupsResponse{
				CredentialsGroups: []objectstorage.CredentialsGroup{
					{
						CredentialsGroupId: "other_id",
						DisplayName:        "name",
						Urn:                "urn",
					},
				},
			},
			expectedModel:             Model{},
			expectedFound:             false,
			getCredentialsGroupsFails: true,
			isValid:                   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			client := newAPIMock(&mockSettings{
				returnError:               tt.getCredentialsGroupsFails,
				listCredentialsGroupsResp: tt.mockedResp,
			})

			model := &Model{
				ProjectId:          tt.expectedModel.ProjectId,
				CredentialsGroupId: tt.expectedModel.CredentialsGroupId,
			}

			found, err := readCredentialsGroups(context.Background(), model, "eu01", client)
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
					t.Fatalf("Found does not match")
				}
			}
		})
	}
}

func TestReadCredentialsGroupsMatching(t *testing.T) {
	duplicate := objectstorage.CredentialsGroup{
		CredentialsGroupId: "other-cid",
		DisplayName:        "name",
		Urn:                "other-urn",
	}
	own := objectstorage.CredentialsGroup{
		CredentialsGroupId: "cid",
		DisplayName:        "name",
		Urn:                "urn",
	}

	tests := []struct {
		description   string
		groups        []objectstorage.CredentialsGroup
		model         Model
		expectedFound bool
		expectedURN   string
	}{
		{
			description:   "duplicate_name_listed_first",
			groups:        []objectstorage.CredentialsGroup{duplicate, own},
			model:         Model{ProjectId: types.StringValue("pid"), CredentialsGroupId: types.StringValue("cid"), Name: types.StringValue("name")},
			expectedFound: true,
			expectedURN:   "urn",
		},
		{
			description:   "deleted_group_with_same_name_left",
			groups:        []objectstorage.CredentialsGroup{duplicate},
			model:         Model{ProjectId: types.StringValue("pid"), CredentialsGroupId: types.StringValue("cid"), Name: types.StringValue("name")},
			expectedFound: false,
		},
		{
			description:   "name_fallback_without_id",
			groups:        []objectstorage.CredentialsGroup{duplicate},
			model:         Model{ProjectId: types.StringValue("pid"), CredentialsGroupId: types.StringNull(), Name: types.StringValue("name")},
			expectedFound: true,
			expectedURN:   "other-urn",
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			client := newAPIMock(&mockSettings{
				listCredentialsGroupsResp: &objectstorage.ListCredentialsGroupsResponse{CredentialsGroups: tt.groups},
			})

			model := tt.model
			found, err := readCredentialsGroups(context.Background(), &model, "eu01", client)
			if err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}
			if found != tt.expectedFound {
				t.Fatalf("Found = %t, want %t", found, tt.expectedFound)
			}
			if found && model.URN.ValueString() != tt.expectedURN {
				t.Fatalf("URN = %q, want %q", model.URN.ValueString(), tt.expectedURN)
			}
		})
	}
}
