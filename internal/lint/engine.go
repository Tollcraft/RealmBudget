package lint

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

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
//
// A path may be a directory, which is walked for .gno files, or a .gno file.
// A non-source file passed directly is ignored. Findings are sorted by file,
// line, rule ID and message so two runs over the same tree match exactly.
func (e *Engine) Run(paths []string) ([]Finding, error) {
	var files []string
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			return nil, fmt.Errorf("lint: %w", err)
		}
		if !info.IsDir() {
			if isSource(path) {
				files = append(files, path)
			}
			continue
		}
		err = filepath.Walk(path, func(current string, currentInfo os.FileInfo, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if currentInfo.IsDir() || !isSource(current) {
				return nil
			}
			files = append(files, current)
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("lint: walk %s: %w", path, err)
		}
	}
	sort.Strings(files)

	var findings []Finding
	for _, file := range files {
		fset := token.NewFileSet()
		parsed, err := parser.ParseFile(fset, file, nil, 0)
		if err != nil {
			return nil, fmt.Errorf("lint: parse %s: %w", file, err)
		}
		for _, rule := range e.Rules {
			for _, finding := range rule.Run(fset, parsed) {
				if finding.File == "" {
					finding.File = file
				}
				if finding.Rule == "" {
					finding.Rule = rule.ID()
				}
				findings = append(findings, finding)
			}
		}
	}

	sort.SliceStable(findings, func(i, j int) bool {
		a, b := findings[i], findings[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		if a.Rule != b.Rule {
			return a.Rule < b.Rule
		}
		return a.Message < b.Message
	})
	return findings, nil
}

// isSource reports whether path is a non-test .gno file.
func isSource(path string) bool {
	if !strings.HasSuffix(path, ".gno") {
		return false
	}
	if strings.HasSuffix(path, "_test.gno") || strings.HasSuffix(path, "_filetest.gno") {
		return false
	}
	return true
}
