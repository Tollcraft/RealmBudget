package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Tollcraft/RealmBudget/internal/config"
	"github.com/Tollcraft/RealmBudget/internal/lint"
	"github.com/Tollcraft/RealmBudget/internal/measure"
	"github.com/Tollcraft/RealmBudget/internal/report"
)

type fakeSource struct {
	name      string
	results   []measure.Result
	err       error
	scenario  measure.Scenario
	scenarios int
}

func (f *fakeSource) Name() string { return f.name }

func (f *fakeSource) Measure(context.Context, measure.Call) (measure.Result, error) {
	return measure.Result{}, errors.New("fakeSource: Measure is not used by check")
}

func (f *fakeSource) Run(_ context.Context, scenario measure.Scenario) ([]measure.Result, error) {
	f.scenario = scenario
	f.scenarios++
	return f.results, f.err
}

func maxGas(value int64) *int64 {
	return &value
}

func sampleConfig(max int64) *config.Config {
	return &config.Config{
		Realm: config.Realm{
			Path: "gno.land/r/example/counter",
			Dir:  "../../testdata/live-realm",
		},
		Calls: []config.Call{{
			Name:   "Increment",
			Func:   "Increment",
			MaxGas: maxGas(max),
		}},
	}
}

func TestRunCheckPasses(t *testing.T) {
	source := &fakeSource{
		name:    "gnodev",
		results: []measure.Result{{Name: "Increment", Func: "Increment", Gas: 100000, Status: measure.StatusPass}},
	}
	var stdout, stderr bytes.Buffer

	code := runCheck(context.Background(), sampleConfig(150000), source, "text", &stdout, &stderr)
	if code != exitPass {
		t.Fatalf("exit = %d, want %d; stderr=%s", code, exitPass, stderr.String())
	}
	if want := "Increment pass 100000/150000"; !strings.Contains(stdout.String(), want) {
		t.Errorf("output does not contain %q:\n%s", want, stdout.String())
	}
	if source.scenarios != 1 {
		t.Errorf("Run called %d times, want 1", source.scenarios)
	}
	if got := source.scenario.Calls[0].MaxGas; got == nil || *got != 150000 {
		t.Errorf("scenario max gas = %v, want 150000", got)
	}
}

func TestRunCheckOverExitsOne(t *testing.T) {
	source := &fakeSource{
		name:    "gnodev",
		results: []measure.Result{{Name: "Increment", Func: "Increment", Gas: 200000, Status: measure.StatusPass}},
	}
	var stdout, stderr bytes.Buffer

	code := runCheck(context.Background(), sampleConfig(150000), source, "text", &stdout, &stderr)
	if code != exitViolation {
		t.Fatalf("exit = %d, want %d", code, exitViolation)
	}
	if want := "Increment over 200000/150000"; !strings.Contains(stdout.String(), want) {
		t.Errorf("output does not contain %q:\n%s", want, stdout.String())
	}
}

func TestRunCheckFailedCallExitsOne(t *testing.T) {
	source := &fakeSource{
		name:    "gnodev",
		results: []measure.Result{{Name: "Increment", Func: "Increment", Status: measure.StatusFailed, Error: "panicked"}},
	}
	var stdout, stderr bytes.Buffer

	code := runCheck(context.Background(), sampleConfig(150000), source, "text", &stdout, &stderr)
	if code != exitViolation {
		t.Fatalf("exit = %d, want %d", code, exitViolation)
	}
	if !strings.Contains(stdout.String(), "panicked") {
		t.Errorf("output does not contain the error:\n%s", stdout.String())
	}
}

func TestRunCheckLintFindingExitsOne(t *testing.T) {
	dir := t.TempDir()
	writeLintSource(t, dir, "realm.gno", lintFailSource)
	cfg := sampleConfig(150000)
	cfg.Realm.Dir = dir
	source := &fakeSource{
		name:    "gnodev",
		results: []measure.Result{{Name: "Increment", Func: "Increment", Gas: 100000, Status: measure.StatusPass}},
	}
	var stdout, stderr bytes.Buffer

	if code := runCheck(context.Background(), cfg, source, "json", &stdout, &stderr); code != exitViolation {
		t.Fatalf("exit = %d, want %d; stderr=%s", code, exitViolation, stderr.String())
	}
	if !strings.Contains(stdout.String(), `"rule":"RB001"`) {
		t.Errorf("report does not carry the finding:\n%s", stdout.String())
	}
	if !strings.Contains(stdout.String(), `"errors":1`) {
		t.Errorf("report does not count the lint error:\n%s", stdout.String())
	}
}

