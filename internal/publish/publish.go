// Package publish turns a report summary into a gnokey call to budgetboard.
//
// Only per-call numbers and the report hash go on chain (D3). The CLI never
// touches private keys (D9); gnokey signs.
package publish

import (
	"errors"
)

// ErrNotImplemented marks scaffolding that later roadmap tasks replace.
var ErrNotImplemented = errors.New("publish: not implemented yet (ROADMAP 2.6)")

// Request is the payload published for one realm. It mirrors the Publish
// arguments in ARCHITECTURE section 4.4.
type Request struct {
	RealmPath   string
	ToolVersion string
	Source      string
	Funcs       []FuncCost
	LintErrors  int
	LintWarns   int
	ReportHash  string
}

// FuncCost is the on-chain form of one call result. Max of 0 means the call
// was unbudgeted.
type FuncCost struct {
	Name   string
	Gas    int64
	Max    int64
	Status string
}

// Plan is the command to run, built but not executed. Keeping the plan
// separate makes it testable without a chain.
type Plan struct {
	Key  string
	Args []string
}

// Build validates the request against the same limits the realm enforces and
// returns the `gnokey maketx call` plan for Publish.
func Build(req Request, chainID string, remote string, key string) (Plan, error) {
	return Plan{}, ErrNotImplemented
}
