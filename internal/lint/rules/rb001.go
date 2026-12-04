package rules

import (
	"go/ast"
	"go/token"

	"github.com/Tollcraft/RealmBudget/internal/lint"
)

// RB001 flags a `for range` over a package-level collection with no bound or
// pagination. Every iterator step over stored data costs gas, so the loop can
// grow until the call fails.
//
// Render is left to RB005 so one loop is not reported twice.
type RB001 struct{}

// ID returns the rule code.
func (RB001) ID() string { return "RB001" }

// Run reports unbounded loops over package-level state.
func (RB001) Run(fset *token.FileSet, f *ast.File) []lint.Finding {
	var findings []lint.Finding
	eachFunc(f, func(fn *ast.FuncDecl, vars map[string]ast.Expr) {
		if fn.Name.Name == "Render" {
			return
		}
		ast.Inspect(fn.Body, func(node ast.Node) bool {
			loop, ok := node.(*ast.RangeStmt)
			if !ok {
				return true
			}
			collection, ok := loop.X.(*ast.Ident)
			if !ok || !isCollection(vars[collection.Name]) {
				return true
			}
			findings = append(findings, finding(fset, loop, "RB001",
				"range over package-level state has no bound",
				"cap the iteration or page through the collection"))
			return true
		})
	})
	return findings
}
