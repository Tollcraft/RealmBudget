package report

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// update rewrites the golden files from the real output. Run it once after a
// deliberate format change: go test ./internal/report -update
var update = flag.Bool("update", false, "rewrite the golden report files")

func example() Report {
	return Report{
		Schema:      CurrentSchema,
		ToolVersion: "0.1.0",
		Source:      "gnodev",
		Realm:       "gno.land/r/example/counter",
		Calls: []Call{
			{Name: "Increment", Func: "Increment", Gas: 1678077, MaxGas: 1900000, Status: StatusPass},
			{Name: "Add", Func: "Add", Gas: 1687932, MaxGas: 1700000, Status: StatusOver},
			{Name: "Burn", Func: "Burn", Gas: 0, MaxGas: 0, Status: StatusFailed, Error: "insufficient balance"},
		},
		Lint: Lint{
			Errors:   0,
			Warnings: 1,
			Findings: []Finding{{
				Rule:    "RB001",
				File:    "realm/counter.gno",
				Line:    12,
				Message: "loop over stored state has no bound",
				Fix:     "page the loop with a validated limit",
			}},
		},
	}
}

// TestGolden compares both renderings with the recorded files. The files are
// recorded from this test with -update, never typed by hand.
func TestGolden(t *testing.T) {
	jsonPath := filepath.Join("..", "..", "testdata", "reports", "example.json")
	markdownPath := filepath.Join("..", "..", "testdata", "reports", "example.md")

	r := example()
	gotJSON, err := JSON(r)
	if err != nil {
		t.Fatalf("JSON: %v", err)
	}
	gotMarkdown, err := Markdown(r)
	if err != nil {
		t.Fatalf("Markdown: %v", err)
	}

	if *update {
		if err := os.MkdirAll(filepath.Dir(jsonPath), 0o755); err != nil {
			t.Fatalf("create golden directory: %v", err)
		}
		if err := os.WriteFile(jsonPath, gotJSON, 0o644); err != nil {
			t.Fatalf("write %s: %v", jsonPath, err)
		}
		if err := os.WriteFile(markdownPath, gotMarkdown, 0o644); err != nil {
			t.Fatalf("write %s: %v", markdownPath, err)
		}
		return
	}

	wantJSON, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatalf("read %s: %v (run go test ./internal/report -update)", jsonPath, err)
	}
	if !bytes.Equal(gotJSON, wantJSON) {
		t.Errorf("JSON does not match %s\n--- got ---\n%s\n--- want ---\n%s", jsonPath, gotJSON, wantJSON)
	}

	wantMarkdown, err := os.ReadFile(markdownPath)
	if err != nil {
		t.Fatalf("read %s: %v (run go test ./internal/report -update)", markdownPath, err)
	}
	if !bytes.Equal(gotMarkdown, wantMarkdown) {
		t.Errorf("Markdown does not match %s\n--- got ---\n%s\n--- want ---\n%s",
			markdownPath, gotMarkdown, wantMarkdown)
	}
}

// TestOutputRepeats is the roadmap 1.6 acceptance criterion: equal reports
// give byte-identical output on repeat runs.
func TestOutputRepeats(t *testing.T) {
	firstJSON, err := JSON(example())
	if err != nil {
		t.Fatalf("first JSON: %v", err)
	}
	secondJSON, err := JSON(example())
	if err != nil {
		t.Fatalf("second JSON: %v", err)
	}
	if !bytes.Equal(firstJSON, secondJSON) {
		t.Fatalf("JSON differs between runs:\n%s\n%s", firstJSON, secondJSON)
	}

	firstMarkdown, err := Markdown(example())
	if err != nil {
		t.Fatalf("first Markdown: %v", err)
	}
	secondMarkdown, err := Markdown(example())
	if err != nil {
		t.Fatalf("second Markdown: %v", err)
	}
	if !bytes.Equal(firstMarkdown, secondMarkdown) {
		t.Fatalf("Markdown differs between runs:\n%s\n%s", firstMarkdown, secondMarkdown)
	}
}

// TestSchemaFieldWins checks that Report.Schema, not the package constant, is
// written and hashed: a report with another schema prints that schema and has
// a different digest.
func TestSchemaFieldWins(t *testing.T) {
	want, err := Hash(example())
	if err != nil {
		t.Fatalf("Hash of the sample: %v", err)
	}

	r := example()
	r.Schema = CurrentSchema + 1
	body, err := JSON(r)
	if err != nil {
		t.Fatalf("JSON: %v", err)
	}
	var document struct {
		Schema int `json:"schema"`
	}
	if err := json.Unmarshal(body, &document); err != nil {
		t.Fatalf("unmarshal JSON: %v", err)
	}
	if document.Schema != r.Schema {
		t.Errorf("JSON schema = %d, Report.Schema = %d", document.Schema, r.Schema)
	}

	markdown, err := Markdown(r)
	if err != nil {
		t.Fatalf("Markdown: %v", err)
	}
	if want := fmt.Sprintf("- Schema: %d", r.Schema); !strings.Contains(string(markdown), want) {
		t.Errorf("Markdown does not contain %q:\n%s", want, markdown)
	}

	got, err := Hash(r)
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	if got == want {
		t.Error("Hash did not change when Schema changed")
	}
}

// TestHash checks that the JSON's hash is the same digest Hash returns, that
// the stored Hash field does not change the digest, and that editing a hashed
// field does change it.
func TestHash(t *testing.T) {
	r := example()
	want, err := Hash(r)
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}

	body, err := JSON(r)
	if err != nil {
		t.Fatalf("JSON: %v", err)
	}
	var document struct {
		Hash string `json:"hash"`
	}
	if err := json.Unmarshal(body, &document); err != nil {
		t.Fatalf("unmarshal JSON: %v", err)
	}
	if document.Hash != want {
		t.Errorf("JSON hash = %q, Hash = %q", document.Hash, want)
	}

	stored := r
	stored.Hash = "sha256:0000"
	got, err := Hash(stored)
	if err != nil {
		t.Fatalf("Hash with a stored hash: %v", err)
	}
	if got != want {
		t.Errorf("stored Hash changed the digest: %q against %q", got, want)
	}

	edited := r
	edited.Calls[0].Gas++
	got, err = Hash(edited)
	if err != nil {
		t.Fatalf("Hash after an edit: %v", err)
	}
	if got == want {
		t.Error("Hash did not change after a hashed field changed")
	}
}
