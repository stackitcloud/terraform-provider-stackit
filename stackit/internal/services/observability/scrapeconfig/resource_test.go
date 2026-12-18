package observability

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	observabilitySdk "github.com/stackitcloud/stackit-sdk-go/services/observability/v1api"
)

func TestMapFields(t *testing.T) {
	tests := []struct {
		description string
		input       *observabilitySdk.Job
		expected    Model
		isValid     bool
	}{
		{
			description: "default_ok",
			input: &observabilitySdk.Job{
				JobName: "name",
			},
			expected: Model{
				Id:             types.StringValue("pid,iid,name"),
				ProjectId:      types.StringValue("pid"),
				InstanceId:     types.StringValue("iid"),
				Name:           types.StringValue("name"),
				MetricsPath:    types.StringNull(),
				Scheme:         types.StringValue(""),
				ScrapeInterval: types.StringValue(""),
				ScrapeTimeout:  types.StringValue(""),
				SAML2:          types.ObjectNull(saml2Types),
				BasicAuth:      types.ObjectNull(basicAuthTypes),
				Targets:        types.ListNull(types.ObjectType{AttrTypes: targetTypes}),

				MetricsRelabelConfigs: types.ListNull(types.ObjectType{AttrTypes: metricsRelabelConfigTypes}),
			},
			isValid: true,
		},
		{
			description: "values_ok",
			input: &observabilitySdk.Job{
				JobName:     "name",
				MetricsPath: new("/m"),
				BasicAuth: &observabilitySdk.BasicAuth{
					Password: "p",
					Username: "u",
				},
				Params:         &map[string][]string{"saml2": {"disabled"}, "x": {"y", "z"}},
				Scheme:         observabilitySdk.SCHEME_HTTP.Ptr(),
				ScrapeInterval: "1",
				ScrapeTimeout:  "2",
				SampleLimit:    new(int32(17)),
				StaticConfigs: []observabilitySdk.StaticConfigs{
					{
						Labels:  &map[string]string{"k1": "v1"},
						Targets: []string{"url1"},
					},
					{
						Labels:  &map[string]string{"k2": "v2", "k3": "v3"},
						Targets: []string{"url1", "url3"},
					},
					{
						Labels:  nil,
						Targets: []string{},
					},
				},
			},
			expected: Model{
				Id:             types.StringValue("pid,iid,name"),
				ProjectId:      types.StringValue("pid"),
				InstanceId:     types.StringValue("iid"),
				Name:           types.StringValue("name"),
				MetricsPath:    types.StringValue("/m"),
				Scheme:         types.StringValue("http"),
				ScrapeInterval: types.StringValue("1"),
				ScrapeTimeout:  types.StringValue("2"),
				SampleLimit:    types.Int32Value(17),
				SAML2: types.ObjectValueMust(saml2Types, map[string]attr.Value{
					"enable_url_parameters": types.BoolValue(false),
				}),
				BasicAuth: types.ObjectValueMust(basicAuthTypes, map[string]attr.Value{
					"username": types.StringValue("u"),
					"password": types.StringValue("p"),
				}),
				Targets: types.ListValueMust(types.ObjectType{AttrTypes: targetTypes}, []attr.Value{
					types.ObjectValueMust(targetTypes, map[string]attr.Value{
						"urls": types.ListValueMust(types.StringType, []attr.Value{types.StringValue("url1")}),
						"labels": types.MapValueMust(types.StringType, map[string]attr.Value{
							"k1": types.StringValue("v1"),
						}),
					}),
					types.ObjectValueMust(targetTypes, map[string]attr.Value{
						"urls": types.ListValueMust(types.StringType, []attr.Value{types.StringValue("url1"), types.StringValue("url3")}),
						"labels": types.MapValueMust(types.StringType, map[string]attr.Value{
							"k2": types.StringValue("v2"),
							"k3": types.StringValue("v3"),
						}),
					}),
					types.ObjectValueMust(targetTypes, map[string]attr.Value{
						"urls":   types.ListValueMust(types.StringType, []attr.Value{}),
						"labels": types.MapNull(types.StringType),
					}),
				}),

				MetricsRelabelConfigs: types.ListNull(types.ObjectType{AttrTypes: metricsRelabelConfigTypes}),
			},
			isValid: true,
		},
		{
			description: "response_nil_fail",
			input:       nil,
			expected:    Model{},
			isValid:     false,
		},
		{
			description: "no_resource_id",
			input:       &observabilitySdk.Job{},
			expected:    Model{},
			isValid:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			state := &Model{
				ProjectId:  tt.expected.ProjectId,
				InstanceId: tt.expected.InstanceId,
			}

			err := mapFields(context.Background(), tt.input, state)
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
		description    string
		input          *Model
		inputSAML2     *saml2Model
		inputBasicAuth *basicAuthModel
		inputTargets   []targetModel
		expected       *observabilitySdk.CreateScrapeConfigPayload
		isValid        bool
	}{
		{
			description: "basic_ok",
			input: &Model{
				MetricsPath: types.StringValue("/metrics"),
			},
			inputSAML2:     &saml2Model{},
			inputBasicAuth: &basicAuthModel{},
			inputTargets:   []targetModel{},
			expected: &observabilitySdk.CreateScrapeConfigPayload{
				MetricsPath: new("/metrics"),
				// Defaults
				Scheme:         "http",
				ScrapeInterval: "5m",
				ScrapeTimeout:  "2m",
				SampleLimit:    new(float32(5000)),
				StaticConfigs:  []observabilitySdk.CreateScrapeConfigPayloadStaticConfigsInner{},
				Params:         map[string]any{"saml2": []string{"enabled"}},
			},
			isValid: true,
		},
		{
			description: "ok - false enable_url_parameters",
			input: &Model{
				MetricsPath: types.StringValue("/metrics"),
				Name:        types.StringValue("Name"),
			},
			inputSAML2: &saml2Model{
				EnableURLParameters: types.BoolValue(false),
			},
			inputBasicAuth: &basicAuthModel{},
			inputTargets:   []targetModel{},
			expected: &observabilitySdk.CreateScrapeConfigPayload{
				MetricsPath: new("/metrics"),
				JobName:     "Name",
				Params:      map[string]any{"saml2": []string{"disabled"}},
				// Defaults
				Scheme:         "http",
				ScrapeInterval: "5m",
				ScrapeTimeout:  "2m",
				SampleLimit:    new(float32(5000)),
				StaticConfigs:  []observabilitySdk.CreateScrapeConfigPayloadStaticConfigsInner{},
			},
			isValid: true,
		},
		{
			description: "ok -  true enable_url_parameters",
			input: &Model{
				MetricsPath: types.StringValue("/metrics"),
				Name:        types.StringValue("Name"),
			},
			inputSAML2: &saml2Model{
				EnableURLParameters: types.BoolValue(true),
			},
			inputBasicAuth: &basicAuthModel{},
			inputTargets:   []targetModel{},
			expected: &observabilitySdk.CreateScrapeConfigPayload{
				MetricsPath: new("/metrics"),
				JobName:     "Name",
				Params:      map[string]any{"saml2": []string{"enabled"}},
				// Defaults
				Scheme:         "http",
				ScrapeInterval: "5m",
				ScrapeTimeout:  "2m",
				SampleLimit:    new(float32(5000)),
				StaticConfigs:  []observabilitySdk.CreateScrapeConfigPayloadStaticConfigsInner{},
			},
			isValid: true,
		},
		{
			description: "ok - with basic auth",
			input: &Model{
				MetricsPath: types.StringValue("/metrics"),
				Name:        types.StringValue("Name"),
			},
			inputSAML2: &saml2Model{},
			inputBasicAuth: &basicAuthModel{
				Username: types.StringValue("u"),
				Password: types.StringValue("p"),
			},
			inputTargets: []targetModel{},
			expected: &observabilitySdk.CreateScrapeConfigPayload{
				MetricsPath: new("/metrics"),
				JobName:     "Name",
				BasicAuth: &observabilitySdk.CreateScrapeConfigPayloadBasicAuth{
					Username: new("u"),
					Password: new("p"),
				},
				// Defaults
				Scheme:         "http",
				ScrapeInterval: "5m",
				ScrapeTimeout:  "2m",
				SampleLimit:    new(float32(5000)),
				StaticConfigs:  []observabilitySdk.CreateScrapeConfigPayloadStaticConfigsInner{},
				Params:         map[string]any{"saml2": []string{"enabled"}},
			},
			isValid: true,
		},
		{
			description: "ok - with targets",
			input: &Model{
				MetricsPath: types.StringValue("/metrics"),
				Name:        types.StringValue("Name"),
			},
			inputSAML2:     &saml2Model{},
			inputBasicAuth: &basicAuthModel{},
			inputTargets: []targetModel{
				{
					URLs:   types.ListValueMust(types.StringType, []attr.Value{types.StringValue("url1")}),
					Labels: types.MapValueMust(types.StringType, map[string]attr.Value{"k1": types.StringValue("v1")}),
				},
				{
					URLs:   types.ListValueMust(types.StringType, []attr.Value{types.StringValue("url1"), types.StringValue("url3")}),
					Labels: types.MapValueMust(types.StringType, map[string]attr.Value{"k2": types.StringValue("v2"), "k3": types.StringValue("v3")}),
				},
				{
					URLs:   types.ListValueMust(types.StringType, []attr.Value{}),
					Labels: types.MapNull(types.StringType),
				},
			},
			expected: &observabilitySdk.CreateScrapeConfigPayload{
				MetricsPath: new("/metrics"),
				JobName:     "Name",
				StaticConfigs: []observabilitySdk.CreateScrapeConfigPayloadStaticConfigsInner{
					{
						Targets: []string{"url1"},
						Labels:  map[string]any{"k1": "v1"},
					},
					{
						Targets: []string{"url1", "url3"},
						Labels:  map[string]any{"k2": "v2", "k3": "v3"},
					},
					{
						Targets: []string{},
						Labels:  map[string]any{},
					},
				},
				// Defaults
				Scheme:         "http",
				ScrapeInterval: "5m",
				ScrapeTimeout:  "2m",
				SampleLimit:    new(float32(5000)),
				Params:         map[string]any{"saml2": []string{"enabled"}},
			},
			isValid: true,
		},
		{
			description:    "nil_model",
			input:          nil,
			inputSAML2:     nil,
			inputBasicAuth: nil,
			inputTargets:   nil,
			expected:       nil,
			isValid:        false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			output, err := toCreatePayload(context.Background(), tt.input, tt.inputSAML2, tt.inputBasicAuth, tt.inputTargets)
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

func TestToUpdatePayload(t *testing.T) {
	tests := []struct {
		description    string
		input          *Model
		inputSAML2     *saml2Model
		basicAuthModel *basicAuthModel
		inputTargets   []targetModel
		expected       *observabilitySdk.UpdateScrapeConfigPayload
		isValid        bool
	}{
		{
			description: "basic_ok",
			input: &Model{
				MetricsPath: types.StringValue("/metrics"),
			},
			inputSAML2:     &saml2Model{},
			basicAuthModel: &basicAuthModel{},
			inputTargets:   []targetModel{},
			expected: &observabilitySdk.UpdateScrapeConfigPayload{
				MetricsPath: "/metrics",
				// Defaults
				Scheme:         "http",
				ScrapeInterval: "5m",
				ScrapeTimeout:  "2m",
				SampleLimit:    new(float32(5000)),
				StaticConfigs:  []observabilitySdk.UpdateScrapeConfigPayloadStaticConfigsInner{},
			},
			isValid: true,
		},
		{
			description: "ok -  true enable_url_parameters",
			input: &Model{
				MetricsPath: types.StringValue("/metrics"),
				Scheme:      types.StringValue("http"),
			},
			inputSAML2: &saml2Model{
				EnableURLParameters: types.BoolValue(true),
			},
			basicAuthModel: &basicAuthModel{},
			inputTargets:   []targetModel{},
			expected: &observabilitySdk.UpdateScrapeConfigPayload{
				MetricsPath: "/metrics",
				// Defaults
				Scheme:         "http",
				ScrapeInterval: "5m",
				ScrapeTimeout:  "2m",
				SampleLimit:    new(float32(5000)),
				StaticConfigs:  []observabilitySdk.UpdateScrapeConfigPayloadStaticConfigsInner{},
				Params:         map[string]any{"saml2": []string{"enabled"}},
			},
			isValid: true,
		},
		{
			description: "ok -  false enable_url_parameters",
			input: &Model{
				MetricsPath: types.StringValue("/metrics"),
				Scheme:      types.StringValue("http"),
			},
			inputSAML2: &saml2Model{
				EnableURLParameters: types.BoolValue(false),
			},
			basicAuthModel: &basicAuthModel{},
			inputTargets:   []targetModel{},
			expected: &observabilitySdk.UpdateScrapeConfigPayload{
				MetricsPath: "/metrics",
				// Defaults
				Scheme:         "http",
				ScrapeInterval: "5m",
				ScrapeTimeout:  "2m",
				SampleLimit:    new(float32(5000)),
				StaticConfigs:  []observabilitySdk.UpdateScrapeConfigPayloadStaticConfigsInner{},
				Params:         map[string]any{"saml2": []string{"disabled"}},
			},
			isValid: true,
		},
		{
			description: "ok - with basic auth",
			input: &Model{
				MetricsPath: types.StringValue("/metrics"),
				Name:        types.StringValue("Name"),
			},
			inputSAML2: &saml2Model{},
			basicAuthModel: &basicAuthModel{
				Username: types.StringValue("u"),
				Password: types.StringValue("p"),
			},
			inputTargets: []targetModel{},
			expected: &observabilitySdk.UpdateScrapeConfigPayload{
				MetricsPath: "/metrics",
				BasicAuth: &observabilitySdk.UpdateScrapeConfigPayloadBasicAuth{
					Username: new("u"),
					Password: new("p"),
				},
				// Defaults
				Scheme:         "http",
				ScrapeInterval: "5m",
				ScrapeTimeout:  "2m",
				SampleLimit:    new(float32(5000)),
				StaticConfigs:  []observabilitySdk.UpdateScrapeConfigPayloadStaticConfigsInner{},
			},
			isValid: true,
		},
		{
			description: "ok - with targets",
			input: &Model{
				MetricsPath: types.StringValue("/metrics"),
				Name:        types.StringValue("Name"),
			},
			inputSAML2:     &saml2Model{},
			basicAuthModel: &basicAuthModel{},
			inputTargets: []targetModel{
				{
					URLs:   types.ListValueMust(types.StringType, []attr.Value{types.StringValue("url1")}),
					Labels: types.MapValueMust(types.StringType, map[string]attr.Value{"k1": types.StringValue("v1")}),
				},
				{
					URLs:   types.ListValueMust(types.StringType, []attr.Value{types.StringValue("url1"), types.StringValue("url3")}),
					Labels: types.MapValueMust(types.StringType, map[string]attr.Value{"k2": types.StringValue("v2"), "k3": types.StringValue("v3")}),
				},
				{
					URLs:   types.ListValueMust(types.StringType, []attr.Value{}),
					Labels: types.MapNull(types.StringType),
				},
			},
			expected: &observabilitySdk.UpdateScrapeConfigPayload{
				MetricsPath: "/metrics",
				StaticConfigs: []observabilitySdk.UpdateScrapeConfigPayloadStaticConfigsInner{
					{
						Targets: []string{"url1"},
						Labels:  map[string]any{"k1": "v1"},
					},
					{
						Targets: []string{"url1", "url3"},
						Labels:  map[string]any{"k2": "v2", "k3": "v3"},
					},
					{
						Targets: []string{},
						Labels:  map[string]any{},
					},
				},
				// Defaults
				Scheme:         "http",
				ScrapeInterval: "5m",
				ScrapeTimeout:  "2m",
				SampleLimit:    new(float32(5000)),
			},
			isValid: true,
		},
		{
			description:    "nil_model",
			input:          nil,
			inputSAML2:     nil,
			basicAuthModel: nil,
			inputTargets:   nil,
			expected:       nil,
			isValid:        false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			output, err := toUpdatePayload(context.Background(), tt.input, tt.inputSAML2, tt.basicAuthModel, tt.inputTargets)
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

func TestMapMetricsRelabelConfigs(t *testing.T) {
	model := &Model{}

	err := mapMetricsRelabelConfigs(context.Background(), &observabilitySdk.Job{
		MetricsRelabelConfigs: []observabilitySdk.MetricsRelabelConfig{
			{
				Action:       new(observabilitySdk.Action("drop")),
				Regex:        new("go_.*"),
				Replacement:  new("$1"),
				Separator:    new(";"),
				SourceLabels: []string{"__name__"},
			},
			{
				Action:       new(observabilitySdk.Action("hashmod")),
				Modulus:      new(int32(4)),
				Regex:        new(".*"),
				Replacement:  new("$1"),
				Separator:    new(";"),
				SourceLabels: []string{"instance"},
				TargetLabel:  new("shard"),
			},
		},
	}, model)
	if err != nil {
		t.Fatalf("Should not have failed: %v", err)
	}

	expected := types.ListValueMust(types.ObjectType{AttrTypes: metricsRelabelConfigTypes}, []attr.Value{
		types.ObjectValueMust(metricsRelabelConfigTypes, map[string]attr.Value{
			"action":        types.StringValue("drop"),
			"modulus":       types.Int32Null(),
			"regex":         types.StringValue("go_.*"),
			"replacement":   types.StringValue("$1"),
			"separator":     types.StringValue(";"),
			"source_labels": types.ListValueMust(types.StringType, []attr.Value{types.StringValue("__name__")}),
			"target_label":  types.StringNull(),
		}),
		types.ObjectValueMust(metricsRelabelConfigTypes, map[string]attr.Value{
			"action":        types.StringValue("hashmod"),
			"modulus":       types.Int32Value(4),
			"regex":         types.StringValue(".*"),
			"replacement":   types.StringValue("$1"),
			"separator":     types.StringValue(";"),
			"source_labels": types.ListValueMust(types.StringType, []attr.Value{types.StringValue("instance")}),
			"target_label":  types.StringValue("shard"),
		}),
	})
	if diff := cmp.Diff(model.MetricsRelabelConfigs, expected); diff != "" {
		t.Fatalf("Data does not match: %s", diff)
	}

	err = mapMetricsRelabelConfigs(context.Background(), &observabilitySdk.Job{}, model)
	if err != nil {
		t.Fatalf("Should not have failed: %v", err)
	}

	if !model.MetricsRelabelConfigs.IsNull() {
		t.Fatalf("Expected null list, got %v", model.MetricsRelabelConfigs)
	}
}

func TestMetricsRelabelConfigsPayload(t *testing.T) {
	model := &Model{
		Name:        types.StringValue("name"),
		MetricsPath: types.StringValue("/metrics"),
		MetricsRelabelConfigs: types.ListValueMust(types.ObjectType{AttrTypes: metricsRelabelConfigTypes}, []attr.Value{
			// Unknown values are computed by the API and must not be sent
			types.ObjectValueMust(metricsRelabelConfigTypes, map[string]attr.Value{
				"action":        types.StringValue("hashmod"),
				"modulus":       types.Int32Value(4),
				"regex":         types.StringUnknown(),
				"replacement":   types.StringUnknown(),
				"separator":     types.StringUnknown(),
				"source_labels": types.ListValueMust(types.StringType, []attr.Value{types.StringValue("instance")}),
				"target_label":  types.StringValue("shard"),
			}),
		}),
	}
	expectedCreate := []observabilitySdk.CreateScrapeConfigPayloadMetricsRelabelConfigsInner{
		{
			Action:       new(observabilitySdk.CreateScrapeConfigPayloadMetricsRelabelConfigsInnerAction("hashmod")),
			Modulus:      new(float32(4)),
			SourceLabels: []string{"instance"},
			TargetLabel:  new("shard"),
		},
	}

	createPayload, err := toCreatePayload(context.Background(), model, &saml2Model{}, &basicAuthModel{}, nil)
	if err != nil {
		t.Fatalf("Should not have failed: %v", err)
	}

	if diff := cmp.Diff(createPayload.MetricsRelabelConfigs, expectedCreate); diff != "" {
		t.Fatalf("Create payload does not match: %s", diff)
	}

	expectedUpdate := []observabilitySdk.UpdateScrapeConfigPayloadMetricsRelabelConfigsInner{
		{
			Action:       new(observabilitySdk.UpdateScrapeConfigPayloadMetricsRelabelConfigsInnerAction("hashmod")),
			Modulus:      new(float32(4)),
			SourceLabels: []string{"instance"},
			TargetLabel:  new("shard"),
		},
	}

	updatePayload, err := toUpdatePayload(context.Background(), model, &saml2Model{}, &basicAuthModel{}, nil)
	if err != nil {
		t.Fatalf("Should not have failed: %v", err)
	}

	if diff := cmp.Diff(updatePayload.MetricsRelabelConfigs, expectedUpdate); diff != "" {
		t.Fatalf("Update payload does not match: %s", diff)
	}
}
