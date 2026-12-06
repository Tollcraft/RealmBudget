// Package measure runs one scenario call and returns its gas and storage cost.
//
// One Source interface, one implementation (D1). The source runs
// `gnokey maketx call -simulate only` and parses the printed receipt.
package measure

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/Tollcraft/RealmBudget/internal/exec"
)

// Status values recorded for a measured call.
const (
	StatusPass   = "pass"
	StatusFailed = "failed"
)

// Defaults for the call. They are generous so a measurement is never cut
// short by -gas-wanted (ARCHITECTURE section 5, D1).
const (
	defaultGasFee    = "1000000ugnot"
	defaultGasWanted = 1000000000
)

// ErrNotImplemented marks scaffolding that later roadmap tasks replace.
var ErrNotImplemented = errors.New("measure: not implemented yet")

// Call is one named scenario from realmbudget.toml. Setup holds the names of
// earlier calls that must run first as real transactions. A setup call is not
// compared against a budget.
type Call struct {
	Name   string
	Func   string
	Args   []string
	Send   string
	MaxGas *int64
	Setup  []string
}

// Result is the raw cost of a call, before the budget comparison. A call that
// fails is still a Result, with Status failed and the error text, never
// dropped (ARCHITECTURE section 8).
type Result struct {
	Name         string
	Func         string
	Gas          int64
	StorageDelta int64
	StorageFee   int64
	Status       string
	Error        string
}

// Source measures scenario calls. It exists so tests can fake the toolchain,
// not so several sources can ship (ARCHITECTURE section 3.3).
type Source interface {
	// Name identifies where the numbers were measured, for example "gnodev"
	// or "pearl-1". Reports never compare across sources.
	Name() string
	Measure(ctx context.Context, c Call) (Result, error)
}

// GNOKEYSource measures with `gnokey maketx call -simulate only` (D1).
type GNOKEYSource struct {
	SourceName  string
	PackagePath string
	ChainID     string
	Remote      string
	Key         string
	GasFee      string
	GasWanted   int64
	Runner      exec.Runner
	// InsecurePasswordStdin passes the gnokey flag of the same name so stdin
	// can carry the passphrase. gnokey owns the key; the program never reads
	// or stores the passphrase. Development and CI use only (D9, D11).
	InsecurePasswordStdin bool
	// StdinFile is forwarded to gnokey when InsecurePasswordStdin is set, so
	// the user types the passphrase into gnokey, not into this program.
	StdinFile *os.File
}

// Name returns the configured source name, defaulting to "gnodev".
func (s *GNOKEYSource) Name() string {
	if s.SourceName != "" {
		return s.SourceName
	}
	return "gnodev"
}

// Measure runs the call in simulate-only mode and parses the receipt. A
// receipt with no OK is a failed call and is returned as a Result, not an
// error. A receipt that cannot be parsed after a successful exit is an error,
// because that means the tool output changed.
func (s *GNOKEYSource) Measure(ctx context.Context, c Call) (Result, error) {
	if len(c.Setup) > 0 {
		// A single call cannot run setup calls; Run resolves them by name.
		return Result{}, fmt.Errorf("measure %q: setup calls need a scenario, use Run", c.Name)
	}
	return s.measure(ctx, c)
}

// measure runs one simulated call. Run calls it for measured calls after
// their setup calls have run.
func (s *GNOKEYSource) measure(ctx context.Context, c Call) (Result, error) {
	if s.Runner == nil {
		return Result{}, errors.New("measure: no exec runner configured")
	}

	out, err := s.Runner.Run(ctx, s.command(ctx, c, true))
	if err != nil {
		return Result{}, fmt.Errorf("measure %q: %w", c.Name, err)
	}

	result, parseErr := ParseOutput(string(out.Stdout))
	result.Name = c.Name
	result.Func = c.Func
	if parseErr != nil {
		if out.ExitCode == 0 {
			return Result{}, fmt.Errorf("measure %q: parse receipt: %w", c.Name, parseErr)
		}
		return Result{
			Name:   c.Name,
			Func:   c.Func,
			Status: StatusFailed,
			Error:  firstErrorText(out),
		}, nil
	}
	if out.ExitCode != 0 && result.Status != StatusFailed {
		result.Status = StatusFailed
		if result.Error == "" {
			result.Error = firstErrorText(out)
		}
	}
	return result, nil
}

