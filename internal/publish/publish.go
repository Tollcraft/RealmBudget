// Package publish turns a report into a gnokey call to budgetboard.
//
// Only per-call numbers and the report hash go on chain (D3). The CLI never
// touches private keys (D9); gnokey signs.
package publish

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/Tollcraft/RealmBudget/internal/exec"
	"github.com/Tollcraft/RealmBudget/internal/report"
)

// ErrNotImplemented marks scaffolding that later roadmap tasks replace.
var ErrNotImplemented = errors.New("publish: not implemented yet (ROADMAP 2.6)")

// Limits mirrored from costreport.Validate (ARCHITECTURE section 6).
const (
	MaxRealmPath = 200
	// MaxFunctions matches the cap in costreport, which stays at 64 because a
	// full entry is 1.8% of a block (D18).
	MaxFunctions = 64
	MaxFuncName  = 64
	// MaxLabel bounds ToolVersion and Source, the same cap costreport.Validate
	// enforces on chain. Both are short labels, never free text.
	MaxLabel = 32
	// DefaultGasFee covers DefaultGasWanted at the mainnet gas price of 1000
	// gas per 1ugnot: 80,000,000 gas needs 80,000ugnot. 100,000ugnot is 25%
	// headroom. It was 1,000,000ugnot, which overpaid every publish by 0.9
	// GNOT (review item 1).
	DefaultGasFee = "100000ugnot"
	// DefaultGasWanted covers a full 64 function entry. A publish of such a
	// report through the command used 58,153,386 gas on a local gnodev, so this
	// is 27% headroom; a raw call with the same count used 52,696,232. It is a
	// ceiling, not a cost, so a small entry is still charged for what it uses.
	// The old 5,000,000 would have failed at two functions, since Publish costs
	// 4,278,425 for one and about 768,500 for each one after it.
	DefaultGasWanted = 80000000
)

var funcName = regexp.MustCompile(`^[A-Za-z0-9_]{1,64}$`)
var reportHash = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
var label = regexp.MustCompile(`^[A-Za-z0-9._-]{1,32}$`)

func validLabel(text string) bool { return label.MatchString(text) }

// statuses accepted on chain.
var validStatuses = map[string]bool{
	"pass":       true,
	"over":       true,
	"unbudgeted": true,
	"failed":     true,
}

// Request is the payload published for one realm. It mirrors the Publish
// arguments in ARCHITECTURE section 4.4.
type Request struct {
	RealmPath   string
	ToolVersion string
	Source      string
	Funcs       []FuncCost
	LintErrors  int
	LintWarns   int
	ReportHash  string
}

// FuncCost is the on-chain form of one call result. Max of 0 means the call
// was unbudgeted.
type FuncCost struct {
	Name   string
	Gas    int64
	Max    int64
	Status string
}

// Plan is the command to run, built but not executed. Keeping the plan
// separate makes it testable without a chain.
type Plan struct {
	Path string
	Key  string
	Args []string
}

// Options carries the chain and signer settings.
type Options struct {
	BoardPath             string
	ChainID               string
	Remote                string
	Key                   string
	GasFee                string
	GasWanted             int64
	InsecurePasswordStdin bool
}

// FromReport builds a Request from a report. The hash is recomputed and must
// match any hash stored in the report.
func FromReport(r report.Report) (Request, error) {
	if r.Schema != report.CurrentSchema {
		return Request{}, fmt.Errorf("publish: report schema %d, want %d", r.Schema, report.CurrentSchema)
	}
	if r.Realm == "" {
		return Request{}, errors.New("publish: report has no realm")
	}
	if len(r.Calls) > MaxFunctions {
		return Request{}, fmt.Errorf("publish: report has %d calls, at most %d", len(r.Calls), MaxFunctions)
	}
	hash, err := report.Hash(r)
	if err != nil {
		return Request{}, fmt.Errorf("publish: hash report: %w", err)
	}
	if r.Hash != "" && r.Hash != hash {
		return Request{}, fmt.Errorf("publish: report hash %q does not match its content", r.Hash)
	}

	funcs := make([]FuncCost, 0, len(r.Calls))
	for _, c := range r.Calls {
		funcs = append(funcs, FuncCost{
			Name:   c.Name,
			Gas:    c.Gas,
			Max:    c.MaxGas,
			Status: string(c.Status),
		})
	}
	if r.Lint.Errors < 0 || r.Lint.Warnings < 0 {
		return Request{}, errors.New("publish: lint counts must be non-negative")
	}
	return Request{
		RealmPath:   r.Realm,
		ToolVersion: r.ToolVersion,
		Source:      r.Source,
		Funcs:       funcs,
		LintErrors:  r.Lint.Errors,
		LintWarns:   r.Lint.Warnings,
		ReportHash:  hash,
	}, nil
}

