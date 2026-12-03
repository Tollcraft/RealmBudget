// Package measure runs one scenario call and returns its gas and storage cost.
//
// One Source interface, one implementation (D1). The implementation is a stub
// until ROADMAP 1.4.
package measure

import (
	"context"
	"errors"
)

// ErrNotImplemented marks scaffolding that later roadmap tasks replace.
var ErrNotImplemented = errors.New("measure: not implemented yet (ROADMAP 1.4)")

// Status values recorded for a measured call.
const (
	StatusPass   = "pass"
	StatusFailed = "failed"
)

// Call is one named scenario from realmbudget.toml. Setup holds the names of
// earlier calls that must run first; setup calls are not part of the measured
// cost.
type Call struct {
	Name   string
	Func   string
	Args   []string
	Send   string
	MaxGas *int64
	Setup  []string
}

// Result is the raw cost of a call, before the budget comparison. A call that
// panics is still a Result, with Status failed and the gas it consumed when
// available (ARCHITECTURE section 8).
type Result struct {
	Name         string
	Func         string
	Gas          int64
	StorageDelta int64
	StorageFee   int64
	Status       string
	// Error is the failure text when Status is failed.
	Error string
}

// Source measures scenario calls. It exists so tests can fake the toolchain,
// not so several sources can ship (ARCHITECTURE section 3.3).
type Source interface {
	// Name identifies where the numbers were measured, for example "gnodev"
	// or "onyx-1". Reports never compare across sources.
	Name() string
	Measure(ctx context.Context, c Call) (Result, error)
}

// GNOKEYSource measures with `gnokey maketx call -simulate only` (D1).
type GNOKEYSource struct {
	SourceName string
	ChainID    string
	Remote     string
	Key        string
}

// Name returns the configured source name, defaulting to "gnodev".
func (s GNOKEYSource) Name() string {
	if s.SourceName != "" {
		return s.SourceName
	}
	return "gnodev"
}

// Measure runs the call in simulate-only mode and parses the receipt.
func (s GNOKEYSource) Measure(ctx context.Context, c Call) (Result, error) {
	return Result{}, ErrNotImplemented
}

// ParseOutput reads GAS USED, STORAGE DELTA and STORAGE FEE from gnokey
// output. Fixtures in testdata/gnokey record the real format.
func ParseOutput(stdout string) (Result, error) {
	return Result{}, ErrNotImplemented
}
