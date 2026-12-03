package rules

import "github.com/Tollcraft/RealmBudget/internal/lint"

// RB003 flags string concatenation inside a loop. Each append copies the
// growing string, so cost rises quadratically with input size.
//
// TODO(ROADMAP 1.9): implement and measure.
type RB003 struct{}

// ID returns the rule code.
func (RB003) ID() string { return "RB003" }

// Description returns the one line rule summary.
func (RB003) Description() string {
	return "string concatenation inside a loop copies the accumulated string each pass"
}

// Check reports in-loop concatenation. Draft: always returns nil.
func (RB003) Check(file lint.File) []lint.Finding { return nil }
