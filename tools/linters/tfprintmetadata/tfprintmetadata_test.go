package tfprintmetadata

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzer(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), Analyzer, "github.com/stackitcloud/terraform-provider-stackit/stackit/tfprintmetadata")
}

func TestIsAccTestCase(t *testing.T) {
	tests := []struct {
		name     string
		src      string
		expected bool
	}{
		{
			name:     "Valid TestAcc function",
			src:      "package test; func TestAccExample(t *testing.T) {}",
			expected: true,
		},
		{
			name:     "Non-TestAcc function",
			src:      "package test; func TestExample(t *testing.T) {}",
			expected: false,
		},
		{
			name:     "Method starting with TestAcc",
			src:      "package test; func (s *Suite) TestAccExample(t *testing.T) {}",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, "", tt.src, 0)
			if err != nil {
				t.Fatalf("failed to parse src: %v", err)
			}
			fn := f.Decls[0].(*ast.FuncDecl)
			actual := isAccTestCase(fn)
			if actual != tt.expected {
				t.Errorf("isAccTestCase() = %v, want %v", actual, tt.expected)
			}
		})
	}
}

func TestIsFirstStmtPrintMetadata(t *testing.T) {
	tests := []struct {
		name     string
		src      string
		expected bool
	}{
		{
			name:     "First statement is testutil.PrintMetadata",
			src:      `package test; func TestAccFoo() { testutil.PrintMetadata(t, metadata); somethingElse() }`,
			expected: true,
		},
		{
			name:     "First statement is not testutil.PrintMetadata",
			src:      `package test; func TestAccFoo() { somethingElse(); testutil.PrintMetadata(t, metadata) }`,
			expected: false,
		},
		{
			name:     "First statement is non-call statement",
			src:      `package test; func TestAccFoo() { x := 1; testutil.PrintMetadata(t, metadata) }`,
			expected: false,
		},
		{
			name:     "Other package PrintMetadata",
			src:      `package test; func TestAccFoo() { otherpkg.PrintMetadata(t, metadata) }`,
			expected: false,
		},
		{
			name:     "testutil other function",
			src:      `package test; func TestAccFoo() { testutil.OtherFunc(t) }`,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, "", tt.src, 0)
			if err != nil {
				t.Fatalf("failed to parse src: %v", err)
			}
			fn := f.Decls[0].(*ast.FuncDecl)
			actual := isFirstStmtPrintMetadata(fn.Body.List[0], nil)
			if actual != tt.expected {
				t.Errorf("isFirstStmtPrintMetadata() = %v, want %v", actual, tt.expected)
			}
		})
	}
}