// Scenario is a group of calls measured in order. Setup entries name
// earlier calls in the same scenario.
type Scenario struct {
	Calls []Call
}

// Run measures every call in order. Before a call is measured, its setup
// calls run as real transactions, once per scenario, so the state they
// change is really on the node. A setup receipt is checked but never
// returned. If a setup call fails or panics, Run stops with an error naming
// it: the measured call cannot trust the state. Results include every call
// in order, including calls used as setup.
func (s *GNOKEYSource) Run(ctx context.Context, scenario Scenario) ([]Result, error) {
	if s.Runner == nil {
		return nil, errors.New("measure: no exec runner configured")
	}

	position := make(map[string]int, len(scenario.Calls))
	for i, c := range scenario.Calls {
		position[c.Name] = i
	}

	applied := make(map[string]bool, len(scenario.Calls))
	var apply func(name string) error
	apply = func(name string) error {
		if applied[name] {
			return nil
		}
		index, ok := position[name]
		if !ok {
			return fmt.Errorf("setup call %q is not in the scenario", name)
		}
		for _, dependency := range scenario.Calls[index].Setup {
			if err := apply(dependency); err != nil {
				return err
			}
		}
		if err := s.runSetup(ctx, scenario.Calls[index]); err != nil {
			return err
		}
		applied[name] = true
		return nil
	}

	results := make([]Result, 0, len(scenario.Calls))
	for _, c := range scenario.Calls {
		for _, name := range c.Setup {
			if err := apply(name); err != nil {
				return nil, fmt.Errorf("measure %q: %w", c.Name, err)
			}
		}
		result, err := s.measure(ctx, c)
		if err != nil {
			return nil, err
		}
		results = append(results, result)
	}
	return results, nil
}

// runSetup broadcasts one setup call. It must change state, so it cannot
// use simulate only. A broadcast receipt has no GAS USED or storage lines, so
// this checks the exit code and OK, not the simulate-only parser.
func (s *GNOKEYSource) runSetup(ctx context.Context, c Call) error {
	out, err := s.Runner.Run(ctx, s.command(ctx, c, false))
	if err != nil {
		return fmt.Errorf("setup call %q: %w", c.Name, err)
	}
	if out.ExitCode != 0 || !strings.Contains(string(out.Stdout), "OK!") {
		return fmt.Errorf("setup call %q failed: %s", c.Name, firstErrorText(out))
	}
	return nil
}

// command builds a gnokey invocation. When the passphrase flag is on, the
// source's terminal file is forwarded so gnokey reads the passphrase itself.
func (s *GNOKEYSource) command(_ context.Context, c Call, simulate bool) exec.Command {
	command := exec.Command{Path: "gnokey", Args: s.maketxArgs(c, simulate)}
	if s.InsecurePasswordStdin && s.StdinFile != nil {
		command.StdinFile = s.StdinFile
	}
	return command
}

func (s *GNOKEYSource) maketxArgs(c Call, simulate bool) []string {
	gasFee := s.GasFee
	if gasFee == "" {
		gasFee = defaultGasFee
	}
	gasWanted := s.GasWanted
	if gasWanted == 0 {
		gasWanted = defaultGasWanted
	}

	args := []string{
		"maketx", "call",
		"-pkgpath", s.PackagePath,
		"-func", c.Func,
	}
	// gnokey appends one argument per -args flag. A comma-joined value is a
	// single argument, so a multi-argument call failed with "wrong number of
	// arguments" and no receipt (A21).
	for _, arg := range c.Args {
		args = append(args, "-args", arg)
	}
	if c.Send != "" {
		args = append(args, "-send", c.Send)
	}
	if s.InsecurePasswordStdin {
		args = append(args, "-insecure-password-stdin")
	}
	args = append(args,
		"-gas-fee", gasFee,
		"-gas-wanted", strconv.FormatInt(gasWanted, 10),
		"-chainid", s.ChainID,
		"-remote", s.Remote,
	)
	if simulate {
		args = append(args, "-simulate", "only")
	}
	args = append(args, s.Key)
	return args
}

