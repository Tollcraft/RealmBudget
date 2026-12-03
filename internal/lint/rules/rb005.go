package rules

import "github.com/Tollcraft/RealmBudget/internal/lint"

// RB005 flags state writes that happen before validation. A rejected call
// still pays for the write, and a panicking call loses the whole transaction
// cost.
//
// TODO(ROADMAP 1.9): implement and measure.
type RB005 struct{}

// ID returns the rule code.
func (RB005) ID() string { return "RB005" }

// Description returns the one line rule summary.
func (RB005) Description() string {
	return "state written before inputs are validated"
}

// Check reports early writes. Draft: always returns nil.
func (RB005) Check(file lint.File) []lint.Finding { return nil }
