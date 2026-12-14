package dremio

import (
	"context"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stackitcloud/stackit-sdk-go/core/utils"
	dremioSdk "github.com/stackitcloud/stackit-sdk-go/services/dremio/v1betaapi"
)

func TestMapFields(t *testing.T) {
	instanceId := uuid.New().String()

	tests := []struct {
		description string
		state       *InstanceModel
		input       *dremioSdk.DremioResponse
		expected    *InstanceModel
		wantErr     bool
	}{
		{
			description: "all_fields_filled",
			state: &InstanceModel{
				Model: Model{
					Region:    types.StringValue("rid"),
					ProjectId: types.StringValue("pid"),
				},
			},
			input: &dremioSdk.DremioResponse{
				Id:          instanceId,
				CreateTime:  time.Now(),
				Description: utils.Ptr("minimal-required-values"),
				DisplayName: "greatName",
				Acl:         []string{"0.0.0.0/0"},
				Authentication: dremioSdk.Authentication{
					Azuread: &dremioSdk.Azuread{
						AuthorityUrl: "azure-authority",
						ClientId:     "azure-client",
						RedirectUrl:  utils.Ptr("azure-redirect"),
					},
					Oauth: &dremioSdk.Oauth{
						AuthorityUrl: "oauth-authority",
						ClientId:     "oauth-client",
						JwtClaims: dremioSdk.OauthJwtClaims{
							UserName: "oauth-username",
						},
						Parameters: []dremioSdk.AuthParameters{
							{
								Name:  "oauth-parameter",
								Value: "oauth-value",
							},
						},
						RedirectUrl: utils.Ptr("oauth-redirect"),
						Scope:       utils.Ptr("oauth-scope"),
					},
					Type: dremioSdk.AUTHENTICATIONTYPE_LOCAL_ONLY,
				},
				Endpoints: dremioSdk.Endpoints{
					ArrowFlight: "flight",
					Catalog:     "catalog",
					Ui:          "ui",
				},
			},
			expected: &InstanceModel{
				Model: Model{
					Id: types.StringValue("pid,rid," + instanceId),

					ProjectId:  types.StringValue("pid"),
					Region:     types.StringValue("rid"),
					InstanceId: types.StringValue(instanceId),

					DisplayName: types.StringValue("greatName"),
					Description: types.StringValue("minimal-required-values"),

					Acl: types.ListValueMust(types.StringType, []attr.Value{types.StringValue("0.0.0.0/0")}),

					Endpoints: types.ObjectValueMust(
						map[string]attr.Type{
							"arrow_flight": types.StringType,
							"catalog":      types.StringType,
							"ui":           types.StringType,
						},
						map[string]attr.Value{
							"arrow_flight": types.StringValue("flight"),
							"catalog":      types.StringValue("catalog"),
							"ui":           types.StringValue("ui"),
						},
					),
				},

				Authentication: &AuthenticationModel{
					AzureAD: &AzureADModel{
						AuthorityUrl: types.StringValue("azure-authority"),
						ClientId:     types.StringValue("azure-client"),
						ClientSecret: types.StringNull(),
						RedirectUrl:  types.StringValue("azure-redirect"),
					},
					OAuth: &OAuthModel{
						AuthorityUrl: types.StringValue("oauth-authority"),
						ClientId:     types.StringValue("oauth-client"),
						ClientSecret: types.StringNull(),
						JwtClaims: &JwtClaimsModel{
							UserName: types.StringValue("oauth-username"),
						},
						Parameters: []AuthParameterModel{
							{
								Name:  types.StringValue("oauth-parameter"),
								Value: types.StringValue("oauth-value"),
							},
						},
						RedirectUrl: types.StringValue("oauth-redirect"),
						Scope:       types.StringValue("oauth-scope"),
					},
					Type: types.StringValue(string(dremioSdk.AUTHENTICATIONTYPE_LOCAL_ONLY)),
				},
			},
			wantErr: false,
		},
		{
			description: "nil response",
			state: &InstanceModel{
				Model: Model{
					Region:    types.StringValue("rid"),
					ProjectId: types.StringValue("pid"),
				},
			},
			input: nil,
			expected: &InstanceModel{
				Model: Model{
					Id:        types.StringValue("pid,rid,"),
					ProjectId: types.StringValue("pid"),
					Region:    types.StringValue("rid"),
				},
			},
			wantErr: true,
		},
		{
			description: "nil state",
			state:       nil,
			input:       &dremioSdk.DremioResponse{},
			expected:    nil,
			wantErr:     true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := mapFields(context.Background(), tt.input, tt.state, "rid")
			if (err != nil) != tt.wantErr {
				t.Errorf("mapFields error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if diff := cmp.Diff(tt.expected, tt.state); diff != "" {
					t.Errorf("mapping mismatch (-want +got):\n%s", diff)
				}
			}
		})
	}
}

