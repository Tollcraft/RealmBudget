package lint

import (
	"go/ast"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// dummyRule returns one finding per parsed file, with no file or rule set, so
// the engine has to fill both in.
type dummyRule struct {
	id string
}

func (d dummyRule) ID() string { return d.id }

func (d dummyRule) Run(fset *token.FileSet, f *ast.File) []Finding {
	return []Finding{{Line: 1, Message: "dummy finding"}}
}

func writeFile(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
	return path
}

func TestEngineWalksAndSkipsTests(t *testing.T) {
	dir := t.TempDir()
	a := writeFile(t, dir, "a.gno", "package a\n")
	b := writeFile(t, dir, "b.gno", "package b\n")
	writeFile(t, dir, "a_test.gno", "this is deliberately not Go\n")
	writeFile(t, dir, "a_filetest.gno", "also not Go\n")
	writeFile(t, dir, "notes.txt", "not source\n")

	engine := &Engine{Rules: []Rule{dummyRule{id: "RB000"}}}
	got, err := engine.Run([]string{dir})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("findings = %d, want 2: %+v", len(got), got)
	}
	if got[0].File != a || got[1].File != b {
		t.Errorf("files = %q, %q; want %q, %q", got[0].File, got[1].File, a, b)
	}
	for _, finding := range got {
		if finding.Rule != "RB000" {
			t.Errorf("rule = %q, want RB000", finding.Rule)
		}
		if finding.Line != 1 {
			t.Errorf("line = %d, want 1", finding.Line)
		}
	}
}

func TestEngineSortsByFileLineRule(t *testing.T) {
	dir := t.TempDir()
	a := writeFile(t, dir, "a.gno", "package a\n")
	b := writeFile(t, dir, "b.gno", "package b\n")

	engine := &Engine{Rules: []Rule{
		dummyRule{id: "RB002"},
		dummyRule{id: "RB001"},
	}}
	got, err := engine.Run([]string{dir})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(got) != 4 {
		t.Fatalf("findings = %d, want 4", len(got))
	}
	want := []struct {
		file string
		rule string
	}{
		{a, "RB001"}, {a, "RB002"}, {b, "RB001"}, {b, "RB002"},
	}
	for i, w := range want {
		if got[i].File != w.file || got[i].Rule != w.rule {
			t.Errorf("finding %d = %s %s, want %s %s", i, got[i].File, got[i].Rule, w.file, w.rule)
		}
	}
}

func TestEngineParsesASingleFile(t *testing.T) {
	dir := t.TempDir()
	a := writeFile(t, dir, "a.gno", "package a\n")
	engine := &Engine{Rules: []Rule{dummyRule{id: "RB000"}}}
	got, err := engine.Run([]string{a})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(got) != 1 || got[0].File != a {
		t.Fatalf("findings = %+v, want one for %s", got, a)
	}
}

func TestEngineIgnoresTestFilePassedDirectly(t *testing.T) {
	dir := t.TempDir()
	testFile := writeFile(t, dir, "a_test.gno", "not Go\n")
	engine := &Engine{Rules: []Rule{dummyRule{id: "RB000"}}}
	got, err := engine.Run([]string{testFile})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("findings = %+v, want none", got)
	}
}

func TestEngineParseErrorNamesTheFile(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "broken.gno", "package\n")
	engine := &Engine{Rules: []Rule{dummyRule{id: "RB000"}}}
	_, err := engine.Run([]string{dir})
	if err == nil {
		t.Fatal("Run succeeded on invalid source")
	}
	if !strings.Contains(err.Error(), "broken.gno") {
		t.Errorf("error = %q, want the file name", err)
	}
}

func TestEngineMissingPath(t *testing.T) {
	engine := &Engine{Rules: []Rule{dummyRule{id: "RB000"}}}
	if _, err := engine.Run([]string{filepath.Join(t.TempDir(), "absent")}); err == nil {
		t.Fatal("Run succeeded on a missing path")
	}
}

// TestEngineDummyRuleOverSample runs a rule over the sample realm, which is
// the roadmap 1.8 acceptance check. The sample gains real code in 1.11.
func TestEngineDummyRuleOverSample(t *testing.T) {
	engine := &Engine{Rules: []Rule{dummyRule{id: "RB000"}}}
	got, err := engine.Run([]string{filepath.Join("..", "..", "examples", "sample-realm-bad")})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("findings = %d, want 1: %+v", len(got), got)
	}
	if !strings.HasSuffix(got[0].File, "realm.gno") {
		t.Errorf("file = %q, want the sample realm", got[0].File)
	}
}
