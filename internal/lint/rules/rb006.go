package rules

import (
	"go/ast"
	"go/token"

	"github.com/Tollcraft/RealmBudget/internal/lint"
)

// RB006 flags nested loops that both range over state, which makes cost
// quadratic.
//
// P2 and cut first (ROADMAP cut list item 2, task 1.10). Kept as a file so the
// rule list is visible, not because it is planned.
type RB006 struct{}

// ID returns the rule code.
func (RB006) ID() string { return "RB006" }

// Run reports nested state loops. Draft: always returns nil.
func (RB006) Run(fset *token.FileSet, f *ast.File) []lint.Finding {
	return nil
}