func TestToCreatePayload(t *testing.T) {
	tests := []struct {
		description string
		state       *InstanceModel
		expected    *dremioSdk.CreateDremioInstancePayload
		wantErr     bool
	}{
		{
			description: "success-local",
			state: &InstanceModel{
				Model: Model{
					Description: types.StringValue("test description"),
					DisplayName: types.StringValue("displayName"),
				},
				Authentication: &AuthenticationModel{
					Type: types.StringValue(string(dremioSdk.AUTHENTICATIONTYPE_LOCAL_ONLY)),
				},
			},
			expected: &dremioSdk.CreateDremioInstancePayload{
				Authentication: &dremioSdk.Authentication{
					Type: dremioSdk.AUTHENTICATIONTYPE_LOCAL_ONLY,
				},
				Description: utils.Ptr("test description"),
				DisplayName: "displayName",
			},
			wantErr: false,
		},
		{
			description: "success-oauth",
			state: &InstanceModel{
				Model: Model{
					Description: types.StringValue("test description"),
					DisplayName: types.StringValue("displayName"),
				},
				Authentication: &AuthenticationModel{
					OAuth: &OAuthModel{
						AuthorityUrl: types.StringValue("oauth-authority"),
						ClientId:     types.StringValue("oauth-client"),
						ClientSecret: types.StringValue("oauth-secret"),
						JwtClaims: &JwtClaimsModel{
							UserName: types.StringValue("oauth-username"),
						},
						Parameters: []AuthParameterModel{
							{
								Name:  types.StringValue("oauth-parameter"),
								Value: types.StringValue("oauth-value"),
							},
						},
						RedirectUrl: types.StringValue("oauth-redirect"),
						Scope:       types.StringValue("oauth-scope"),
					},
					Type: types.StringValue(string(dremioSdk.AUTHENTICATIONTYPE_OAUTH)),
				},
			},
			expected: &dremioSdk.CreateDremioInstancePayload{
				Authentication: &dremioSdk.Authentication{
					Oauth: &dremioSdk.Oauth{
						AuthorityUrl: "oauth-authority",
						ClientId:     "oauth-client",
						ClientSecret: utils.Ptr("oauth-secret"),
						JwtClaims: dremioSdk.OauthJwtClaims{
							UserName: "oauth-username",
						},
						Parameters: []dremioSdk.AuthParameters{
							{
								Name:  "oauth-parameter",
								Value: "oauth-value",
							},
						},
						RedirectUrl: utils.Ptr("oauth-redirect"),
						Scope:       utils.Ptr("oauth-scope"),
					},
					Type: dremioSdk.AUTHENTICATIONTYPE_OAUTH,
				},
				Description: utils.Ptr("test description"),
				DisplayName: "displayName",
			},
			wantErr: false,
		},
		{
			description: "success-azuread",
			state: &InstanceModel{
				Model: Model{
					Description: types.StringValue("test description"),
					DisplayName: types.StringValue("displayName"),
				},
				Authentication: &AuthenticationModel{
					AzureAD: &AzureADModel{
						AuthorityUrl: types.StringValue("azure-authority"),
						ClientId:     types.StringValue("azure-client"),
						ClientSecret: types.StringValue("azure-secret"),
						RedirectUrl:  types.StringValue("azure-redirect"),
					},
					Type: types.StringValue(string(dremioSdk.AUTHENTICATIONTYPE_AZUREAD)),
				},
			},
			expected: &dremioSdk.CreateDremioInstancePayload{
				Authentication: &dremioSdk.Authentication{
					Azuread: &dremioSdk.Azuread{
						AuthorityUrl: "azure-authority",
						ClientId:     "azure-client",
						ClientSecret: utils.Ptr("azure-secret"),
						RedirectUrl:  utils.Ptr("azure-redirect"),
					},
					Type: dremioSdk.AUTHENTICATIONTYPE_AZUREAD,
				},
				Description: utils.Ptr("test description"),
				DisplayName: "displayName",
			},
			wantErr: false,
		},
		{
			description: "idp-config-mismatch-local",
			state: &InstanceModel{
				Model: Model{
					Description: types.StringValue("test description"),
					DisplayName: types.StringValue("displayName"),
				},
				Authentication: &AuthenticationModel{
					AzureAD: &AzureADModel{
						AuthorityUrl: types.StringValue("azure-authority"),
						ClientId:     types.StringValue("azure-client"),
						ClientSecret: types.StringValue("azure-secret"),
						RedirectUrl:  types.StringValue("azure-redirect"),
					},
					Type: types.StringValue(string(dremioSdk.AUTHENTICATIONTYPE_LOCAL_ONLY)),
				},
			},
			expected: nil,
			wantErr:  true,
		},
		{
			description: "idp-config-mismatch-oauth",
			state: &InstanceModel{
				Model: Model{
					Description: types.StringValue("test description"),
					DisplayName: types.StringValue("displayName"),
				},
				Authentication: &AuthenticationModel{
					AzureAD: &AzureADModel{
						AuthorityUrl: types.StringValue("azure-authority"),
						ClientId:     types.StringValue("azure-client"),
						ClientSecret: types.StringValue("azure-secret"),
						RedirectUrl:  types.StringValue("azure-redirect"),
					},
					Type: types.StringValue(string(dremioSdk.AUTHENTICATIONTYPE_OAUTH)),
				},
			},
			expected: nil,
			wantErr:  true,
		},
		{
			description: "idp-config-mismatch-azuread",
			state: &InstanceModel{
				Model: Model{
					Description: types.StringValue("test description"),
					DisplayName: types.StringValue("displayName"),
				},
				Authentication: &AuthenticationModel{
					Type: types.StringValue(string(dremioSdk.AUTHENTICATIONTYPE_AZUREAD)),
					OAuth: &OAuthModel{
						AuthorityUrl: types.StringValue("oauth-authority"),
						ClientId:     types.StringValue("oauth-client"),
						ClientSecret: types.StringValue("oauth-secret"),
						JwtClaims: &JwtClaimsModel{
							UserName: types.StringValue("oauth-username"),
						},
						Parameters: []AuthParameterModel{
							{
								Name:  types.StringValue("oauth-parameter"),
								Value: types.StringValue("oauth-value"),
							},
						},
						RedirectUrl: types.StringValue("oauth-redirect"),
						Scope:       types.StringValue("oauth-scope"),
					},
				},
			},
			expected: nil,
			wantErr:  true,
		},
		{
			description: "missing-idp-config-oauth",
			state: &InstanceModel{
				Model: Model{
					Description: types.StringValue("test description"),
					DisplayName: types.StringValue("displayName"),
				},
				Authentication: &AuthenticationModel{
					Type: types.StringValue(string(dremioSdk.AUTHENTICATIONTYPE_OAUTH)),
				},
			},
			expected: nil,
			wantErr:  true,
		},
		{
			description: "missing-idp-config-azuread",
			state: &InstanceModel{
				Model: Model{
					Description: types.StringValue("test description"),
					DisplayName: types.StringValue("displayName"),
				},
				Authentication: &AuthenticationModel{
					Type: types.StringValue(string(dremioSdk.AUTHENTICATIONTYPE_AZUREAD)),
				},
			},
			expected: nil,
			wantErr:  true,
		},
		{
			description: "nil model",
			state:       nil,
			expected:    nil,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			payload, err := toCreatePayload(t.Context(), tt.state)
			if (err != nil) != tt.wantErr {
				t.Errorf("toCreatePayload error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if diff := cmp.Diff(tt.expected, payload); diff != "" {
					t.Errorf("toCreatePayload mismatch (-want +got):\n%s", diff)
				}
			}
		})
	}
}

