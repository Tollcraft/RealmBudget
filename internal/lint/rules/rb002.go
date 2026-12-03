package rules

import "github.com/Tollcraft/RealmBudget/internal/lint"

// RB002 flags large or growing data kept in a plain map where avl.Tree is
// cheaper to iterate and update at scale.
//
// TODO(ROADMAP 1.9): implement and measure. This is a cost flag, not a
// correctness flag; map iteration order is insertion order in Gno.
type RB002 struct{}

// ID returns the rule code.
func (RB002) ID() string { return "RB002" }

// Description returns the one line rule summary.
func (RB002) Description() string {
	return "large or growing collection in a map; avl.Tree is cheaper at scale"
}

// Check reports map-backed collections. Draft: always returns nil.
func (RB002) Check(file lint.File) []lint.Finding { return nil }
