package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/Tollcraft/RealmBudget/internal/config"
	"github.com/Tollcraft/RealmBudget/internal/exec"
	"github.com/Tollcraft/RealmBudget/internal/publish"
	"github.com/Tollcraft/RealmBudget/internal/report"
)

func writeReport(t *testing.T, r report.Report) string {
	t.Helper()
	data, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "report.json")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func publishConfig(t *testing.T, dir string) string {
	t.Helper()
	body := `[realm]
path = "gno.land/r/example/counter"
dir = "` + dir + `"

[node]
source = "gnodev"
remote = "http://127.0.0.1:26657"
chain_id = "dev"
key = "mykey"

[board]
path = "gno.land/r/deployer/budgetboard"

[[call]]
name = "Increment"
func = "Increment"
max_gas = 150000

[lint]
fail_on = "error"
`
	path := filepath.Join(t.TempDir(), "realmbudget.toml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRunPublishMissingReportExitsTwo(t *testing.T) {
	dir := t.TempDir()
	cfgPath := publishConfig(t, dir)
	var stdout, stderr bytes.Buffer
	code := runPublishCommand(context.Background(), cfgPath, "text", 0, false, "", &stdout, &stderr)
	if code != exitConfig {
		t.Fatalf("exit = %d, want %d", code, exitConfig)
	}
}

func TestRunPublishBadConfigExitsTwo(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := runPublishCommand(context.Background(), filepath.Join(t.TempDir(), "absent.toml"), "text", 0, false, "x", &stdout, &stderr)
	if code != exitConfig {
		t.Fatalf("exit = %d, want %d", code, exitConfig)
	}
}

func TestRunPublishUnknownFormatExitsTwo(t *testing.T) {
	dir := t.TempDir()
	cfgPath := publishConfig(t, dir)
	reportPath := writeReport(t, report.Report{Schema: report.CurrentSchema, Realm: "gno.land/r/example/counter"})
	var stdout, stderr bytes.Buffer
	code := runPublishCommand(context.Background(), cfgPath, "yaml", 0, false, reportPath, &stdout, &stderr)
	if code != exitConfig {
		t.Fatalf("exit = %d, want %d", code, exitConfig)
	}
}

func TestRunPublishMissingBoardExitsTwo(t *testing.T) {
	dir := t.TempDir()
	body := `[realm]
path = "gno.land/r/example/counter"
dir = "` + dir + `"

[node]
source = "gnodev"
remote = "http://127.0.0.1:26657"
chain_id = "dev"
key = "mykey"

[[call]]
name = "Increment"
func = "Increment"
max_gas = 150000

[lint]
fail_on = "error"
`
	cfgPath := filepath.Join(t.TempDir(), "realmbudget.toml")
	os.WriteFile(cfgPath, []byte(body), 0o600)
	reportPath := writeReport(t, report.Report{Schema: report.CurrentSchema, Realm: "gno.land/r/example/counter"})
	var stdout, stderr bytes.Buffer
	code := runPublishCommand(context.Background(), cfgPath, "text", 0, false, reportPath, &stdout, &stderr)
	if code != exitConfig {
		t.Fatalf("exit = %d, want %d; stderr=%s", code, exitConfig, stderr.String())
	}
}

func TestRunPublishBadReportExitsTwo(t *testing.T) {
	dir := t.TempDir()
	cfgPath := publishConfig(t, dir)
	bad := filepath.Join(t.TempDir(), "report.json")
	os.WriteFile(bad, []byte("{not json"), 0o600)
	var stdout, stderr bytes.Buffer
	code := runPublishCommand(context.Background(), cfgPath, "text", 0, false, bad, &stdout, &stderr)
	if code != exitConfig {
		t.Fatalf("exit = %d, want %d", code, exitConfig)
	}
}

func TestRunPublishSuccess(t *testing.T) {
	dir := t.TempDir()
	cfg, err := config.Load(publishConfig(t, dir))
	if err != nil {
		t.Fatal(err)
	}
	r := report.Report{
		Schema:      report.CurrentSchema,
		ToolVersion: "0.1.0",
		Source:      "gnodev",
		Realm:       "gno.land/r/example/counter",
		Calls: []report.Call{
			{Name: "Increment", Func: "Increment", Gas: 100000, MaxGas: 150000, Status: report.StatusPass},
		},
		Lint: report.Lint{Errors: 0, Warnings: 2},
	}
	req, err := publish.FromReport(r)
	if err != nil {
		t.Fatal(err)
	}
	opts := publish.Options{
		BoardPath: cfg.Board.Path,
		ChainID:   cfg.Node.ChainID,
		Remote:    cfg.Node.Remote,
		Key:       cfg.Node.Key,
	}
	plan, err := publish.Build(req, opts)
	if err != nil {
		t.Fatal(err)
	}
	runner := &exec.Fake{Responses: []exec.Output{{Stdout: []byte("ok\nOK!\n"), ExitCode: 0}}}
	var stdout, stderr bytes.Buffer
	code := runPublishWithRunner(context.Background(), cfg, req, plan, "text", false, runner, nil, &stdout, &stderr)
	if code != exitPass {
		t.Fatalf("exit = %d, want %d; stderr=%s stdout=%s", code, exitPass, stderr.String(), stdout.String())
	}
	if !bytes.Contains(stdout.Bytes(), []byte("published gno.land/r/example/counter")) {
		t.Errorf("stdout missing published line: %s", stdout.String())
	}
	if !bytes.Contains(stdout.Bytes(), []byte("ok")) {
		t.Errorf("stdout missing gnokey output: %s", stdout.String())
	}
}

func TestRunPublishJSON(t *testing.T) {
	dir := t.TempDir()
	cfg, err := config.Load(publishConfig(t, dir))
	if err != nil {
		t.Fatal(err)
	}
	r := report.Report{
		Schema:      report.CurrentSchema,
		ToolVersion: "0.1.0",
		Source:      "gnodev",
		Realm:       "gno.land/r/example/counter",
		Calls:       []report.Call{{Name: "Increment", Func: "Increment", Gas: 100000, MaxGas: 150000, Status: report.StatusPass}},
	}
	req, err := publish.FromReport(r)
	if err != nil {
		t.Fatal(err)
	}
	opts := publish.Options{
		BoardPath: cfg.Board.Path,
		ChainID:   cfg.Node.ChainID,
		Remote:    cfg.Node.Remote,
		Key:       cfg.Node.Key,
	}
	plan, err := publish.Build(req, opts)
	if err != nil {
		t.Fatal(err)
	}
	runner := &exec.Fake{Responses: []exec.Output{{Stdout: []byte("ok\nOK!\n"), ExitCode: 0}}}
	var stdout, stderr bytes.Buffer
	if code := runPublishWithRunner(context.Background(), cfg, req, plan, "json", false, runner, nil, &stdout, &stderr); code != exitPass {
		t.Fatalf("exit = %d, want %d; stderr=%s", code, exitPass, stderr.String())
	}
	var got publishOutput
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatalf("stdout is not one JSON document: %v\n%s", err, stdout.String())
	}
	if got.Realm != req.RealmPath || got.Board != cfg.Board.Path || got.ReportHash != req.ReportHash {
		t.Errorf("output = %+v, want realm %s, board %s, hash %s", got, req.RealmPath, cfg.Board.Path, req.ReportHash)
	}
}

