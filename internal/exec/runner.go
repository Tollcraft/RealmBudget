// Package exec is the only place in the program that runs external commands.
//
// Anything that spawns a process goes through here so tests can inject a fake
// and so timeouts live in one place (ARCHITECTURE_ESSENTIALS.md section 2).
package exec

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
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
	// StdinFile forwards an already-open file to the child, for tools such
	// as gnokey that must read a passphrase themselves. Stdin wins when
	// both are set.
	StdinFile *os.File
	// Env holds extra environment entries, appended to the inherited
	// environment. It is for test isolation, not for secrets.
	Env []string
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

// DefaultTimeout is used when neither the command nor the runner sets one.
const DefaultTimeout = 60 * time.Second

// Run executes a command and returns its output. A non-zero exit is reported
// in Output.ExitCode, not as an error. A command that cannot start, or that
// runs past its timeout, is an error with context.
func (r OSRunner) Run(ctx context.Context, cmd Command) (Output, error) {
	if cmd.Path == "" {
		return Output{}, errors.New("exec: empty command path")
	}
	timeout := cmd.Timeout
	if timeout == 0 {
		timeout = r.Timeout
	}
	if timeout == 0 {
		timeout = DefaultTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	process := exec.CommandContext(ctx, cmd.Path, cmd.Args...)
	process.Dir = cmd.Dir
	if len(cmd.Stdin) > 0 {
		process.Stdin = bytes.NewReader(cmd.Stdin)
	} else if cmd.StdinFile != nil {
		// The child reads the file itself; the program never reads it.
		process.Stdin = cmd.StdinFile
	}
	if len(cmd.Env) > 0 {
		process.Env = append(os.Environ(), cmd.Env...)
	}
	var stdout, stderr bytes.Buffer
	process.Stdout = &stdout
	process.Stderr = &stderr

	err := process.Run()
	out := Output{Stdout: stdout.Bytes(), Stderr: stderr.Bytes()}
	if err == nil {
		return out, nil
	}

	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return out, fmt.Errorf("exec %s: timed out after %s: %w", cmd.Path, timeout, ctx.Err())
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		out.ExitCode = exitErr.ExitCode()
		return out, nil
	}
	return out, fmt.Errorf("exec %s: %w", cmd.Path, err)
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
