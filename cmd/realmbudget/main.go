// Command realmbudget measures gas per call for Gno realms, enforces budgets,
// lints .gno source, and publishes a summary to the budgetboard realm.
//
// This package is wiring only. All behaviour lives in internal/.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"github.com/Tollcraft/RealmBudget/internal/check"
	"github.com/Tollcraft/RealmBudget/internal/config"
	"github.com/Tollcraft/RealmBudget/internal/exec"
	"github.com/Tollcraft/RealmBudget/internal/lint"
	lintrules "github.com/Tollcraft/RealmBudget/internal/lint/rules"
	"github.com/Tollcraft/RealmBudget/internal/measure"
	"github.com/Tollcraft/RealmBudget/internal/publish"
	"github.com/Tollcraft/RealmBudget/internal/report"
)

// versionString is the module version for a `go install`ed release, and the
// fixed tool version plus -dev for a local build.
func versionString() string {
	if bi, ok := debug.ReadBuildInfo(); ok {
		if v := bi.Main.Version; v != "" && v != "(devel)" {
			return v
		}
	}
	return toolVersion + "-dev"
}

// Exit codes are fixed by ARCHITECTURE_ESSENTIALS.md section 4.
const (
	exitPass      = 0
	exitViolation = 1
	exitConfig    = 2
	exitEnv       = 3
)

// toolVersion is reported in every report. The CLI adds -dev to it unless
// debug.ReadBuildInfo reports a tagged module version.
const toolVersion = "0.1.0"

const usage = `realmbudget: cost regression toolkit for Gno realms

Usage:
  realmbudget <command> [flags] [args]

Commands:
  init      Write a starter realmbudget.toml
  lint      Lint .gno source for cost problems (defaults to the configured dir)
  measure   Run the configured calls and print or write the report (no budget gate)
  check     Measure, compare against budgets and lint
  publish   Publish a report summary to the budgetboard realm
  version   Print the version and the detected toolchain versions

Global flags:
  --config   path to the budget file (default "realmbudget.toml")
  --format   output format: text or json; markdown is check only (default "text")
  --timeout  timeout for each external command (default 60s)
  --verbose  print progress to stderr
  --insecure-password-stdin
             let gnokey read the passphrase from stdin (opt-in; the
             program never reads or stores it)

Exit codes:
  0 pass, 1 budget or lint failure, 2 config error, 3 environment failure
`

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		fmt.Fprint(os.Stderr, usage)
		return exitConfig
	}

	command, rest := splitCommand(args)

	fs := flag.NewFlagSet("realmbudget", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	configPath := fs.String("config", "realmbudget.toml", "path to the budget file")
	format := fs.String("format", "text", "output format: text, json or markdown")
	timeout := fs.Duration("timeout", 60*time.Second, "timeout for each external command")
	verbose := fs.Bool("verbose", false, "print progress to stderr")
	insecurePasswordStdin := fs.Bool("insecure-password-stdin", false,
		"let gnokey read the passphrase from stdin (the program never reads it)")
	reportPath := fs.String("report", "", "path to a check report JSON (required for publish)")
	outputPath := fs.String("output", "", "measure: also write the report JSON to this path")
	if err := fs.Parse(rest); err != nil {
		return exitConfig
	}
	if *verbose {
		fmt.Fprintf(os.Stderr, "config=%s format=%s timeout=%s\n", *configPath, *format, *timeout)
	}

	switch command {
	case "version":
		return runVersionCommand(*format, os.Stdout, os.Stderr)
	case "check":
		return runCheckCommand(context.Background(), *configPath, *format, *timeout,
			*insecurePasswordStdin, os.Stdout, os.Stderr)
	case "publish":
		return runPublishCommand(context.Background(), *configPath, *format, *timeout,
			*insecurePasswordStdin, *reportPath, os.Stdout, os.Stderr)
	case "lint":
		args := fs.Args()
		if len(args) > 1 {
			fmt.Fprint(os.Stderr, usage)
			return exitConfig
		}
		target := ""
		if len(args) == 1 {
			target = args[0]
		}
		return runLintCommand(*configPath, target, *format, os.Stdout, os.Stderr)
	case "init":
		return runInitCommand(*configPath, *format, os.Stdout, os.Stderr)
	case "measure":
		return runMeasureCommand(context.Background(), *configPath, *format, *timeout,
			*insecurePasswordStdin, *outputPath, os.Stdout, os.Stderr)
	case "":
		fmt.Fprint(os.Stderr, usage)
		return exitConfig
	default:
		fmt.Fprintf(os.Stderr, "realmbudget: unknown command %q\n\n%s", command, usage)
		return exitConfig
	}
}