// Build validates the request and returns the gnokey maketx call plan.
func Build(req Request, opts Options) (Plan, error) {
	if !strings.HasPrefix(req.RealmPath, "gno.land/r/") {
		return Plan{}, fmt.Errorf("publish: realm path %q must start with gno.land/r/", req.RealmPath)
	}
	if len(req.RealmPath) > MaxRealmPath {
		return Plan{}, fmt.Errorf("publish: realm path must be at most %d bytes", MaxRealmPath)
	}
	if strings.Contains(req.RealmPath, "|") {
		return Plan{}, errors.New("publish: realm path must not contain \"|\"")
	}
	if !strings.HasPrefix(opts.BoardPath, "gno.land/r/") {
		return Plan{}, fmt.Errorf("publish: board path %q must start with gno.land/r/", opts.BoardPath)
	}
	if len(opts.BoardPath) > MaxRealmPath {
		return Plan{}, fmt.Errorf("publish: board path must be at most %d bytes", MaxRealmPath)
	}
	if strings.Contains(opts.BoardPath, "|") {
		return Plan{}, errors.New("publish: board path must not contain \"|\"")
	}
	if opts.ChainID == "" {
		return Plan{}, errors.New("publish: chain id is required")
	}
	if opts.Remote == "" {
		return Plan{}, errors.New("publish: remote is required")
	}
	if opts.Key == "" {
		return Plan{}, errors.New("publish: key is required")
	}
	if len(req.Funcs) > MaxFunctions {
		return Plan{}, fmt.Errorf("publish: at most %d functions, got %d", MaxFunctions, len(req.Funcs))
	}
	if req.LintErrors < 0 || req.LintWarns < 0 {
		return Plan{}, errors.New("publish: lint counts must be non-negative")
	}
	if !reportHash.MatchString(req.ReportHash) {
		return Plan{}, fmt.Errorf("publish: report hash %q must be sha256: plus 64 hex characters", req.ReportHash)
	}
	if !validLabel(req.ToolVersion) {
		return Plan{}, fmt.Errorf("publish: tool version %q must be 1 to %d characters of [A-Za-z0-9._-]", req.ToolVersion, MaxLabel)
	}
	if !validLabel(req.Source) {
		return Plan{}, fmt.Errorf("publish: source %q must be 1 to %d characters of [A-Za-z0-9._-]", req.Source, MaxLabel)
	}

	wire := make([]string, len(req.Funcs))
	for i, f := range req.Funcs {
		if f.Name == "" || !funcName.MatchString(f.Name) {
			return Plan{}, fmt.Errorf("publish: function name %q must use [A-Za-z0-9_] and be at most %d bytes", f.Name, MaxFuncName)
		}
		if f.Gas < 0 || f.Max < 0 {
			return Plan{}, fmt.Errorf("publish: gas values for %q must be non-negative", f.Name)
		}
		if !validStatuses[f.Status] {
			return Plan{}, fmt.Errorf("publish: status %q for %q is not one of pass, over, unbudgeted, failed", f.Status, f.Name)
		}
		wire[i] = fmt.Sprintf("%s:%d:%d:%s", f.Name, f.Gas, f.Max, f.Status)
	}
	funcsArg := strings.Join(wire, ";")

	gasFee := opts.GasFee
	if gasFee == "" {
		gasFee = DefaultGasFee
	}
	gasWanted := opts.GasWanted
	if gasWanted == 0 {
		gasWanted = DefaultGasWanted
	}

	args := []string{
		"maketx", "call",
		"-pkgpath", opts.BoardPath,
		"-func", "Publish",
		"-args", req.RealmPath,
		"-args", req.ToolVersion,
		"-args", req.Source,
		"-args", funcsArg,
		"-args", strconv.Itoa(req.LintErrors),
		"-args", strconv.Itoa(req.LintWarns),
		"-args", req.ReportHash,
	}
	if opts.InsecurePasswordStdin {
		args = append(args, "-insecure-password-stdin")
	}
	args = append(args,
		"-gas-fee", gasFee,
		"-gas-wanted", strconv.FormatInt(gasWanted, 10),
		"-chainid", opts.ChainID,
		"-remote", opts.Remote,
	)

	return Plan{Path: "gnokey", Key: opts.Key, Args: args}, nil
}

// Execute runs a plan through the runner. The returned output is the gnokey
// result; a non-zero exit is reported in Output.ExitCode, not as an error.
func Execute(ctx context.Context, runner exec.Runner, plan Plan, stdinFile *os.File) (exec.Output, error) {
	if runner == nil {
		return exec.Output{}, errors.New("publish: no exec runner configured")
	}
	cmd := exec.Command{
		Path:      plan.Path,
		Args:      append(append([]string{}, plan.Args...), plan.Key),
		StdinFile: stdinFile,
	}
	return runner.Run(ctx, cmd)
}

// ParseResult reads the first non-empty line of gnokey's stdout. Publish
// returns "ok" on success and "error: ..." when the realm rejects the summary.
func ParseResult(stdout string) error {
	for _, line := range strings.Split(stdout, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "error:") {
			return fmt.Errorf("publish: %s", line)
		}
		return nil
	}
	return nil
}