func TestRunCheckLintNeverOnlyReports(t *testing.T) {
	dir := t.TempDir()
	writeLintSource(t, dir, "realm.gno", lintFailSource)
	cfg := sampleConfig(150000)
	cfg.Realm.Dir = dir
	cfg.Lint.FailOn = "never"
	source := &fakeSource{
		name:    "gnodev",
		results: []measure.Result{{Name: "Increment", Func: "Increment", Gas: 100000, Status: measure.StatusPass}},
	}
	var stdout, stderr bytes.Buffer

	if code := runCheck(context.Background(), cfg, source, "json", &stdout, &stderr); code != exitPass {
		t.Fatalf("exit = %d, want %d; stderr=%s", code, exitPass, stderr.String())
	}
	if !strings.Contains(stdout.String(), `"rule":"RB001"`) {
		t.Errorf("report does not carry the finding:\n%s", stdout.String())
	}
}

func TestRunCheckUnbudgetedExitsOne(t *testing.T) {
	cfg := &config.Config{
		Realm: config.Realm{
			Path: "gno.land/r/example/counter",
			Dir:  "../../testdata/live-realm",
		},
		Calls: []config.Call{{Name: "Increment", Func: "Increment"}},
	}
	source := &fakeSource{
		name:    "gnodev",
		results: []measure.Result{{Name: "Increment", Func: "Increment", Gas: 1, Status: measure.StatusPass}},
	}
	var stdout, stderr bytes.Buffer

	if code := runCheck(context.Background(), cfg, source, "text", &stdout, &stderr); code != exitViolation {
		t.Fatalf("exit = %d, want %d; stderr=%s", code, exitViolation, stderr.String())
	}
	if want := "Increment unbudgeted 1/0"; !strings.Contains(stdout.String(), want) {
		t.Errorf("output does not contain %q:\n%s", want, stdout.String())
	}
}

func TestRunCheckMissingResultExitsThree(t *testing.T) {
	source := &fakeSource{name: "gnodev"}
	var stdout, stderr bytes.Buffer

	code := runCheck(context.Background(), sampleConfig(150000), source, "text", &stdout, &stderr)
	if code != exitEnv {
		t.Fatalf("exit = %d, want %d", code, exitEnv)
	}
	if !strings.Contains(stderr.String(), "Increment") {
		t.Errorf("stderr does not name the call:\n%s", stderr.String())
	}
}

func TestRunCheckNodeErrorExitsThree(t *testing.T) {
	source := &fakeSource{name: "gnodev", err: errors.New("node is down")}
	var stdout, stderr bytes.Buffer

	code := runCheck(context.Background(), sampleConfig(150000), source, "text", &stdout, &stderr)
	if code != exitEnv {
		t.Fatalf("exit = %d, want %d", code, exitEnv)
	}
	if !strings.Contains(stderr.String(), "node is down") {
		t.Errorf("stderr does not carry the error:\n%s", stderr.String())
	}
}

func TestRunCheckJSON(t *testing.T) {
	source := &fakeSource{
		name:    "gnodev",
		results: []measure.Result{{Name: "Increment", Func: "Increment", Gas: 100000, Status: measure.StatusPass}},
	}
	var stdout, stderr bytes.Buffer

	if code := runCheck(context.Background(), sampleConfig(150000), source, "json", &stdout, &stderr); code != exitPass {
		t.Fatalf("exit = %d, want %d; stderr=%s", code, exitPass, stderr.String())
	}
	var got report.Report
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal JSON: %v\n%s", err, stdout.String())
	}
	if got.Schema != report.CurrentSchema {
		t.Errorf("schema = %d, want %d", got.Schema, report.CurrentSchema)
	}
	if got.Realm != "gno.land/r/example/counter" {
		t.Errorf("realm = %q", got.Realm)
	}
	if len(got.Calls) != 1 || got.Calls[0].Status != report.StatusPass {
		t.Errorf("calls = %+v", got.Calls)
	}
	if got.Hash == "" {
		t.Error("JSON has no hash")
	}
}