// writeJSON prints one compact JSON document and a newline. Every command's
// JSON goes through it, so a reader can split stdout on lines.
func writeJSON(w io.Writer, v any) error {
	body, err := json.Marshal(v)
	if err != nil {
		return err
	}
	body = append(body, '\n')
	_, err = w.Write(body)
	return err
}

// versionOutput is the --format json shape of the version command.
type versionOutput struct {
	ToolVersion string `json:"tool_version"`
	GoVersion   string `json:"go_version"`
}

func runVersionCommand(format string, stdout, stderr io.Writer) int {
	version := versionString()
	switch format {
	case "text":
		fmt.Fprintf(stdout, "realmbudget %s\ngo %s\n", version, runtime.Version())
	case "json":
		if err := writeJSON(stdout, versionOutput{ToolVersion: version, GoVersion: runtime.Version()}); err != nil {
			return exitEnv
		}
	default:
		fmt.Fprintf(stderr, "realmbudget: version: unknown format %q\n", format)
		return exitConfig
	}
	return exitPass
}

// runInitCommand writes the starter config to path. It never overwrites an
// existing file: a config that already exists usually holds real numbers, and
// clobbering it would be silent data loss. An existing file exits 2, and a
// failed stat falls through to the write, which reports the real error.
func runInitCommand(path, format string, stdout, stderr io.Writer) int {
	switch format {
	case "text", "json":
	default:
		fmt.Fprintf(stderr, "realmbudget: init: unknown format %q\n", format)
		return exitConfig
	}
	if _, err := os.Stat(path); err == nil {
		fmt.Fprintf(stderr, "realmbudget: init: %s already exists; move it aside or pass --config\n", path)
		return exitConfig
	}
	if err := os.WriteFile(path, []byte(config.Starter), 0o644); err != nil {
		fmt.Fprintf(stderr, "realmbudget: init: %v\n", err)
		return exitEnv
	}
	if format == "json" {
		if err := writeJSON(stdout, struct {
			Path string `json:"path"`
		}{Path: path}); err != nil {
			return exitEnv
		}
		return exitPass
	}
	if _, err := fmt.Fprintf(stdout, "wrote %s\n", path); err != nil {
		return exitEnv
	}
	return exitPass
}

// shippedRules is the single list of rules that ship. G2 cut it to three;
// RB002 and RB003 are deleted per D8 (see docs/lint-rules.md).
func shippedRules() []lint.Rule {
	return []lint.Rule{
		lintrules.RB001{},
		lintrules.RB004{},
		lintrules.RB005{},
	}
}

// runLintCommand loads the config for the lint policy and the default source
// directory, then runs the three shipped rules over the directory argument or
// that default. A config or parse error exits 2; findings at or above fail_on
// exit 1. fail_on "never" only reports.
func runLintCommand(configPath, targetDir, format string, stdout, stderr io.Writer) int {
	cfg, err := config.Load(configPath)
	if err != nil {
		fmt.Fprintf(stderr, "realmbudget: %v\n", err)
		return exitConfig
	}
	dir := cfg.Realm.Dir
	if targetDir != "" {
		dir = targetDir
	}

	engine := lint.Engine{Rules: shippedRules()}
	findings, err := engine.Run([]string{dir})
	if err != nil {
		fmt.Fprintf(stderr, "realmbudget: lint: %v\n", err)
		return exitConfig
	}

	switch format {
	case "text":
		for _, finding := range findings {
			if finding.Fix == "" {
				if _, err := fmt.Fprintf(stdout, "%s:%d: %s: %s\n",
					finding.File, finding.Line, finding.Rule, finding.Message); err != nil {
					return exitEnv
				}
				continue
			}
			if _, err := fmt.Fprintf(stdout, "%s:%d: %s: %s (fix: %s)\n",
				finding.File, finding.Line, finding.Rule, finding.Message, finding.Fix); err != nil {
				return exitEnv
			}
		}
	case "json":
		if findings == nil {
			findings = []lint.Finding{}
		}
		if err := writeJSON(stdout, struct {
			Findings []lint.Finding `json:"findings"`
		}{Findings: findings}); err != nil {
			return exitEnv
		}
	default:
		fmt.Fprintf(stderr, "realmbudget: lint: unknown format %q\n", format)
		return exitConfig
	}

	if len(findings) > 0 && cfg.Lint.FailOn != "never" {
		return exitViolation
	}
	return exitPass
}

