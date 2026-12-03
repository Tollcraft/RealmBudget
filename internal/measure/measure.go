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
	StatusOver   = "over"
	StatusFailed = "failed"
)

// Call is one function call to measure. Setup calls run first, in order, and
// are not included in the measurement.
type Call struct {
	PackagePath string
	Function    string
	Args        []string
	Setup       []Call
}

// Measurement is the raw cost of a call, before any budget comparison.
type Measurement struct {
	Function     string
	GasUsed      int64
	StorageDelta int64
	StorageFee   int64
	// Status is pass or failed. over and unbudgeted are decided later, when
	// the measurement is compared against a budget.
	Status string
	// Error is the failure text when Status is failed.
	Error string
}

// Source measures one call. Implementations must be safe for sequential use.
type Source interface {
	Measure(ctx context.Context, call Call) (Measurement, error)
}

// GNOKEYSource measures with `gnokey maketx call -simulate only` (D1).
type GNOKEYSource struct {
	ChainID   string
	Remote    string
	Key       string
	GasWanted int64
	GasFee    string
}

// Measure runs the call in simulate-only mode and parses the receipt.
func (s *GNOKEYSource) Measure(ctx context.Context, call Call) (Measurement, error) {
	return Measurement{}, ErrNotImplemented
}

// ParseOutput reads GAS USED, STORAGE DELTA and STORAGE FEE from gnokey
// output. Fixtures in testdata/gnokey record the real format.
func ParseOutput(stdout string) (Measurement, error) {
	return Measurement{}, ErrNotImplemented
}