// ParseOutput reads GAS USED, STORAGE DELTA and STORAGE FEE from gnokey
// output. A receipt with no OK line is a failed call. The `Enter password.`
// prompt is ignored, and so is the fixture header.
//
// A realm can also refuse input by returning a string that starts with
// "error:", which still produces an OK line and a successful transaction.
// `Publish` reports invalid entries that way, so the returned value is read
// too and such a call is failed (2.10).
func ParseOutput(stdout string) (Result, error) {
	var result Result
	var (
		ok       bool
		hasError bool
		errText  string
		hasGas   bool
	)

	for _, line := range strings.Split(stdout, "\n") {
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trimmed, "GAS USED:"):
			gas, err := parseCount(trimmed, "GAS USED:")
			if err != nil {
				return Result{}, err
			}
			result.Gas = gas
			hasGas = true
		case strings.HasPrefix(trimmed, "STORAGE DELTA:"):
			delta, err := parseCount(trimmed, "STORAGE DELTA:", "bytes")
			if err != nil {
				return Result{}, err
			}
			result.StorageDelta = delta
		case strings.HasPrefix(trimmed, "STORAGE FEE:"):
			fee, err := parseCount(trimmed, "STORAGE FEE:", "ugnot")
			if err != nil {
				return Result{}, err
			}
			result.StorageFee = fee
		case trimmed == "OK!":
			ok = true
		case strings.HasPrefix(trimmed, "(\"error:") && strings.HasSuffix(trimmed, " string)") && !hasError:
			hasError = true
			errText = strings.TrimSuffix(strings.TrimPrefix(trimmed, "(\""), "\" string)")
		case strings.HasPrefix(trimmed, "Data:") && !hasError:
			hasError = true
			errText = strings.TrimSpace(strings.TrimPrefix(trimmed, "Data:"))
		}
	}

	if !hasGas {
		return Result{}, errors.New("parse receipt: no GAS USED line")
	}
	if ok && !hasError {
		result.Status = StatusPass
	} else {
		result.Status = StatusFailed
		if errText == "" {
			errText = "receipt has no OK line"
		}
		result.Error = errText
	}
	return result, nil
}

// parseCount reads the leading integer of a receipt field and strips the given
// unit suffixes, for example "10 bytes" and "1000ugnot".
func parseCount(line, prefix string, units ...string) (int64, error) {
	raw := strings.TrimSpace(strings.TrimPrefix(line, prefix))
	fields := strings.Fields(raw)
	if len(fields) == 0 {
		return 0, fmt.Errorf("parse receipt: %q has no value", strings.TrimSpace(line))
	}
	token := fields[0]
	for _, unit := range units {
		token = strings.TrimSuffix(token, unit)
	}
	value, err := strconv.ParseInt(token, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse receipt: %q is not a number", strings.TrimSpace(line))
	}
	return value, nil
}

// firstErrorText returns the first readable error line of a failed command,
// preferring the receipt's Data line over the stack trace.
func firstErrorText(out exec.Output) string {
	for _, line := range strings.Split(string(out.Stdout), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "Data:") {
			return strings.TrimSpace(strings.TrimPrefix(trimmed, "Data:"))
		}
	}
	if text := strings.TrimSpace(string(out.Stderr)); text != "" {
		return strings.SplitN(text, "\n", 2)[0]
	}
	return strings.TrimSpace(string(out.Stdout))
}
