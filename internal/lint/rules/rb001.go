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
// Rule documented in ARCHITECTURE section 3.4. TODO(ROADMAP 1.9): implement,
// add fixtures in testdata/lint/rb001, and record the measured difference in
// docs/lint-rules.md.
type RB001 struct{}

// ID returns the rule code.
func (RB001) ID() string { return "RB001" }

// Run reports unbounded loops. Draft: always returns nil.
func (RB001) Run(fset *token.FileSet, f *ast.File) []lint.Finding {
	return nil
}
