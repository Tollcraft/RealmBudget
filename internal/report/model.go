// Package report holds the canonical report model, its JSON form, its hash and
// its Markdown rendering.
//
// The JSON shape follows ARCHITECTURE section 4.2. The hashed form has no
// timestamp, so the same inputs give the same bytes and the same hash.
package report

import (
	"errors"
)

// Schema is the report format version.
const Schema = 1

// HashPrefix marks the digest algorithm used in Report.Hash.
const HashPrefix = "sha256:"

// ErrNotImplemented marks scaffolding that later roadmap tasks replace.
var ErrNotImplemented = errors.New("report: not implemented yet (ROADMAP 1.6)")

// Status is the outcome of comparing one call against its budget.
type Status string

// Statuses recorded per call. The same strings travel on chain (D3).
const (
	StatusPass       Status = "pass"
	StatusOver       Status = "over"
	StatusUnbudgeted Status = "unbudgeted"
	StatusFailed     Status = "failed"
)

// Report is the artifact written by measure and read by check and publish.
type Report struct {
	Schema      int    `json:"schema"`
	ToolVersion string `json:"tool_version"`
	Source      string `json:"source"`
	Realm       string `json:"realm"`
	Calls       []Call `json:"calls"`
	Lint        Lint   `json:"lint"`
	Hash        string `json:"hash,omitempty"`
}

// Call is one measured scenario and its budget comparison. MaxGas of 0 means
// the call had no budget.
type Call struct {
	Name   string `json:"name"`
	Func   string `json:"func"`
	Gas    int64  `json:"gas"`
	MaxGas int64  `json:"max_gas"`
	Status Status `json:"status"`
	Error  string `json:"error,omitempty"`
}

// Lint counts the findings that went into this report.
type Lint struct {
	Errors   int       `json:"errors"`
	Warnings int       `json:"warnings"`
	Findings []Finding `json:"findings"`
}

// Finding is one lint hit carried in the report.
type Finding struct {
	Rule    string `json:"rule"`
	File    string `json:"file"`
	Line    int    `json:"line"`
	Message string `json:"message"`
	Fix     string `json:"fix,omitempty"`
}

// CanonicalJSON returns the deterministic JSON form of a report with the hash
// field cleared, so the digest can be computed over the same bytes.
//
// TODO(ROADMAP 1.6): sorted keys, fixed number formatting and a trailing
// newline. The draft below is not canonical yet and must not be hashed.
func CanonicalJSON(r Report) ([]byte, error) {
	return nil, ErrNotImplemented
}

// Hash returns "sha256:" plus the hex digest of CanonicalJSON.
func Hash(r Report) (string, error) {
	return "", ErrNotImplemented
}

// Markdown renders the report for humans.
func Markdown(r Report) ([]byte, error) {
	return nil, ErrNotImplemented
}
