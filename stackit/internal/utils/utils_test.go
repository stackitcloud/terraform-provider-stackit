package utils

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stackitcloud/stackit-sdk-go/core/oapierror"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

func TestReconcileStrLists(t *testing.T) {
	tests := []struct {
		description string
		list1       []string
		list2       []string
		expected    []string
	}{
		{
			description: "empty lists",
			list1:       []string{},
			list2:       []string{},
			expected:    []string{},
		},
		{
			description: "list1 empty",
			list1:       []string{},
			list2:       []string{"a", "b", "c"},
			expected:    []string{"a", "b", "c"},
		},
		{
			description: "list2 empty",
			list1:       []string{"a", "b", "c"},
			list2:       []string{},
			expected:    []string{},
		},
		{
			description: "no common elements",
			list1:       []string{"a", "b", "c"},
			list2:       []string{"d", "e", "f"},
			expected:    []string{"d", "e", "f"},
		},
		{
			description: "common elements",
			list1:       []string{"d", "a", "c"},
			list2:       []string{"b", "c", "d", "e"},
			expected:    []string{"d", "c", "b", "e"},
		},
		{
			description: "common elements with empty string",
			list1:       []string{"d", "", "c"},
			list2:       []string{"", "c", "d"},
			expected:    []string{"d", "", "c"},
		},
		{
			description: "common elements with duplicates",
			list1:       []string{"a", "b", "c", "c"},
			list2:       []string{"b", "c", "d", "e"},
			expected:    []string{"b", "c", "c", "d", "e"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			output := ReconcileStringSlices(tt.list1, tt.list2)

			diff := cmp.Diff(output, tt.expected)
			if diff != "" {
				t.Fatalf("Data does not match: %s", diff)
			}
		})
	}
}

func TestListValuetoStrSlice(t *testing.T) {
	tests := []struct {
		description string
		input       basetypes.ListValue
		expected    []string
		isValid     bool
	}{
		{
			description: "empty list",
			input:       types.ListValueMust(types.StringType, []attr.Value{}),
			expected:    []string{},
			isValid:     true,
		},
		{
			description: "values ok",
			input: types.ListValueMust(types.StringType, []attr.Value{
				types.StringValue("a"),
				types.StringValue("b"),
				types.StringValue("c"),
			}),
			expected: []string{"a", "b", "c"},
			isValid:  true,
		},
		{
			description: "different type",
			input: types.ListValueMust(types.Int64Type, []attr.Value{
				types.Int64Value(12),
			}),
			isValid: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			output, err := ListValueToStringSlice(tt.input)
			if err != nil {
				if !tt.isValid {
					return
				}

				t.Fatalf("Should not have failed: %v", err)
			}

			if !tt.isValid {
				t.Fatalf("Should have failed")
			}

			diff := cmp.Diff(output, tt.expected)
			if diff != "" {
				t.Fatalf("Data does not match: %s", diff)
			}
		})
	}
}

func TestConvertPointerSliceToStringSlice(t *testing.T) {
	tests := []struct {
		description string
		input       []*string
		expected    []string
	}{
		{
			description: "nil slice",
			input:       nil,
			expected:    []string{},
		},
		{
			description: "empty slice",
			input:       []*string{},
			expected:    []string{},
		},
		{
			description: "slice with valid pointers",
			input:       []*string{new("apple"), new("banana"), new("cherry")},
			expected:    []string{"apple", "banana", "cherry"},
		},
		{
			description: "slice with some nil pointers",
			input:       []*string{new("apple"), nil, new("cherry"), nil},
			expected:    []string{"apple", "cherry"},
		},
		{
			description: "slice with all nil pointers",
			input:       []*string{nil, nil, nil},
			expected:    []string{},
		},
		{
			description: "slice with a pointer to an empty string",
			input:       []*string{new("apple"), new(""), new("cherry")},
			expected:    []string{"apple", "", "cherry"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			output := ConvertPointerSliceToStringSlice(tt.input)

			diff := cmp.Diff(output, tt.expected)
			if diff != "" {
				t.Fatalf("Data does not match: %s", diff)
			}
		})
	}
}

