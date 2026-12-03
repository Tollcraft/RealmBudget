package rules

import (
	"go/ast"
	"go/token"

	"github.com/Tollcraft/RealmBudget/internal/lint"
)

// RB002 flags a package-level map used as persistent state. The docs advise
// tree-backed indexes for large or growing data. Map iteration order is
// insertion order, so this is a cost flag, not a correctness flag.
//
// TODO(ROADMAP 1.9): implement, measure, and add fixtures.
type RB002 struct{}

// ID returns the rule code.
func (RB002) ID() string { return "RB002" }

// Run reports map-backed state. Draft: always returns nil.
func (RB002) Run(fset *token.FileSet, f *ast.File) []lint.Finding {
	return nil
}
