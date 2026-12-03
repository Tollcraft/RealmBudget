package rules

import (
	"go/ast"
	"go/token"

	"github.com/Tollcraft/RealmBudget/internal/lint"
)

// RB005 flags a Render that iterates a whole collection with no paging. Render
// cost grows with the collection until the page fails to load.
//
// TODO(ROADMAP 1.9): implement, measure, and add fixtures.
type RB005 struct{}

// ID returns the rule code.
func (RB005) ID() string { return "RB005" }

// Run reports unpaged rendering. Draft: always returns nil.
func (RB005) Run(fset *token.FileSet, f *ast.File) []lint.Finding {
	return nil
}
