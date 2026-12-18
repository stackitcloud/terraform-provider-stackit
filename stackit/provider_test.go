package stackit

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestProviderConfigure_WifFederatedTokenPath(t *testing.T) {
	t.Parallel()

	const validJWT = "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJ0ZXN0In0.c2lnbmF0dXJl"

	tests := []struct {
		name          string
		fileContent   string
		createFile    bool
		wantConfigErr bool
	}{
		{
			name:        "token without trailing line break",
			fileContent: validJWT,
			createFile:  true,
		},
		{
			name:        "token with trailing LF line break",
			fileContent: validJWT + "\n",
			createFile:  true,
		},
		{
			name:        "token with trailing CRLF line break",
			fileContent: validJWT + "\r\n",
			createFile:  true,
		},
		{
			name:        "token with multiple trailing CRLF line break",
			fileContent: validJWT + "\r\n\r\n\r\n",
			createFile:  true,
		},
		{
			name:        "token with multiple trailing line breaks",
			fileContent: validJWT + "\n\n\n\n",
			createFile:  true,
		},
		{
			name:          "non-existent token file",
			createFile:    false,
			wantConfigErr: true,
		},
	}

	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(tokenServer.Close)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()

			tokenPath := filepath.Join(t.TempDir(), "federated-token")
			if tt.createFile {
				if err := os.WriteFile(tokenPath, []byte(tt.fileContent), 0o600); err != nil {
					t.Fatalf("failed to write token file: %v", err)
				}
			}

			p := &Provider{version: "test"}

			var schemaResp provider.SchemaResponse
			p.Schema(ctx, provider.SchemaRequest{}, &schemaResp)

			if schemaResp.Diagnostics.HasError() {
				t.Fatalf("unexpected schema diagnostics: %v", schemaResp.Diagnostics)
			}

			objType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
			if !ok {
				t.Fatalf("expected tftypes.Object schema type, got %T", schemaResp.Schema.Type().TerraformType(ctx))
			}

			attrValues := make(map[string]tftypes.Value, len(objType.AttributeTypes))
			for name, attrType := range objType.AttributeTypes {
				attrValues[name] = tftypes.NewValue(attrType, nil)
			}

			attrValues["service_account_email"] = tftypes.NewValue(tftypes.String, "test-sa@stackit.cloud")
			attrValues["service_account_federated_token_path"] = tftypes.NewValue(tftypes.String, tokenPath)
			attrValues["token_custom_endpoint"] = tftypes.NewValue(tftypes.String, tokenServer.URL)

			rawConfig := tftypes.NewValue(objType, attrValues)
			req := provider.ConfigureRequest{
				Config: tfsdk.Config{
					Schema: schemaResp.Schema,
					Raw:    rawConfig,
				},
			}

			var resp provider.ConfigureResponse

			p.Configure(ctx, req, &resp)

			if resp.Diagnostics.HasError() != tt.wantConfigErr {
				t.Fatalf("Configure() diagnostics error = %v, wantErr = %v, diagnostics = %v",
					resp.Diagnostics.HasError(), tt.wantConfigErr, resp.Diagnostics)
			}

			if !tt.wantConfigErr {
				if resp.ResourceData == nil || resp.DataSourceData == nil || resp.EphemeralResourceData == nil {
					t.Fatalf("expected provider data to be populated on Configure()")
				}
			}
		})
	}
}
