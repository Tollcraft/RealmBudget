// Package lint walks .gno source, runs cost rules and returns sorted findings.
//
// A rule ships only with pass and fail fixtures and a measured gas difference
// (D8). The engine is a stub until ROADMAP 1.8.
package lint

import (
	"errors"
)

// ErrNotImplemented marks scaffolding that later roadmap tasks replace.
var ErrNotImplemented = errors.New("lint: not implemented yet (ROADMAP 1.8)")

// Severity is how strongly a finding should be treated.
type Severity string

// Severity levels.
const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
)

// Finding is one rule hit at one location.
type Finding struct {
	Rule     string   `json:"rule"`
	Severity Severity `json:"severity"`
	File     string   `json:"file"`
	Line     int      `json:"line"`
	Message  string   `json:"message"`
}

// File is one parsed source file handed to rules.
type File struct {
	Path   string
	Source []byte
}

// Rule inspects a file and returns findings. Rules are pure: no I/O, no
// globals, deterministic order.
type Rule interface {
	ID() string
	Description() string
	Check(file File) []Finding
}

// Engine runs a set of rules over a set of files.
type Engine struct {
	Rules []Rule
}

// Run walks paths, skips test files, runs every rule and sorts findings by
// file, then line, then rule ID.
func (e *Engine) Run(paths []string) ([]Finding, error) {
	return nil, ErrNotImplemented
}