func TestIsLegacyProjectRole(t *testing.T) {
	tests := []struct {
		description string
		role        string
		expected    bool
	}{
		{
			description: "non legacy role",
			role:        "owner",
			expected:    false,
		},
		{
			description: "leagcy role",
			role:        "project.owner",
			expected:    true,
		},
		{
			description: "leagcy role 2",
			role:        "project.admin",
			expected:    true,
		},
		{
			description: "leagcy role 3",
			role:        "project.member",
			expected:    true,
		},
		{
			description: "leagcy role 4",
			role:        "project.auditor",
			expected:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			output := IsLegacyProjectRole(tt.role)
			if output != tt.expected {
				t.Fatalf("Data does not match: %v", output)
			}
		})
	}
}

func TestFormatPossibleValues(t *testing.T) {
	gotPrefix := "Possible values are:"

	type args struct {
		values []string
	}

	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "single string value",
			args: args{
				values: []string{"foo"},
			},
			want: fmt.Sprintf("%s `foo`.", gotPrefix),
		},
		{
			name: "multiple string value",
			args: args{
				values: []string{"foo", "bar", "trololol"},
			},
			want: fmt.Sprintf("%s `foo`, `bar`, `trololol`.", gotPrefix),
		},
		{
			name: "filter out default openapi generator value",
			args: args{
				values: []string{"foo", "unknown_default_open_api", "bar"},
			},
			want: fmt.Sprintf("%s `foo`, `bar`.", gotPrefix),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FormatPossibleValues(tt.args.values...); got != tt.want {
				t.Errorf("FormatPossibleValues() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsUndefined(t *testing.T) {
	type args struct {
		val value
	}

	tests := []struct {
		name string
		args args
		want bool
	}{
		{
			name: "undefined value",
			args: args{
				val: types.StringNull(),
			},
			want: true,
		},
		{
			name: "unknown value",
			args: args{
				val: types.StringUnknown(),
			},
			want: true,
		},
		{
			name: "string value",
			args: args{
				val: types.StringValue(""),
			},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsUndefined(tt.args.val); got != tt.want {
				t.Errorf("IsUndefined() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBuildInternalTerraformId(t *testing.T) {
	type args struct {
		idParts []string
	}

	tests := []struct {
		name string
		args args
		want types.String
	}{
		{
			name: "no id parts",
			args: args{
				idParts: []string{},
			},
			want: types.StringValue(""),
		},
		{
			name: "multiple id parts",
			args: args{
				idParts: []string{"abc", "foo", "bar", "xyz"},
			},
			want: types.StringValue("abc,foo,bar,xyz"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := BuildInternalTerraformId(tt.args.idParts...); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("BuildInternalTerraformId() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCheckListRemoval(t *testing.T) {
	type model struct {
		AllowedAddresses types.List `tfsdk:"allowed_addresses"`
	}

	tests := []struct {
		description          string
		configModelList      types.List
		planModelList        types.List
		path                 path.Path
		listType             attr.Type
		createEmptyList      bool
		expectedAdjustedResp bool
	}{
		{
			description: "config and plan are the same - no change",
			configModelList: types.ListValueMust(types.StringType, []attr.Value{
				types.StringValue("value1"),
			}),
			planModelList: types.ListValueMust(types.StringType, []attr.Value{
				types.StringValue("value1"),
			}),
			path:                 path.Root("allowed_addresses"),
			listType:             types.StringType,
			createEmptyList:      false,
			expectedAdjustedResp: false,
		},
		{
			description:     "list was removed from config",
			configModelList: types.ListNull(types.StringType),
			planModelList: types.ListValueMust(types.StringType, []attr.Value{
				types.StringValue("value1"),
			}),
			path:                 path.Root("allowed_addresses"),
			listType:             types.StringType,
			createEmptyList:      false,
			expectedAdjustedResp: true,
		},
		{
			description: "list was added to config",
			configModelList: types.ListValueMust(types.StringType, []attr.Value{
				types.StringValue("value1"),
			}),
			planModelList:        types.ListNull(types.StringType),
			path:                 path.Root("allowed_addresses"),
			listType:             types.StringType,
			createEmptyList:      false,
			expectedAdjustedResp: false,
		},
		{
			description:          "no list provided at all",
			configModelList:      types.ListNull(types.StringType),
			planModelList:        types.ListNull(types.StringType),
			path:                 path.Root("allowed_addresses"),
			listType:             types.StringType,
			createEmptyList:      false,
			expectedAdjustedResp: false,
		},
		{
			description:     "create empty list test - list was removed from config",
			configModelList: types.ListNull(types.StringType),
			planModelList: types.ListValueMust(types.StringType, []attr.Value{
				types.StringValue("value1"),
			}),
			path:                 path.Root("allowed_addresses"),
			listType:             types.StringType,
			createEmptyList:      true,
			expectedAdjustedResp: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			// create resp
			plan := tfsdk.Plan{
				Schema: schema.Schema{
					Attributes: map[string]schema.Attribute{
						"allowed_addresses": schema.ListAttribute{
							ElementType: basetypes.StringType{},
						},
					},
				},
			}

			// set input planModelList to plan
			if diags := plan.Set(context.Background(), model{AllowedAddresses: tt.planModelList}); diags.HasError() {
				t.Fatalf("cannot create test model: %v", diags)
			}

			resp := resource.ModifyPlanResponse{
				Plan: plan,
			}

			CheckListRemoval(context.Background(), tt.configModelList, tt.planModelList, tt.path, tt.listType, tt.createEmptyList, &resp)
			// check targetList
			var respList types.List
			resp.Plan.GetAttribute(context.Background(), tt.path, &respList)

			if tt.createEmptyList {
				emptyList, _ := types.ListValueFrom(context.Background(), tt.listType, []string{})

				diffEmptyList := cmp.Diff(emptyList, respList)
				if diffEmptyList != "" {
					t.Fatalf("an empty list should have been created but was not: %s", diffEmptyList)
				}
			}

			// compare planModelList and resp list
			diff := cmp.Diff(tt.planModelList, respList)
			if tt.expectedAdjustedResp {
				if diff == "" {
					t.Fatalf("plan should be adjusted but was not")
				}
			} else {
				if diff != "" {
					t.Fatalf("plan should not be adjusted but diff is: %s", diff)
				}
			}
		})
	}
}

func TestSetAndLogStateFields(t *testing.T) {
	testSchema := schema.Schema{
		Attributes: map[string]schema.Attribute{
			"project_id":  schema.StringAttribute{},
			"instance_id": schema.StringAttribute{},
		},
	}

	type args struct {
		diags  *diag.Diagnostics
		state  *tfsdk.State
		values map[string]any
	}

	type want struct {
		hasError bool
		state    *tfsdk.State
	}

	tests := []struct {
		name string
		args args
		want want
	}{
		{
			name: "empty map",
			args: args{
				diags:  &diag.Diagnostics{},
				state:  &tfsdk.State{},
				values: map[string]any{},
			},
			want: want{
				hasError: false,
				state:    &tfsdk.State{},
			},
		},
		{
			name: "base",
			args: args{
				diags: &diag.Diagnostics{},
				state: func() *tfsdk.State {
					ctx := context.Background()
					state := tfsdk.State{
						Raw: tftypes.NewValue(testSchema.Type().TerraformType(ctx), map[string]tftypes.Value{
							"project_id":  tftypes.NewValue(tftypes.String, "9b15d120-86f8-45f5-81d8-a554f09c7582"),
							"instance_id": tftypes.NewValue(tftypes.String, nil),
						}),
						Schema: testSchema,
					}

					return &state
				}(),
				values: map[string]any{
					"project_id":  "a414f971-3f7a-4e9a-8671-51a8acb7bcc8",
					"instance_id": "97073250-8cad-46c3-8424-6258ac0b3731",
				},
			},
			want: want{
				hasError: false,
				state: func() *tfsdk.State {
					ctx := context.Background()
					state := tfsdk.State{
						Raw: tftypes.NewValue(testSchema.Type().TerraformType(ctx), map[string]tftypes.Value{
							"project_id":  tftypes.NewValue(tftypes.String, nil),
							"instance_id": tftypes.NewValue(tftypes.String, nil),
						}),
						Schema: testSchema,
					}
					state.SetAttribute(ctx, path.Root("project_id"), "a414f971-3f7a-4e9a-8671-51a8acb7bcc8")
					state.SetAttribute(ctx, path.Root("instance_id"), "97073250-8cad-46c3-8424-6258ac0b3731")

					return &state
				}(),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			SetAndLogStateFields(ctx, tt.args.diags, tt.args.state, tt.args.values)

			if tt.args.diags.HasError() != tt.want.hasError {
				t.Errorf("TestSetAndLogStateFields() error count = %v, hasErr %v", tt.args.diags.ErrorsCount(), tt.want.hasError)
			}

			diff := cmp.Diff(tt.args.state, tt.want.state)
			if diff != "" {
				t.Fatalf("Data does not match: %s", diff)
			}
		})
	}
}

func TestJoin(t *testing.T) {
	tests := []struct {
		name  string
		parts []types.String
		want  types.String
	}{
		{name: "non-empty list", parts: []types.String{types.StringValue("foo"), types.StringValue("bar"), types.StringValue("baz")}, want: types.StringValue("foo,bar,baz")},
		{name: "empty list", parts: []types.String{}, want: types.StringValue("")},
		{name: "single element list", parts: []types.String{types.StringValue("foo")}, want: types.StringValue("foo")},
		{name: "list with empty elements", parts: []types.String{types.StringValue("foo"), types.StringNull(), types.StringValue("baz")}, want: types.StringValue("foo,baz")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Join(",", tt.parts...); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Join() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCoalesce(t *testing.T) {
	var (
		foo  = types.StringValue("foo")
		bar  = types.StringValue("bar")
		baz  = types.StringValue("baz")
		null = types.StringNull()
	)

	tests := []struct {
		name string
		vals []attr.Value
		want attr.Value
	}{
		{name: "list with all defined elements", vals: []attr.Value{foo, bar, baz}, want: foo},
		{name: "empty list", vals: []attr.Value{}, want: nil},
		{name: "first element undefined", vals: []attr.Value{null, bar, baz}, want: bar},
		{name: "first and second element undefined", vals: []attr.Value{null, null, baz}, want: baz},
		{name: "all elements undefined", vals: []attr.Value{null, null, null}, want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if gotR := Coalesce(tt.vals...); !reflect.DeepEqual(gotR, tt.want) {
				t.Errorf("Coalesce() = %v, want %v", gotR, tt.want)
			}
		})
	}
}

func TestPrettyApiErr(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "normal error",
			err:  fmt.Errorf("a normal error"),
			want: "a normal error",
		},
		{
			name: "issue during json indenting",
			err: errors.Join(&oapierror.GenericOpenAPIError{
				StatusCode:   500,
				Body:         []byte("not json formated error"),
				ErrorMessage: "test none json error",
				Model:        nil,
			}),
			want: "test none json error, status code 500, Body:\nnot json formated error",
		},
		{
			name: "json formated error",
			err: errors.Join(&oapierror.GenericOpenAPIError{
				StatusCode:   500,
				Body:         []byte(`{"error":{"type": "test json format","msg":"a json formated test error"}}`),
				ErrorMessage: "test json error",
				Model:        nil,
			}),
			want: "test json error, status code 500, Body:\n{\n  \"error\": {\n    \"type\": \"test json format\",\n    \"msg\": \"a json formated test error\"\n  }\n}",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := PrettyApiErr(context.Background(), &diag.Diagnostics{}, tt.err)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("PrettyApiErr() = %v, want = %v", got, tt.want)
			}
		})
	}
}

func TestMap(t *testing.T) {
	type args[T any, U any] struct {
		input []T
		mapFn func(T) U
	}

	type testCase[T any, U any] struct {
		name string
		args args[T, U]
		want []U
	}

	tests := []testCase[string, *string]{
		{
			name: "default",
			args: args[string, *string]{
				input: []string{"foo", "bar"},
				mapFn: func(s string) *string {
					return new(s)
				},
			},
			want: []*string{new("foo"), new("bar")},
		},
		{
			name: "input slice is nil",
			args: args[string, *string]{
				input: nil,
				mapFn: func(s string) *string {
					return new(s)
				},
			},
			want: []*string{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Map(tt.args.input, tt.args.mapFn); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Map() = %v, want %v", got, tt.want)
			}
		})
	}
}
