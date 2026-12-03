// Package exec is the only place in the program that runs external commands.
//
// Anything that spawns a process goes through here so tests can inject a fake
// and so timeouts live in one place (ARCHITECTURE_ESSENTIALS.md section 2).
package exec

import (
	"context"
	"errors"
	"time"
)

// ErrNotImplemented marks scaffolding that later roadmap tasks replace.
var ErrNotImplemented = errors.New("exec: not implemented yet (ROADMAP 1.2)")

// Command is a request to run an external program.
type Command struct {
	Path string
	Args []string
	Dir  string
	// Stdin is optional input for commands that read from standard input.
	Stdin []byte
	// Timeout is the per-command deadline. Zero means the runner default.
	Timeout time.Duration
}

// Output is the result of running a command, including non-zero exits.
type Output struct {
	Stdout   []byte
	Stderr   []byte
	ExitCode int
}

// Runner runs external commands.
type Runner interface {
	Run(ctx context.Context, cmd Command) (Output, error)
}

// OSRunner runs commands on the host. It is injectable so tests never touch
// the real toolchain.
type OSRunner struct {
	// Timeout is the default deadline when Command.Timeout is zero.
	Timeout time.Duration
}

// Run executes a command and returns its output. A non-zero exit is reported
// in Output.ExitCode, not as an error.
func (r OSRunner) Run(ctx context.Context, cmd Command) (Output, error) {
	return Output{}, ErrNotImplemented
}

// Fake records calls and replays canned responses. Tests use it instead of
// running gnokey or gno.
type Fake struct {
	Calls     []Command
	Responses []Output
	Errs      []error
}

// Run records the call and returns the next canned response.
func (f *Fake) Run(_ context.Context, cmd Command) (Output, error) {
	f.Calls = append(f.Calls, cmd)
	index := len(f.Calls) - 1
	var out Output
	if index < len(f.Responses) {
		out = f.Responses[index]
	}
	var err error
	if index < len(f.Errs) {
		err = f.Errs[index]
	}
	return out, err
}
