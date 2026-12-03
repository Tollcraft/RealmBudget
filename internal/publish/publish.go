// Package publish turns a report summary into a gnokey call to budgetboard.
//
// Only per-function numbers and the report hash go on chain (D3). The CLI
// never touches private keys (D9); gnokey signs.
package publish

import (
	"errors"
)

// ErrNotImplemented marks scaffolding that later roadmap tasks replace.
var ErrNotImplemented = errors.New("publish: not implemented yet (ROADMAP 2.6)")

// Request is the payload published for one realm.
type Request struct {
	RealmPath string
	Hash      string
	Functions []FunctionCost
}

// FunctionCost is the on-chain form of one function result.
type FunctionCost struct {
	Name    string
	GasUsed int64
	Status  string
}

// Plan is the command to run, built but not executed. Keeping the plan
// separate makes it testable without a chain.
type Plan struct {
	Path string
	Args []string
}

// Build validates the request against the realm limits and returns the gnokey
// maketx call plan.
func Build(req Request, chainID string, remote string) (Plan, error) {
	return Plan{}, ErrNotImplemented
}
