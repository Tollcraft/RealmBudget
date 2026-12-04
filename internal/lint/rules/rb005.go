package rules

import (
	"go/ast"
	"go/token"

	"github.com/Tollcraft/RealmBudget/internal/lint"
)

// RB005 flags a Render that iterates a whole package collection with no paging.
// Render cost grows with the collection until the page fails to load.
type RB005 struct{}

// ID returns the rule code.
func (RB005) ID() string { return "RB005" }

// Run reports unpaged rendering.
func (RB005) Run(fset *token.FileSet, f *ast.File) []lint.Finding {
	var findings []lint.Finding
	eachFunc(f, func(fn *ast.FuncDecl, vars map[string]ast.Expr) {
		if fn.Name.Name != "Render" {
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
			findings = append(findings, finding(fset, loop, "RB005",
				"Render ranges over all package state without paging",
				"limit Render output to a page of the collection"))
			return true
		})
	})
	return findings
}