func TestRunCheckMarkdown(t *testing.T) {
	source := &fakeSource{
		name:    "gnodev",
		results: []measure.Result{{Name: "Increment", Func: "Increment", Gas: 100000, Status: measure.StatusPass}},
	}
	var stdout, stderr bytes.Buffer

	if code := runCheck(context.Background(), sampleConfig(150000), source, "markdown", &stdout, &stderr); code != exitPass {
		t.Fatalf("exit = %d, want %d; stderr=%s", code, exitPass, stderr.String())
	}
	if !strings.Contains(stdout.String(), "# RealmBudget report") {
		t.Errorf("Markdown does not have the report heading:\n%s", stdout.String())
	}
}

func TestRunCheckUnknownFormatExitsTwo(t *testing.T) {
	source := &fakeSource{
		name:    "gnodev",
		results: []measure.Result{{Name: "Increment", Func: "Increment", Gas: 1, Status: measure.StatusPass}},
	}
	var stdout, stderr bytes.Buffer

	if code := runCheck(context.Background(), sampleConfig(150000), source, "yaml", &stdout, &stderr); code != exitConfig {
		t.Fatalf("exit = %d, want %d", code, exitConfig)
	}
}

func writeLintSource(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
}

func writeLintConfig(t *testing.T, dir, failOn string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "realmbudget.toml")
	body := `[realm]
path = "gno.land/r/myname/myrealm"
dir = "` + dir + `"

[node]
source = "gnodev"
remote = "http://127.0.0.1:26657"
chain_id = "dev"
key = "dev"

[[call]]
name = "Increment"
func = "Increment"
max_gas = 2000000

[lint]
fail_on = "` + failOn + `"
`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return path
}

const lintFailSource = `package fixture

var items = []string{"a", "b"}

func Sum() int {
	total := 0
	for _, item := range items {
		total += len(item)
	}
	return total
}
`

const lintPassSource = `package fixture

func Sum(items []string) int {
	total := 0
	for _, item := range items {
		total += len(item)
	}
	return total
}
`

func TestRunLintFailsOnFinding(t *testing.T) {
	dir := t.TempDir()
	writeLintSource(t, dir, "realm.gno", lintFailSource)
	configPath := writeLintConfig(t, dir, "error")

	var stdout, stderr bytes.Buffer
	if code := runLintCommand(configPath, "", "text", &stdout, &stderr); code != exitViolation {
		t.Fatalf("exit = %d, want %d; stderr=%s", code, exitViolation, stderr.String())
	}
	if !strings.Contains(stdout.String(), "RB001") {
		t.Errorf("stdout does not name the rule:\n%s", stdout.String())
	}
	if !strings.Contains(stdout.String(), "realm.gno") {
		t.Errorf("stdout does not name the file:\n%s", stdout.String())
	}
}

func TestRunLintCleanExitsZero(t *testing.T) {
	dir := t.TempDir()
	writeLintSource(t, dir, "realm.gno", lintPassSource)
	configPath := writeLintConfig(t, dir, "error")

	var stdout, stderr bytes.Buffer
	if code := runLintCommand(configPath, "", "text", &stdout, &stderr); code != exitPass {
		t.Fatalf("exit = %d, want %d; stderr=%s", code, exitPass, stderr.String())
	}
	if stdout.String() != "" {
		t.Errorf("stdout = %q, want empty", stdout.String())
	}
}

func TestRunLintNeverOnlyReports(t *testing.T) {
	dir := t.TempDir()
	writeLintSource(t, dir, "realm.gno", lintFailSource)
	configPath := writeLintConfig(t, dir, "never")

	var stdout, stderr bytes.Buffer
	if code := runLintCommand(configPath, "", "text", &stdout, &stderr); code != exitPass {
		t.Fatalf("exit = %d, want %d; stderr=%s", code, exitPass, stderr.String())
	}
	if !strings.Contains(stdout.String(), "RB001") {
		t.Errorf("stdout does not report the finding:\n%s", stdout.String())
	}
}

func TestRunLintDirectoryArgumentWins(t *testing.T) {
	clean := t.TempDir()
	writeLintSource(t, clean, "realm.gno", lintPassSource)
	configPath := writeLintConfig(t, clean, "error")

	bad := t.TempDir()
	writeLintSource(t, bad, "realm.gno", lintFailSource)

	var stdout, stderr bytes.Buffer
	if code := runLintCommand(configPath, bad, "text", &stdout, &stderr); code != exitViolation {
		t.Fatalf("exit = %d, want %d; stderr=%s", code, exitViolation, stderr.String())
	}
}

