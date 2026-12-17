package composite

import (
	"go/ast"
	"go/types"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

const analyzerName = "composite"

var Analyzer = &analysis.Analyzer{
	Name:     analyzerName,
	Doc:      "Enforces that struct literals always specify field keys",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	inspectNode := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	inspectNode.Preorder([]ast.Node{(*ast.CompositeLit)(nil)}, func(n ast.Node) {
		lit := n.(*ast.CompositeLit)
		if len(lit.Elts) == 0 {
			return
		}

		t := pass.TypesInfo.TypeOf(lit)
		if t == nil {
			return
		}
		if ptr, ok := t.(*types.Pointer); ok {
			t = ptr.Elem()
		}
		if _, ok := t.Underlying().(*types.Struct); !ok {
			return
		}

		// only the first occurence must be checked here since golang does not allow mixing keyed and positional arguments
		if len(lit.Elts) >= 1 {
			if _, ok := lit.Elts[0].(*ast.KeyValueExpr); !ok {
				pass.Reportf(lit.Pos(), "%s: struct literal must specify field keys", analyzerName)
				return
			}
		}
	})

	return nil, nil
}

func init() {
	register.Plugin(analyzerName, New)
}

func New(_ any) (register.LinterPlugin, error) { return &plugin{}, nil }

type plugin struct{}

func (*plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{Analyzer}, nil
}

func (*plugin) GetLoadMode() string { return register.LoadModeTypesInfo }
