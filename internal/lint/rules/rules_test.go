package rules

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"testing"

	"github.com/Tollcraft/RealmBudget/internal/lint"
)

func findingsFor(t *testing.T, rule lint.Rule, path string) []lint.Finding {
	t.Helper()
	fset := token.NewFileSet()
	parsed, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	return rule.Run(fset, parsed)
}

func TestRuleFixtures(t *testing.T) {
	tests := []struct {
		name string
		rule lint.Rule
		dir  string
	}{
		{"RB001", RB001{}, "rb001"},
		{"RB004", RB004{}, "rb004"},
		{"RB005", RB005{}, "rb005"},
	}
	for _, test := range tests {
		pass := filepath.Join("..", "..", "..", "testdata", "lint", test.dir, "pass.gno")
		if got := findingsFor(t, test.rule, pass); len(got) != 0 {
			t.Errorf("%s pass fixture has %d findings: %+v", test.name, len(got), got)
		}
		fail := filepath.Join("..", "..", "..", "testdata", "lint", test.dir, "fail.gno")
		got := findingsFor(t, test.rule, fail)
		if len(got) == 0 {
			t.Errorf("%s fail fixture has no findings", test.name)
		}
		for _, finding := range got {
			if finding.Rule != test.name {
				t.Errorf("%s finding rule = %q", test.name, finding.Rule)
			}
			if finding.Line == 0 {
				t.Errorf("%s finding has no line", test.name)
			}
			if finding.Fix == "" {
				t.Errorf("%s finding has no fix", test.name)
			}
		}
	}
}

func TestRB001SkipsRender(t *testing.T) {
	path := filepath.Join("..", "..", "..", "testdata", "lint", "rb005", "fail.gno")
	if got := findingsFor(t, RB001{}, path); len(got) != 0 {
		t.Errorf("RB001 reported the Render fixture: %+v", got)
	}
}

func TestRB004SkipsInit(t *testing.T) {
	path := filepath.Join("..", "..", "..", "testdata", "lint", "rb004", "pass.gno")
	if got := findingsFor(t, RB004{}, path); len(got) != 0 {
		t.Errorf("RB004 reported a package append in init: %+v", got)
	}
}

func TestRB005SkipsBoundedRange(t *testing.T) {
	path := filepath.Join("..", "..", "..", "testdata", "lint", "rb005", "pass.gno")
	if got := findingsFor(t, RB005{}, path); len(got) != 0 {
		t.Errorf("RB005 reported a bounded Render: %+v", got)
	}
}