// scenarioSource is the part of measure.Source that runCheck needs: a name for
// the report and a full scenario run. Tests inject a fake.
type scenarioSource interface {
	Name() string
	Run(ctx context.Context, scenario measure.Scenario) ([]measure.Result, error)
}

// runCheckCommand loads the config and builds the real gnokey source. A config
// error exits 2; anything else is decided by runCheck.
func runCheckCommand(ctx context.Context, path, format string, timeout time.Duration, insecurePasswordStdin bool, stdout, stderr io.Writer) int {
	cfg, err := config.Load(path)
	if err != nil {
		fmt.Fprintf(stderr, "realmbudget: %v\n", err)
		return exitConfig
	}
	source := &measure.GNOKEYSource{
		SourceName:            cfg.Node.Source,
		PackagePath:           cfg.Realm.Path,
		ChainID:               cfg.Node.ChainID,
		Remote:                cfg.Node.Remote,
		Key:                   cfg.Node.Key,
		Runner:                exec.OSRunner{Timeout: timeout},
		InsecurePasswordStdin: insecurePasswordStdin,
		StdinFile:             os.Stdin,
	}
	return runCheck(ctx, cfg, source, format, stdout, stderr)
}

// buildError carries the exit code that matches the stage that failed, so
// check and measure report the same cause with the same status.
type buildError struct {
	code int
	err  error
}

func (e *buildError) Error() string { return e.err.Error() }

// buildReport measures the configured scenario, compares every call with its
// budget, lints the source and assembles the report. Both `check` and
// `measure` print this one report, so their numbers cannot drift apart.
func buildReport(ctx context.Context, cfg *config.Config, source scenarioSource) (report.Report, error) {
	scenario := measure.Scenario{Calls: make([]measure.Call, 0, len(cfg.Calls))}
	for _, call := range cfg.Calls {
		scenario.Calls = append(scenario.Calls, measure.Call{
			Name:   call.Name,
			Func:   call.Func,
			Args:   call.Args,
			Send:   call.Send,
			MaxGas: call.MaxGas,
			Setup:  call.Setup,
		})
	}

	results, err := source.Run(ctx, scenario)
	if err != nil {
		return report.Report{}, &buildError{code: exitEnv, err: err}
	}

	calls, err := check.Compare(cfg, results)
	if err != nil {
		// A missing, extra or duplicate result is a measurement mismatch,
		// not a bad config: the node and the tool disagree.
		return report.Report{}, &buildError{code: exitEnv, err: err}
	}

	findings, err := (&lint.Engine{Rules: shippedRules()}).Run([]string{cfg.Realm.Dir})
	if err != nil {
		return report.Report{}, &buildError{code: exitConfig, err: err}
	}
	reportFindings := make([]report.Finding, 0, len(findings))
	for _, finding := range findings {
		reportFindings = append(reportFindings, report.Finding{
			Rule:    finding.Rule,
			File:    finding.File,
			Line:    finding.Line,
			Message: finding.Message,
			Fix:     finding.Fix,
		})
	}

	return report.Report{
		Schema:      report.CurrentSchema,
		ToolVersion: toolVersion,
		Source:      source.Name(),
		Realm:       cfg.Realm.Path,
		Calls:       calls,
		Lint: report.Lint{
			Errors:   len(reportFindings),
			Findings: reportFindings,
		},
	}, nil
}

// reportErrorCode returns the exit code for a buildReport failure. A plain
// error falls back to an environment failure.
func reportErrorCode(err error) int {
	var buildErr *buildError
	if errors.As(err, &buildErr) {
		return buildErr.code
	}
	return exitEnv
}

// runCheck measures the configured scenario, compares every call with its
// budget and prints the report. Exit 1 means a call is over its budget or
// failed, 2 covers a comparison or format problem, and 3 is a node failure.
func runCheck(ctx context.Context, cfg *config.Config, source scenarioSource, format string, stdout, stderr io.Writer) int {
	if !validFormat(format, true) {
		fmt.Fprintf(stderr, "realmbudget: unknown format %q\n", format)
		return exitConfig
	}

	r, err := buildReport(ctx, cfg, source)
	if err != nil {
		fmt.Fprintf(stderr, "realmbudget: check: %v\n", err)
		return reportErrorCode(err)
	}

	if err := printReport(stdout, r, format); err != nil {
		fmt.Fprintf(stderr, "realmbudget: check: %v\n", err)
		return exitEnv
	}

	lintFailed := len(r.Lint.Findings) > 0 && cfg.Lint.FailOn != "never"
	if check.Failed(r.Calls) || lintFailed {
		return exitViolation
	}
	return exitPass
}

