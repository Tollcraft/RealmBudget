package rules

import (
	"go/ast"
	"go/token"

	"github.com/Tollcraft/RealmBudget/internal/lint"
)

// RB004 flags append to a package-level slice with no length cap. The slice grows
// without bound and every later render pays for it.
type RB004 struct{}

// ID returns the rule code.
func (RB004) ID() string { return "RB004" }

// Run reports uncapped appends.
func (RB004) Run(fset *token.FileSet, f *ast.File) []lint.Finding {
	var findings []lint.Finding
	seen := map[int]bool{}
	eachFunc(f, func(fn *ast.FuncDecl, vars map[string]ast.Expr) {
		// init runs once at load, so a fixed setup loop there is not the
		// per-call growth this rule is about.
		if fn.Name.Name == "init" {
			return
		}
		ast.Inspect(fn.Body, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}
			name, ok := call.Fun.(*ast.Ident)
			if !ok || name.Name != "append" {
				return true
			}
			target, ok := call.Args[0].(*ast.Ident)
			if !ok || !isSlice(vars[target.Name]) {
				return true
			}
			line := fset.Position(call.Pos()).Line
			if seen[line] {
				return true
			}
			seen[line] = true
			findings = append(findings, finding(fset, call, "RB004",
				"append grows package-level state without a length cap",
				"cap the length and reject or replace old entries"))
			return true
		})
	})
	return findings
}
