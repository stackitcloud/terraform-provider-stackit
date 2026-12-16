package tfprintmetadata

import (
	"go/ast"
	"go/types"
	"strings"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/stackitcloud/terraform-provider-stackit/tools/internal/lintutils"
)

const (
	analyzerName = "tfprintmetadata"
	targetPkg    = "github.com/stackitcloud/terraform-provider-stackit/stackit/internal/testutil"
	targetFunc   = "PrintMetadata"
)

var Analyzer = &analysis.Analyzer{
	Name:     analyzerName,
	Doc:      "Ensures testutil.PrintMetadata is always called as the first thing in all test cases starting with the name TestAcc",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	inspectNode := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	nodeFilter := []ast.Node{
		(*ast.FuncDecl)(nil),
	}

	inspectNode.Preorder(nodeFilter, func(n ast.Node) {
		funcDecl := n.(*ast.FuncDecl)

		if !isAccTestCase(funcDecl) {
			return
		}

		if funcDecl.Body == nil || len(funcDecl.Body.List) == 0 || !isFirstStmtPrintMetadata(funcDecl.Body.List[0], pass.TypesInfo) {
			pass.Reportf(
				funcDecl.Name.Pos(),
				"%s: testutil.PrintMetadata must be called as the first thing in %s",
				analyzerName,
				funcDecl.Name.Name,
			)
		}
	})

	return nil, nil
}

func isAccTestCase(fn *ast.FuncDecl) bool {
	if fn.Recv != nil {
		return false
	}
	return strings.HasPrefix(fn.Name.Name, "TestAcc")
}

func isFirstStmtPrintMetadata(stmt ast.Stmt, info *types.Info) bool {
	exprStmt, ok := stmt.(*ast.ExprStmt)
	if !ok {
		return false
	}

	call, ok := exprStmt.X.(*ast.CallExpr)
	if !ok {
		return false
	}

	return isPrintMetadataCall(call, info)
}

func isPrintMetadataCall(call *ast.CallExpr, info *types.Info) bool {
	if info != nil {
		pkgPath, calledFuncName := lintutils.GetCallInfo(call, info)
		if calledFuncName != "" {
			return calledFuncName == targetFunc && (pkgPath == targetPkg || strings.HasSuffix(pkgPath, "/testutil") || pkgPath == "testutil")
		}
	}

	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	if sel.Sel.Name != targetFunc {
		return false
	}
	ident, ok := sel.X.(*ast.Ident)
	return ok && ident.Name == "testutil"
}

func init() {
	register.Plugin(analyzerName, New)
}

func New(_ any) (register.LinterPlugin, error) {
	return &plugin{}, nil
}

type plugin struct{}

func (*plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{Analyzer}, nil
}

func (*plugin) GetLoadMode() string {
	return register.LoadModeSyntax
}
