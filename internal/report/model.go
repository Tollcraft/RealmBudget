// Package report holds the canonical report model, its JSON form, its hash and
// its Markdown rendering.
//
// The JSON shape follows ARCHITECTURE section 4.2. The hashed form has no
// timestamp, so the same inputs give the same bytes and the same hash, and a
// report can be committed and diffed (ARCHITECTURE 8).
package report

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

// CurrentSchema is the format version a new report starts with. An existing
// report's Schema field is what gets written and hashed: it is the single
// source of truth, so a report cannot silently claim another version.
const CurrentSchema = 1

// HashPrefix marks the digest algorithm used in Report.Hash.
const HashPrefix = "sha256:"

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

// payload builds the map that is marshalled. Maps marshal with sorted keys and
// slices keep their order, so the bytes are stable. The hash field is added
// only when withHash is set; it is never part of the hashed bytes. Optional
// fields reproduce the struct tags' omitempty: error and fix are present only
// when they are set.
func payload(r Report, withHash bool) map[string]any {
	calls := make([]map[string]any, 0, len(r.Calls))
	for _, c := range r.Calls {
		call := map[string]any{
			"name":    c.Name,
			"func":    c.Func,
			"gas":     c.Gas,
			"max_gas": c.MaxGas,
			"status":  string(c.Status),
		}
		if c.Error != "" {
			call["error"] = c.Error
		}
		calls = append(calls, call)
	}

	findings := make([]map[string]any, 0, len(r.Lint.Findings))
	for _, f := range r.Lint.Findings {
		finding := map[string]any{
			"rule":    f.Rule,
			"file":    f.File,
			"line":    f.Line,
			"message": f.Message,
		}
		if f.Fix != "" {
			finding["fix"] = f.Fix
		}
		findings = append(findings, finding)
	}

	body := map[string]any{
		"schema":       r.Schema,
		"tool_version": r.ToolVersion,
		"source":       r.Source,
		"realm":        r.Realm,
		"calls":        calls,
		"lint": map[string]any{
			"errors":   r.Lint.Errors,
			"warnings": r.Lint.Warnings,
			"findings": findings,
		},
	}
	if withHash {
		body["hash"] = r.Hash
	}
	return body
}

// CanonicalJSON returns the deterministic, hash-free JSON form of a report, so
// the digest can be computed over the same bytes. The format is compact, with
// sorted keys, fixed number formatting, UTF-8 and no trailing newline.
func CanonicalJSON(r Report) ([]byte, error) {
	body, err := json.Marshal(payload(r, false))
	if err != nil {
		return nil, fmt.Errorf("report: marshal canonical form: %w", err)
	}
	return body, nil
}

// Hash returns "sha256:" plus the hex digest of CanonicalJSON. The Report.Hash
// field is ignored, so a stored report can be checked after a field changed.
func Hash(r Report) (string, error) {
	body, err := CanonicalJSON(r)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(body)
	return HashPrefix + hex.EncodeToString(sum[:]), nil
}

// JSON returns the report document with its hash field, compact and with a
// trailing newline. Equal reports give equal bytes on every run.
func JSON(r Report) ([]byte, error) {
	hash, err := Hash(r)
	if err != nil {
		return nil, err
	}
	body, err := json.Marshal(payload(Report{
		Schema:      r.Schema,
		ToolVersion: r.ToolVersion,
		Source:      r.Source,
		Realm:       r.Realm,
		Calls:       r.Calls,
		Lint:        r.Lint,
		Hash:        hash,
	}, true))
	if err != nil {
		return nil, fmt.Errorf("report: marshal: %w", err)
	}
	return append(body, '\n'), nil
}

// Markdown renders the report for humans with the same fields and the same
// hash as JSON. Equal reports give equal bytes.
func Markdown(r Report) ([]byte, error) {
	hash, err := Hash(r)
	if err != nil {
		return nil, err
	}

	var b strings.Builder
	b.WriteString("# RealmBudget report\n\n")
	fmt.Fprintf(&b, "- Schema: %d\n", r.Schema)
	fmt.Fprintf(&b, "- Tool version: %s\n", r.ToolVersion)
	fmt.Fprintf(&b, "- Source: %s\n", r.Source)
	fmt.Fprintf(&b, "- Realm: %s\n", r.Realm)

	b.WriteString("\n## Calls\n\n")
	if len(r.Calls) == 0 {
		b.WriteString("No calls.\n")
	} else {
		b.WriteString("| Name | Function | Gas | Max gas | Status | Error |\n")
		b.WriteString("|------|----------|-----|---------|--------|-------|\n")
		for _, c := range r.Calls {
			fmt.Fprintf(&b, "| %s | %s | %d | %d | %s | %s |\n",
				cell(c.Name), cell(c.Func), c.Gas, c.MaxGas, cell(string(c.Status)), cell(c.Error))
		}
	}

	b.WriteString("\n## Lint\n\n")
	fmt.Fprintf(&b, "- Errors: %d\n", r.Lint.Errors)
	fmt.Fprintf(&b, "- Warnings: %d\n", r.Lint.Warnings)
	fmt.Fprintf(&b, "- Findings: %d\n", len(r.Lint.Findings))
	if len(r.Lint.Findings) > 0 {
		b.WriteString("\n| Rule | File | Line | Message | Fix |\n")
		b.WriteString("|------|------|------|---------|-----|\n")
		for _, f := range r.Lint.Findings {
			fmt.Fprintf(&b, "| %s | %s | %d | %s | %s |\n",
				cell(f.Rule), cell(f.File), f.Line, cell(f.Message), cell(f.Fix))
		}
	}

	b.WriteString("\n## Hash\n\n`")
	b.WriteString(hash)
	b.WriteString("`\n")
	return []byte(b.String()), nil
}

// cell makes a value safe inside a Markdown table cell: a pipe is escaped and
// a newline becomes a space, so user text cannot break the table.
func cell(value string) string {
	value = strings.ReplaceAll(value, "\\", "\\\\")
	value = strings.ReplaceAll(value, "|", "\\|")
	value = strings.ReplaceAll(value, "\r", " ")
	value = strings.ReplaceAll(value, "\n", " ")
	return value
}
