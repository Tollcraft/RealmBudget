package rules

import "github.com/Tollcraft/RealmBudget/internal/lint"

// RB004 flags a stored collection that is read in full and then filtered in
// memory, where a narrower query or an index would cost less.
//
// TODO(ROADMAP 1.9): implement and measure.
type RB004 struct{}

// ID returns the rule code.
func (RB004) ID() string { return "RB004" }

// Description returns the one line rule summary.
func (RB004) Description() string {
	return "whole stored collection scanned before filtering"
}

// Check reports full scans. Draft: always returns nil.
func (RB004) Check(file lint.File) []lint.Finding { return nil }
