package rules

import "github.com/Tollcraft/RealmBudget/internal/lint"

// RB001 flags unbounded loops over stored data. Each iterator step over state
// costs gas, so a loop whose bound comes from storage can grow without limit.
//
// TODO(ROADMAP 1.9): implement, add fixtures in testdata/lint/rb001, record the
// measured difference in docs/lint-rules.md.
type RB001 struct{}

// ID returns the rule code.
func (RB001) ID() string { return "RB001" }

// Description returns the one line rule summary.
func (RB001) Description() string {
	return "loop bound is not a constant; iteration over stored data costs gas per step"
}

// Check reports unbounded loops. Draft: always returns nil.
func (RB001) Check(file lint.File) []lint.Finding { return nil }
