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

// hasBreak reports whether a loop body contains a break. The check is syntactic:
// a conditional break still bounds the loop in the fixture pattern, and a loop
// with a break for another reason is not reported (a false negative is cheaper
// than a false positive).
func hasBreak(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(node ast.Node) bool {
		branch, ok := node.(*ast.BranchStmt)
		if ok && branch.Tok == token.BREAK {
			found = true
			return false
		}
		return true
	})
	return found
}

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
			// A break is the paging bound. This is a syntax check, so a
			// conditional break still counts; note that in the rule doc.
			if hasBreak(loop.Body) {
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