// runMeasureCommand loads the config and builds the real gnokey source.
func runMeasureCommand(ctx context.Context, path, format string, timeout time.Duration, insecurePasswordStdin bool, outputPath string, stdout, stderr io.Writer) int {
	cfg, err := config.Load(path)
	if err != nil {
		fmt.Fprintf(stderr, "realmbudget: %v\n", err)
		return exitConfig
	}
	source := &measure.GNOKEYSource{
		SourceName:            cfg.Node.Source,
		PackagePath:           cfg.Realm.Path,
		ChainID:               cfg.Node.ChainID,
		Remote:                cfg.Node.Remote,
		Key:                   cfg.Node.Key,
		Runner:                exec.OSRunner{Timeout: timeout},
		InsecurePasswordStdin: insecurePasswordStdin,
		StdinFile:             os.Stdin,
	}
	return runMeasure(ctx, cfg, source, format, outputPath, stdout, stderr)
}

// runMeasure records one report and leaves the budget and lint gate to
// `check`. A call the realm refused or the node could not run still exits 1,
// because that is a missing number, not a passing one.
//
// measure never broadcasts or spends: a config with a setup call or a send
// amount is refused, because measure is the read-only recording command.
// `check` is the command that runs setup transactions.
func runMeasure(ctx context.Context, cfg *config.Config, source scenarioSource, format, outputPath string, stdout, stderr io.Writer) int {
	if !validFormat(format, true) {
		fmt.Fprintf(stderr, "realmbudget: unknown format %q\n", format)
		return exitConfig
	}
	for _, call := range cfg.Calls {
		if call.Send != "" || len(call.Setup) > 0 {
			fmt.Fprintf(stderr, "realmbudget: measure: call %q uses send or setup; measure never sends transactions or coins, use check for that\n", call.Name)
			return exitConfig
		}
	}

	r, err := buildReport(ctx, cfg, source)
	if err != nil {
		fmt.Fprintf(stderr, "realmbudget: measure: %v\n", err)
		return reportErrorCode(err)
	}

	if outputPath != "" {
		body, err := report.JSON(r)
		if err != nil {
			fmt.Fprintf(stderr, "realmbudget: measure: %v\n", err)
			return exitEnv
		}
		if err := os.WriteFile(outputPath, body, 0o644); err != nil {
			fmt.Fprintf(stderr, "realmbudget: measure: write %s: %v\n", outputPath, err)
			return exitEnv
		}
	}

	if err := printReport(stdout, r, format); err != nil {
		fmt.Fprintf(stderr, "realmbudget: measure: %v\n", err)
		return exitEnv
	}

	for _, call := range r.Calls {
		if call.Status == report.StatusFailed {
			return exitViolation
		}
	}
	return exitPass
}

// validFormat reports whether format is one this build can print. Markdown is
// available to check and measure only.
func validFormat(format string, markdown bool) bool {
	switch format {
	case "text", "json":
		return true
	case "markdown":
		return markdown
	}
	return false
}

// printReport prints the report in the requested format. The caller validates
// the format first, so the error here is a write failure.
func printReport(w io.Writer, r report.Report, format string) error {
	switch format {
	case "text":
		return writeText(w, r)
	case "json":
		body, err := report.JSON(r)
		if err != nil {
			return err
		}
		_, err = w.Write(body)
		return err
	case "markdown":
		body, err := report.Markdown(r)
		if err != nil {
			return err
		}
		_, err = w.Write(body)
		return err
	}
	return fmt.Errorf("unknown format %q", format)
}

// writeText prints one line per call in a stable order. The hash lets a
// reader compare the text with a published report.
func writeText(w io.Writer, r report.Report) error {
	hash, err := report.Hash(r)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "realm %s\nsource %s\nhash %s\n", r.Realm, r.Source, hash); err != nil {
		return err
	}
	for _, call := range r.Calls {
		if call.Error != "" {
			if _, err := fmt.Fprintf(w, "%s %s %d/%d %s\n",
				call.Name, call.Status, call.Gas, call.MaxGas, call.Error); err != nil {
				return err
			}
			continue
		}
		if _, err := fmt.Fprintf(w, "%s %s %d/%d\n",
			call.Name, call.Status, call.Gas, call.MaxGas); err != nil {
			return err
		}
	}
	return nil
}