func TestRunLintJSON(t *testing.T) {
	dir := t.TempDir()
	writeLintSource(t, dir, "realm.gno", lintFailSource)
	configPath := writeLintConfig(t, dir, "error")

	var stdout, stderr bytes.Buffer
	if code := runLintCommand(configPath, "", "json", &stdout, &stderr); code != exitViolation {
		t.Fatalf("exit = %d, want %d; stderr=%s", code, exitViolation, stderr.String())
	}
	var got struct {
		Findings []lint.Finding `json:"findings"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, stdout.String())
	}
	if len(got.Findings) != 1 {
		t.Fatalf("findings = %+v, want one", got.Findings)
	}
	finding := got.Findings[0]
	if finding.Rule != "RB001" || !strings.HasSuffix(finding.File, "realm.gno") || finding.Line == 0 {
		t.Errorf("finding = %+v, want RB001 in realm.gno with a line", finding)
	}
}

func TestRunLintJSONEmptyFindings(t *testing.T) {
	dir := t.TempDir()
	writeLintSource(t, dir, "realm.gno", lintPassSource)
	configPath := writeLintConfig(t, dir, "error")

	var stdout, stderr bytes.Buffer
	if code := runLintCommand(configPath, "", "json", &stdout, &stderr); code != exitPass {
		t.Fatalf("exit = %d, want %d; stderr=%s", code, exitPass, stderr.String())
	}
	// An empty slice, not null, so a CI consumer can iterate without a guard.
	if got := strings.TrimSpace(stdout.String()); got != `{"findings":[]}` {
		t.Errorf("stdout = %q, want an empty findings array", got)
	}
}

func TestRunLintBadConfigExitsTwo(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := runLintCommand(filepath.Join(t.TempDir(), "absent.toml"), "", "text", &stdout, &stderr); code != exitConfig {
		t.Fatalf("exit = %d, want %d", code, exitConfig)
	}
}

func TestRunLintUnknownFormatExitsTwo(t *testing.T) {
	dir := t.TempDir()
	writeLintSource(t, dir, "realm.gno", lintPassSource)
	configPath := writeLintConfig(t, dir, "error")

	var stdout, stderr bytes.Buffer
	if code := runLintCommand(configPath, "", "yaml", &stdout, &stderr); code != exitConfig {
		t.Fatalf("exit = %d, want %d", code, exitConfig)
	}
}

// captureRun calls run with stdout and stderr redirected to temporary files,
// because run writes to os.Stdout and os.Stderr directly.
func captureRun(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	dir := t.TempDir()
	stdoutFile, err := os.CreateTemp(dir, "stdout")
	if err != nil {
		t.Fatalf("stdout file: %v", err)
	}
	stderrFile, err := os.CreateTemp(dir, "stderr")
	if err != nil {
		t.Fatalf("stderr file: %v", err)
	}
	oldStdout, oldStderr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = stdoutFile, stderrFile
	code := run(args)
	os.Stdout, os.Stderr = oldStdout, oldStderr
	if err := stdoutFile.Close(); err != nil {
		t.Fatalf("close stdout: %v", err)
	}
	if err := stderrFile.Close(); err != nil {
		t.Fatalf("close stderr: %v", err)
	}
	stdout, err := os.ReadFile(stdoutFile.Name())
	if err != nil {
		t.Fatalf("read stdout: %v", err)
	}
	stderr, err := os.ReadFile(stderrFile.Name())
	if err != nil {
		t.Fatalf("read stderr: %v", err)
	}
	return code, string(stdout), string(stderr)
}

func TestRunInitWritesValidConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "realmbudget.toml")

	code, stdout, stderr := captureRun(t, "init", "--config", path)
	if code != exitPass {
		t.Fatalf("exit = %d, want %d; stderr=%s", code, exitPass, stderr)
	}
	if !strings.Contains(stdout, path) {
		t.Errorf("stdout = %q, want it to name %s", stdout, path)
	}
	// The whole point of init is a file that loads without edits.
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("the written file does not validate: %v", err)
	}
	if cfg.Realm.Path == "" || len(cfg.Calls) == 0 {
		t.Errorf("the written file has no realm path or no calls: %+v", cfg)
	}
	if cfg.Lint.FailOn == "" {
		t.Error("the written file has no lint policy")
	}
}

func TestRunInitJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "realmbudget.toml")

	code, stdout, stderr := captureRun(t, "init", "--config="+path, "--format=json")
	if code != exitPass {
		t.Fatalf("exit = %d, want %d; stderr=%s", code, exitPass, stderr)
	}
	var got struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, stdout)
	}
	if got.Path != path {
		t.Errorf("path = %q, want %q", got.Path, path)
	}
	if _, err := config.Load(path); err != nil {
		t.Errorf("the written file does not validate: %v", err)
	}
}

func TestRunInitRefusesToOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "realmbudget.toml")
	const existing = "# keep me\n"
	if err := os.WriteFile(path, []byte(existing), 0o644); err != nil {
		t.Fatal(err)
	}

	code, _, stderr := captureRun(t, "init", "--config", path)
	if code != exitConfig {
		t.Fatalf("exit = %d, want %d; stderr=%s", code, exitConfig, stderr)
	}
	if !strings.Contains(stderr, "already exists") {
		t.Errorf("stderr = %q, want it to say the file exists", stderr)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != existing {
		t.Errorf("init changed an existing file: %q", data)
	}
}

func TestRunVersion(t *testing.T) {
	code, stdout, stderr := captureRun(t, "version")
	if code != exitPass {
		t.Fatalf("exit = %d, want %d; stderr=%s", code, exitPass, stderr)
	}
	if !strings.HasPrefix(stdout, "realmbudget ") || !strings.Contains(stdout, "go go") {
		t.Errorf("stdout = %q, want the version and the Go toolchain", stdout)
	}
}

func TestRunVersionJSON(t *testing.T) {
	code, stdout, stderr := captureRun(t, "version", "--format=json")
	if code != exitPass {
		t.Fatalf("exit = %d, want %d; stderr=%s", code, exitPass, stderr)
	}
	var got struct {
		ToolVersion string `json:"tool_version"`
		GoVersion   string `json:"go_version"`
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, stdout)
	}
	if got.ToolVersion == "" || !strings.HasPrefix(got.GoVersion, "go") {
		t.Errorf("output = %+v, want a tool version and a go version", got)
	}
}

func TestRunVersionUnknownFormatExitsTwo(t *testing.T) {
	code, _, stderr := captureRun(t, "version", "--format=yaml")
	if code != exitConfig {
		t.Fatalf("exit = %d, want %d; stderr=%s", code, exitConfig, stderr)
	}
}

func TestRunNoArgsShowsUsage(t *testing.T) {
	code, stdout, stderr := captureRun(t)
	if code != exitConfig {
		t.Fatalf("exit = %d, want %d", code, exitConfig)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want empty", stdout)
	}
	if !strings.Contains(stderr, "Usage:") {
		t.Errorf("stderr does not show usage: %q", stderr)
	}
}

func TestRunUnknownCommand(t *testing.T) {
	code, _, stderr := captureRun(t, "frobnicate")
	if code != exitConfig {
		t.Fatalf("exit = %d, want %d", code, exitConfig)
	}
	if !strings.Contains(stderr, `unknown command "frobnicate"`) {
		t.Errorf("stderr = %q", stderr)
	}
	if !strings.Contains(stderr, "Usage:") {
		t.Errorf("stderr does not show usage: %q", stderr)
	}
}

func TestRunBadFlagExitsTwo(t *testing.T) {
	code, _, stderr := captureRun(t, "check", "--not-a-flag")
	if code != exitConfig {
		t.Fatalf("exit = %d, want %d", code, exitConfig)
	}
	if !strings.Contains(stderr, "flag provided but not defined") {
		t.Errorf("stderr = %q", stderr)
	}
}

func TestSplitCommand(t *testing.T) {
	tests := []struct {
		args    []string
		command string
		rest    []string
	}{
		{[]string{"check", "--format=json", "--config", "x.toml"}, "check", []string{"--format=json", "--config", "x.toml"}},
		{[]string{"--verbose", "version"}, "version", []string{"--verbose"}},
		{[]string{"--config=x.toml"}, "", []string{"--config=x.toml"}},
		{nil, "", []string{}},
	}
	for _, test := range tests {
		command, rest := splitCommand(test.args)
		if command != test.command {
			t.Errorf("splitCommand(%q) command = %q, want %q", test.args, command, test.command)
		}
		if len(rest) != len(test.rest) {
			t.Fatalf("splitCommand(%q) rest = %q, want %q", test.args, rest, test.rest)
		}
		for i := range rest {
			if rest[i] != test.rest[i] {
				t.Errorf("splitCommand(%q) rest[%d] = %q, want %q", test.args, i, rest[i], test.rest[i])
			}
		}
	}
}