func TestRunPublishChainErrorExitsThree(t *testing.T) {
	dir := t.TempDir()
	cfg, _ := config.Load(publishConfig(t, dir))
	r := report.Report{Schema: report.CurrentSchema, Realm: "gno.land/r/example/counter", Calls: []report.Call{{Name: "Increment", Status: report.StatusPass}}}
	req, _ := publish.FromReport(r)
	opts := publish.Options{BoardPath: cfg.Board.Path, ChainID: cfg.Node.ChainID, Remote: cfg.Node.Remote, Key: cfg.Node.Key}
	plan, _ := publish.Build(req, opts)
	runner := &exec.Fake{Responses: []exec.Output{{Stdout: []byte("error: bad\n"), ExitCode: 0}}}
	var stdout, stderr bytes.Buffer
	code := runPublishWithRunner(context.Background(), cfg, req, plan, "text", false, runner, nil, &stdout, &stderr)
	if code != exitViolation {
		t.Fatalf("exit = %d, want %d", code, exitViolation)
	}
}

func TestRunPublishRunnerErrorExitsThree(t *testing.T) {
	dir := t.TempDir()
	cfg, _ := config.Load(publishConfig(t, dir))
	r := report.Report{Schema: report.CurrentSchema, Realm: "gno.land/r/example/counter", Calls: []report.Call{{Name: "Increment", Status: report.StatusPass}}}
	req, _ := publish.FromReport(r)
	opts := publish.Options{BoardPath: cfg.Board.Path, ChainID: cfg.Node.ChainID, Remote: cfg.Node.Remote, Key: cfg.Node.Key}
	plan, _ := publish.Build(req, opts)
	runner := &exec.Fake{Errs: []error{context.DeadlineExceeded}}
	var stdout, stderr bytes.Buffer
	code := runPublishWithRunner(context.Background(), cfg, req, plan, "text", false, runner, nil, &stdout, &stderr)
	if code != exitEnv {
		t.Fatalf("exit = %d, want %d", code, exitEnv)
	}
}

func TestRunPublishNonZeroExitExitsThree(t *testing.T) {
	dir := t.TempDir()
	cfg, _ := config.Load(publishConfig(t, dir))
	r := report.Report{Schema: report.CurrentSchema, Realm: "gno.land/r/example/counter", Calls: []report.Call{{Name: "Increment", Status: report.StatusPass}}}
	req, _ := publish.FromReport(r)
	opts := publish.Options{BoardPath: cfg.Board.Path, ChainID: cfg.Node.ChainID, Remote: cfg.Node.Remote, Key: cfg.Node.Key}
	plan, _ := publish.Build(req, opts)
	runner := &exec.Fake{Responses: []exec.Output{{Stdout: []byte(""), Stderr: []byte("boom"), ExitCode: 1}}}
	var stdout, stderr bytes.Buffer
	code := runPublishWithRunner(context.Background(), cfg, req, plan, "text", false, runner, nil, &stdout, &stderr)
	if code != exitEnv {
		t.Fatalf("exit = %d, want %d", code, exitEnv)
	}
}

func TestRunPublishEndToEndCommand(t *testing.T) {
	dir := t.TempDir()
	cfgPath := publishConfig(t, dir)
	r := report.Report{
		Schema:      report.CurrentSchema,
		ToolVersion: "0.1.0",
		Source:      "gnodev",
		Realm:       "gno.land/r/example/counter",
		Calls:       []report.Call{{Name: "Increment", Func: "Increment", Gas: 100000, MaxGas: 150000, Status: report.StatusPass}},
	}
	reportPath := writeReport(t, r)
	// runPublishCommand uses OSRunner (real gnokey), so it will fail with exit 3.
	// We only check that config/report parsing succeeds far enough to reach the runner.
	var stdout, stderr bytes.Buffer
	code := runPublishCommand(context.Background(), cfgPath, "text", 0, false, reportPath, &stdout, &stderr)
	if code != exitEnv {
		t.Fatalf("exit = %d, want %d (runner missing); stderr=%s", code, exitEnv, stderr.String())
	}
}