// runPublishCommand loads the config and the report, then publishes. A config or
// report error exits 2; a chain failure exits 3.
func runPublishCommand(ctx context.Context, configPath, format string, timeout time.Duration, insecurePasswordStdin bool, reportPath string, stdout, stderr io.Writer) int {
	if format != "text" && format != "json" {
		fmt.Fprintf(stderr, "realmbudget: publish: unknown format %q\n", format)
		return exitConfig
	}
	if reportPath == "" {
		fmt.Fprintln(stderr, "realmbudget: publish: --report is required; run `realmbudget check --format=json > report.json` first")
		return exitConfig
	}
	cfg, err := config.Load(configPath)
	if err != nil {
		fmt.Fprintf(stderr, "realmbudget: %v\n", err)
		return exitConfig
	}
	if cfg.Board.Path == "" {
		fmt.Fprintln(stderr, "realmbudget: publish: board.path is required in the config")
		return exitConfig
	}
	data, err := os.ReadFile(reportPath)
	if err != nil {
		fmt.Fprintf(stderr, "realmbudget: publish: read report: %v\n", err)
		return exitConfig
	}
	var r report.Report
	if err := json.Unmarshal(data, &r); err != nil {
		fmt.Fprintf(stderr, "realmbudget: publish: parse report: %v\n", err)
		return exitConfig
	}
	req, err := publish.FromReport(r)
	if err != nil {
		fmt.Fprintf(stderr, "realmbudget: publish: %v\n", err)
		return exitConfig
	}
	opts := publish.Options{
		BoardPath:             cfg.Board.Path,
		ChainID:               cfg.Node.ChainID,
		Remote:                cfg.Node.Remote,
		Key:                   cfg.Node.Key,
		InsecurePasswordStdin: insecurePasswordStdin,
	}
	plan, err := publish.Build(req, opts)
	if err != nil {
		fmt.Fprintf(stderr, "realmbudget: publish: %v\n", err)
		return exitConfig
	}
	return runPublish(ctx, cfg, req, plan, format, insecurePasswordStdin, timeout, stdout, stderr)
}

// runPublish executes a built plan. It is split out so tests can inject a
// runner through exec.Fake by calling it with a pre-built plan. The runner is
// created here from the timeout; tests that need a fake call runPublishWithRunner.
func runPublish(ctx context.Context, cfg *config.Config, req publish.Request, plan publish.Plan, format string, insecurePasswordStdin bool, timeout time.Duration, stdout, stderr io.Writer) int {
	runner := exec.OSRunner{Timeout: timeout}
	return runPublishWithRunner(ctx, cfg, req, plan, format, insecurePasswordStdin, runner, os.Stdin, stdout, stderr)
}

// publishOutput is the --format json shape of a successful publish.
type publishOutput struct {
	Realm      string `json:"realm"`
	Board      string `json:"board"`
	ReportHash string `json:"report_hash"`
}

func runPublishWithRunner(ctx context.Context, cfg *config.Config, req publish.Request, plan publish.Plan, format string, insecurePasswordStdin bool, runner exec.Runner, stdinFile *os.File, stdout, stderr io.Writer) int {
	var file *os.File
	if insecurePasswordStdin {
		file = stdinFile
	}
	out, err := publish.Execute(ctx, runner, plan, file)
	if err != nil {
		fmt.Fprintf(stderr, "realmbudget: publish: %v\n", err)
		return exitEnv
	}
	if out.ExitCode != 0 {
		fmt.Fprintf(stderr, "realmbudget: publish: %s\n", strings.TrimSpace(string(out.Stderr)))
		if strings.TrimSpace(string(out.Stderr)) == "" {
			fmt.Fprint(stderr, string(out.Stdout))
		}
		return exitEnv
	}
	if format == "text" {
		if _, err := stdout.Write(out.Stdout); err != nil {
			return exitEnv
		}
	}
	if err := publish.ParseResult(string(out.Stdout)); err != nil {
		fmt.Fprintf(stderr, "realmbudget: publish: %v\n", err)
		return exitViolation
	}
	if format == "json" {
		if err := writeJSON(stdout, publishOutput{
			Realm:      req.RealmPath,
			Board:      cfg.Board.Path,
			ReportHash: req.ReportHash,
		}); err != nil {
			return exitEnv
		}
		return exitPass
	}
	fmt.Fprintf(stdout, "published %s to %s (%s)\n", req.RealmPath, cfg.Board.Path, req.ReportHash)
	return exitPass
}

// splitCommand returns the first argument that is not a flag as the command,
// leaving the rest for the flag set. This allows global flags on either side of
// the command name, as long as flag values are written as --flag=value.
func splitCommand(args []string) (string, []string) {
	command := ""
	rest := make([]string, 0, len(args))
	for _, arg := range args {
		if command == "" && !strings.HasPrefix(arg, "-") {
			command = arg
			continue
		}
		rest = append(rest, arg)
	}
	return command, rest
}