func TestToUpdatePayload(t *testing.T) {
	tests := []struct {
		description string
		state       *InstanceModel
		expected    *dremioSdk.UpdateDremioInstancePayload
		wantErr     bool
	}{
		{
			description: "success",
			state: &InstanceModel{
				Model: Model{
					Description: types.StringValue("test description"),
					DisplayName: types.StringValue("displayName"),
				},
				Authentication: &AuthenticationModel{
					Type: types.StringValue(string(dremioSdk.AUTHENTICATIONTYPE_LOCAL_ONLY)),
				},
			},
			expected: &dremioSdk.UpdateDremioInstancePayload{
				Authentication: &dremioSdk.Authentication{
					Type: dremioSdk.AUTHENTICATIONTYPE_LOCAL_ONLY,
				},
				Description: utils.Ptr("test description"),
				DisplayName: utils.Ptr("displayName"),
			},
			wantErr: false,
		},
		{
			description: "success-oauth",
			state: &InstanceModel{
				Model: Model{
					Description: types.StringValue("test description"),
					DisplayName: types.StringValue("displayName"),
				},
				Authentication: &AuthenticationModel{
					OAuth: &OAuthModel{
						AuthorityUrl: types.StringValue("oauth-authority"),
						ClientId:     types.StringValue("oauth-client"),
						ClientSecret: types.StringValue("oauth-secret"),
						JwtClaims: &JwtClaimsModel{
							UserName: types.StringValue("oauth-username"),
						},
						Parameters: []AuthParameterModel{
							{
								Name:  types.StringValue("oauth-parameter"),
								Value: types.StringValue("oauth-value"),
							},
						},
						RedirectUrl: types.StringValue("oauth-redirect"),
						Scope:       types.StringValue("oauth-scope"),
					},
					Type: types.StringValue(string(dremioSdk.AUTHENTICATIONTYPE_OAUTH)),
				},
			},
			expected: &dremioSdk.UpdateDremioInstancePayload{
				Authentication: &dremioSdk.Authentication{
					Oauth: &dremioSdk.Oauth{
						AuthorityUrl: "oauth-authority",
						ClientId:     "oauth-client",
						ClientSecret: utils.Ptr("oauth-secret"),
						JwtClaims: dremioSdk.OauthJwtClaims{
							UserName: "oauth-username",
						},
						Parameters: []dremioSdk.AuthParameters{
							{
								Name:  "oauth-parameter",
								Value: "oauth-value",
							},
						},
						RedirectUrl: utils.Ptr("oauth-redirect"),
						Scope:       utils.Ptr("oauth-scope"),
					},
					Type: dremioSdk.AUTHENTICATIONTYPE_OAUTH,
				},
				Description: utils.Ptr("test description"),
				DisplayName: utils.Ptr("displayName"),
			},
			wantErr: false,
		},
		{
			description: "success-azuread",
			state: &InstanceModel{
				Model: Model{
					Description: types.StringValue("test description"),
					DisplayName: types.StringValue("displayName"),
				},
				Authentication: &AuthenticationModel{
					AzureAD: &AzureADModel{
						AuthorityUrl: types.StringValue("azure-authority"),
						ClientId:     types.StringValue("azure-client"),
						ClientSecret: types.StringValue("azure-secret"),
						RedirectUrl:  types.StringValue("azure-redirect"),
					},
					Type: types.StringValue(string(dremioSdk.AUTHENTICATIONTYPE_AZUREAD)),
				},
			},
			expected: &dremioSdk.UpdateDremioInstancePayload{
				Authentication: &dremioSdk.Authentication{
					Azuread: &dremioSdk.Azuread{
						AuthorityUrl: "azure-authority",
						ClientId:     "azure-client",
						ClientSecret: utils.Ptr("azure-secret"),
						RedirectUrl:  utils.Ptr("azure-redirect"),
					},
					Type: dremioSdk.AUTHENTICATIONTYPE_AZUREAD,
				},
				Description: utils.Ptr("test description"),
				DisplayName: utils.Ptr("displayName"),
			},
			wantErr: false,
		},
		{
			description: "idp-config-mismatch-local",
			state: &InstanceModel{
				Model: Model{
					Description: types.StringValue("test description"),
					DisplayName: types.StringValue("displayName"),
				},
				Authentication: &AuthenticationModel{
					AzureAD: &AzureADModel{
						AuthorityUrl: types.StringValue("azure-authority"),
						ClientId:     types.StringValue("azure-client"),
						ClientSecret: types.StringValue("azure-secret"),
						RedirectUrl:  types.StringValue("azure-redirect"),
					},
					Type: types.StringValue(string(dremioSdk.AUTHENTICATIONTYPE_LOCAL_ONLY)),
				},
			},
			expected: nil,
			wantErr:  true,
		},
		{
			description: "idp-config-mismatch-oauth",
			state: &InstanceModel{
				Model: Model{
					Description: types.StringValue("test description"),
					DisplayName: types.StringValue("displayName"),
				},
				Authentication: &AuthenticationModel{
					AzureAD: &AzureADModel{
						AuthorityUrl: types.StringValue("azure-authority"),
						ClientId:     types.StringValue("azure-client"),
						ClientSecret: types.StringValue("azure-secret"),
						RedirectUrl:  types.StringValue("azure-redirect"),
					},
					Type: types.StringValue(string(dremioSdk.AUTHENTICATIONTYPE_OAUTH)),
				},
			},
			expected: nil,
			wantErr:  true,
		},
		{
			description: "idp-config-mismatch-azuread",
			state: &InstanceModel{
				Model: Model{
					Description: types.StringValue("test description"),
					DisplayName: types.StringValue("displayName"),
				},
				Authentication: &AuthenticationModel{
					Type: types.StringValue(string(dremioSdk.AUTHENTICATIONTYPE_AZUREAD)),
					OAuth: &OAuthModel{
						AuthorityUrl: types.StringValue("oauth-authority"),
						ClientId:     types.StringValue("oauth-client"),
						ClientSecret: types.StringValue("oauth-secret"),
						JwtClaims: &JwtClaimsModel{
							UserName: types.StringValue("oauth-username"),
						},
						Parameters: []AuthParameterModel{
							{
								Name:  types.StringValue("oauth-parameter"),
								Value: types.StringValue("oauth-value"),
							},
						},
						RedirectUrl: types.StringValue("oauth-redirect"),
						Scope:       types.StringValue("oauth-scope"),
					},
				},
			},
			expected: nil,
			wantErr:  true,
		},
		{
			description: "missing-idp-config-oauth",
			state: &InstanceModel{
				Model: Model{
					Description: types.StringValue("test description"),
					DisplayName: types.StringValue("displayName"),
				},
				Authentication: &AuthenticationModel{
					Type: types.StringValue(string(dremioSdk.AUTHENTICATIONTYPE_OAUTH)),
				},
			},
			expected: nil,
			wantErr:  true,
		},
		{
			description: "missing-idp-config-azuread",
			state: &InstanceModel{
				Model: Model{
					Description: types.StringValue("test description"),
					DisplayName: types.StringValue("displayName"),
				},
				Authentication: &AuthenticationModel{Type: types.StringValue(string(dremioSdk.AUTHENTICATIONTYPE_AZUREAD))},
			},
			expected: nil,
			wantErr:  true,
		},
		{
			description: "nil model",
			state:       nil,
			expected:    nil,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			payload, err := toUpdatePayload(t.Context(), tt.state)
			if (err != nil) != tt.wantErr {
				t.Errorf("toUpdatePayload error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if diff := cmp.Diff(tt.expected, payload); diff != "" {
					t.Errorf("toUpdatePayload mismatch (-want +got):\n%s", diff)
				}
			}
		})
	}
}
