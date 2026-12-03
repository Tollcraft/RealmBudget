package rules

import "github.com/Tollcraft/RealmBudget/internal/lint"

// RB006 flags repeated reads of the same stored value inside one call.
//
// P2 and cut first (ROADMAP cut list item 2, task 1.10). Kept as a file so the
// rule list is visible, not because it is planned.
type RB006 struct{}

// ID returns the rule code.
func (RB006) ID() string { return "RB006" }

// Description returns the one line rule summary.
func (RB006) Description() string {
	return "same stored value read more than once in one call"
}

// Check reports repeated reads. Draft: always returns nil.
func (RB006) Check(file lint.File) []lint.Finding { return nil }
