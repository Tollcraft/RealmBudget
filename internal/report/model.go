// Package report holds the canonical report model, its JSON form, its hash and
// its Markdown rendering.
//
// Reported numbers must be byte identical for the same inputs
// (ARCHITECTURE_ESSENTIALS.md section 4), so the model deliberately has no
// timestamps and no map fields.
package report

import (
	"encoding/json"
	"errors"
)

// Schema identifies the report format. Bump it on breaking changes.
const Schema = "realmbudget/v1"

// HashPrefix marks the digest algorithm used in Report.Hash.
const HashPrefix = "sha256:"

// ErrNotImplemented marks scaffolding that later roadmap tasks replace.
var ErrNotImplemented = errors.New("report: not implemented yet (ROADMAP 1.6)")

// Status is the outcome of comparing one function against its budget.
type Status string

// Statuses recorded per function. The same strings travel on chain (D3).
const (
	StatusPass       Status = "pass"
	StatusOver       Status = "over"
	StatusUnbudgeted Status = "unbudgeted"
	StatusFailed     Status = "failed"
)

// Report is the artifact written by measure and read by check and publish.
type Report struct {
	Schema    string     `json:"schema"`
	Realm     Realm      `json:"realm"`
	Source    Source     `json:"source"`
	Tool      Tool       `json:"tool"`
	Functions []Function `json:"functions"`
	// Hash is the digest of the report with this field empty.
	Hash string `json:"hash,omitempty"`
}

// Realm identifies what was measured.
type Realm struct {
	Path       string `json:"path"`
	Name       string `json:"name"`
	PackageDir string `json:"package_dir,omitempty"`
}

// Source records where the numbers came from. Reports are never compared
// across sources.
type Source struct {
	Kind    string `json:"kind"`
	ChainID string `json:"chain_id"`
	Remote  string `json:"remote"`
}

// Tool records the version of the measuring toolchain.
type Tool struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Gno     string `json:"gno,omitempty"`
}

// Function is one measured function and its budget comparison.
type Function struct {
	Name         string `json:"name"`
	Status       Status `json:"status"`
	GasUsed      int64  `json:"gas_used"`
	StorageDelta int64  `json:"storage_delta"`
	StorageFee   int64  `json:"storage_fee"`
	// BudgetGas is nil when the function has no budget.
	BudgetGas *int64 `json:"budget_gas,omitempty"`
	Error     string `json:"error,omitempty"`
}

// CanonicalJSON returns the deterministic JSON form of a report with the hash
// field cleared, so the digest can be computed over the same bytes.
func CanonicalJSON(r Report) ([]byte, error) {
	cleared := r
	cleared.Hash = ""
	body, err := json.MarshalIndent(cleared, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(body, '\n'), nil
}

// Hash returns "sha256:" plus the hex digest of CanonicalJSON.
func Hash(r Report) (string, error) {
	return "", ErrNotImplemented
}

// Markdown renders the report for humans.
func Markdown(r Report) ([]byte, error) {
	return nil, ErrNotImplemented
}
