package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Tollcraft/RealmBudget/internal/config"
	"github.com/Tollcraft/RealmBudget/internal/measure"
)

// TestRunMeasureRecordsOverBudget proves measure is a recorder, not a gate: a
// call over its budget is printed and exits 0, while check would exit 1.
func TestRunMeasureRecordsOverBudget(t *testing.T) {
	source := &fakeSource{
		name:    "gnodev",
		results: []measure.Result{{Name: "Increment", Func: "Increment", Gas: 900000, Status: measure.StatusPass}},
	}
	var stdout, stderr bytes.Buffer

	code := runMeasure(context.Background(), sampleConfig(100000), source, "text", "", &stdout, &stderr)
	if code != exitPass {
		t.Fatalf("exit = %d, want %d; stderr=%s", code, exitPass, stderr.String())
	}
	if want := "Increment over 900000/100000"; !strings.Contains(stdout.String(), want) {
		t.Errorf("output does not contain %q:\n%s", want, stdout.String())
	}
}

// TestRunMeasureWritesReportFile proves --output writes the same canonical JSON
// that publish reads, with the hash the board stores.
func TestRunMeasureWritesReportFile(t *testing.T) {
	source := &fakeSource{
		name:    "gnodev",
		results: []measure.Result{{Name: "Increment", Func: "Increment", Gas: 100000, Status: measure.StatusPass}},
	}
	path := filepath.Join(t.TempDir(), "report.json")
	var stdout, stderr bytes.Buffer

	code := runMeasure(context.Background(), sampleConfig(150000), source, "json", path, &stdout, &stderr)
	if code != exitPass {
		t.Fatalf("exit = %d, want %d; stderr=%s", code, exitPass, stderr.String())
	}

	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read report: %v", err)
	}
	if !strings.Contains(string(body), `"hash":"sha256:`) {
		t.Errorf("report file has no hash:\n%s", body)
	}
	if !strings.Contains(string(body), `"realm":"gno.land/r/example/counter"`) {
		t.Errorf("report file has the wrong realm:\n%s", body)
	}
	if strings.TrimSpace(stdout.String()) != strings.TrimSpace(string(body)) {
		t.Errorf("stdout and the report file differ:\nstdout=%s\nfile=%s", stdout.String(), body)
	}
}

// TestRunMeasureFailedCallExitsOne proves a call with no measurement exits 1
// even though measure does not gate on budgets: there is no number to record.
func TestRunMeasureFailedCallExitsOne(t *testing.T) {
	source := &fakeSource{
		name: "gnodev",
		results: []measure.Result{{
			Name:   "Increment",
			Func:   "Increment",
			Gas:    2821647,
			Status: measure.StatusFailed,
			Error:  "error: bad input",
		}},
	}
	var stdout, stderr bytes.Buffer

	code := runMeasure(context.Background(), sampleConfig(150000), source, "text", "", &stdout, &stderr)
	if code != exitViolation {
		t.Fatalf("exit = %d, want %d; stderr=%s", code, exitViolation, stderr.String())
	}
	if want := "Increment failed 2821647/150000 error: bad input"; !strings.Contains(stdout.String(), want) {
		t.Errorf("output does not contain %q:\n%s", want, stdout.String())
	}
}

// TestRunMeasureRejectsUnknownFormat proves a bad format is a config error and
// is rejected before the scenario runs.
func TestRunMeasureRejectsUnknownFormat(t *testing.T) {
	source := &fakeSource{name: "gnodev"}
	var stdout, stderr bytes.Buffer

	code := runMeasure(context.Background(), sampleConfig(150000), source, "yaml", "", &stdout, &stderr)
	if code != exitConfig {
		t.Fatalf("exit = %d, want %d", code, exitConfig)
	}
	if source.scenarios != 0 {
		t.Errorf("Run called %d times for a bad format, want 0", source.scenarios)
	}
}

// TestRunMeasureMarkdown proves markdown is available, as the usage text says.
func TestRunMeasureMarkdown(t *testing.T) {
	source := &fakeSource{
		name:    "gnodev",
		results: []measure.Result{{Name: "Increment", Func: "Increment", Gas: 100000, Status: measure.StatusPass}},
	}
	var stdout, stderr bytes.Buffer

	code := runMeasure(context.Background(), sampleConfig(150000), source, "markdown", "", &stdout, &stderr)
	if code != exitPass {
		t.Fatalf("exit = %d, want %d; stderr=%s", code, exitPass, stderr.String())
	}
	if !strings.Contains(stdout.String(), "|") {
		t.Errorf("markdown output has no table:\n%s", stdout.String())
	}
}

// TestRunMeasureNodeErrorExitsEnv proves a node failure keeps the environment
// exit code, so a caller never reads it as a budget failure.
func TestRunMeasureNodeErrorExitsEnv(t *testing.T) {
	source := &fakeSource{name: "gnodev", err: context.DeadlineExceeded}
	var stdout, stderr bytes.Buffer

	code := runMeasure(context.Background(), sampleConfig(150000), source, "text", "", &stdout, &stderr)
	if code != exitEnv {
		t.Fatalf("exit = %d, want %d", code, exitEnv)
	}
}

// TestRunMeasureRefusesSendAndSetup proves measure never broadcasts: a call
// with a send amount or a setup step is refused before the source runs.
func TestRunMeasureRefusesSendAndSetup(t *testing.T) {
	cases := []struct {
		name string
		edit func(*config.Call)
	}{
		{"send", func(c *config.Call) { c.Send = "10ugnot" }},
		{"setup", func(c *config.Call) { c.Setup = []string{"Increment"} }},
	}
	for _, tc := range cases {
		cfg := sampleConfig(150000)
		tc.edit(&cfg.Calls[0])
		source := &fakeSource{
			name:    "gnodev",
			results: []measure.Result{{Name: "Increment", Func: "Increment", Gas: 100000, Status: measure.StatusPass}},
		}
		var stdout, stderr bytes.Buffer
		code := runMeasure(context.Background(), cfg, source, "text", "", &stdout, &stderr)
		if code != exitConfig {
			t.Errorf("%s: exit = %d, want %d; stderr=%s", tc.name, code, exitConfig, stderr.String())
		}
		if source.scenarios != 0 {
			t.Errorf("%s: source ran %d times, want 0", tc.name, source.scenarios)
		}
		if !strings.Contains(stderr.String(), "never sends") {
			t.Errorf("%s: stderr does not explain the refusal: %s", tc.name, stderr.String())
		}
	}
}
