package rules

import (
	"go/ast"
	"go/token"

	"github.com/Tollcraft/RealmBudget/internal/lint"
)

// RB003 flags string concatenation with +=, or the equivalent assignment, inside
// a loop. Each pass copies the accumulated string, so cost grows quadratically
// with input size.
//
// TODO(ROADMAP 1.9): implement, measure, and add fixtures.
type RB003 struct{}

// ID returns the rule code.
func (RB003) ID() string { return "RB003" }

// Run reports in-loop concatenation. Draft: always returns nil.
func (RB003) Run(fset *token.FileSet, f *ast.File) []lint.Finding {
	return nil
}
