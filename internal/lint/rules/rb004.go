package rules

import (
	"go/ast"
	"go/token"

	"github.com/Tollcraft/RealmBudget/internal/lint"
)

// RB004 flags append to a package-level slice with no length cap. The slice grows
// without bound and every later render pays for it.
//
// TODO(ROADMAP 1.9): implement, measure, and add fixtures.
type RB004 struct{}

// ID returns the rule code.
func (RB004) ID() string { return "RB004" }

// Run reports uncapped appends. Draft: always returns nil.
func (RB004) Run(fset *token.FileSet, f *ast.File) []lint.Finding {
	return nil
}
