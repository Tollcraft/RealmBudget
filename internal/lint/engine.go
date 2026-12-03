// Package lint walks .gno source, runs cost rules and returns sorted findings.
//
// A rule ships only with pass and fail fixtures and a measured gas difference
// (D8). The engine is a stub until ROADMAP 1.8.
package lint

import (
	"errors"
	"go/ast"
	"go/token"
)

// ErrNotImplemented marks scaffolding that later roadmap tasks replace.
var ErrNotImplemented = errors.New("lint: not implemented yet (ROADMAP 1.8)")

// Finding is one rule hit at one location. Findings are sorted by file, then
// line, then rule ID so output is deterministic.
type Finding struct {
	Rule    string `json:"rule"`
	File    string `json:"file"`
	Line    int    `json:"line"`
	Message string `json:"message"`
	Fix     string `json:"fix,omitempty"`
}

// Rule inspects one parsed file and returns findings. Rules are pure functions
// of the syntax tree: no I/O, no globals, deterministic order.
type Rule interface {
	ID() string
	Run(fset *token.FileSet, f *ast.File) []Finding
}

// Engine runs a set of rules over a set of files.
type Engine struct {
	Rules []Rule
}

// Run parses paths, skips test files (*_test.gno and *_filetest.gno), runs
// every rule and sorts the findings.
func (e *Engine) Run(paths []string) ([]Finding, error) {
	return nil, ErrNotImplemented
}
