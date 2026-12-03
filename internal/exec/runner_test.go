package exec

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestOSRunnerSeparatesStreamsAndExitCode(t *testing.T) {
	runner := OSRunner{Timeout: 10 * time.Second}
	out, err := runner.Run(context.Background(), Command{
		Path: "sh",
		Args: []string{"-c", "printf out; printf err >&2; exit 3"},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := string(out.Stdout); got != "out" {
		t.Errorf("Stdout = %q, want %q", got, "out")
	}
	if got := string(out.Stderr); got != "err" {
		t.Errorf("Stderr = %q, want %q", got, "err")
	}
	if out.ExitCode != 3 {
		t.Errorf("ExitCode = %d, want 3", out.ExitCode)
	}
}

func TestOSRunnerStdin(t *testing.T) {
	runner := OSRunner{}
	out, err := runner.Run(context.Background(), Command{
		Path:  "sh",
		Args:  []string{"-c", "cat"},
		Stdin: []byte("hello"),
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := string(out.Stdout); got != "hello" {
		t.Errorf("Stdout = %q, want %q", got, "hello")
	}
	if out.ExitCode != 0 {
		t.Errorf("ExitCode = %d, want 0", out.ExitCode)
	}
}

func TestOSRunnerEnv(t *testing.T) {
	runner := OSRunner{Timeout: 10 * time.Second}
	out, err := runner.Run(context.Background(), Command{
		Path: "sh",
		Args: []string{"-c", "printf %s \"$REALMBUDGET_TEST\""},
		Env:  []string{"REALMBUDGET_TEST=value"},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := string(out.Stdout); got != "value" {
		t.Errorf("Stdout = %q, want %q", got, "value")
	}
}

func TestOSRunnerMissingCommand(t *testing.T) {
	runner := OSRunner{}
	_, err := runner.Run(context.Background(), Command{Path: "realmbudget-no-such-command"})
	if err == nil {
		t.Fatal("Run returned no error for a missing command")
	}
}

func TestOSRunnerTimeout(t *testing.T) {
	runner := OSRunner{Timeout: 100 * time.Millisecond}
	start := time.Now()
	_, err := runner.Run(context.Background(), Command{Path: "sleep", Args: []string{"5"}})
	if err == nil {
		t.Fatal("Run returned no error for a timed out command")
	}
	if !strings.Contains(err.Error(), "timed out") {
		t.Errorf("error = %v, want a timeout error", err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("Run took %s, want it to stop at the timeout", elapsed)
	}
}

func TestOSRunnerEmptyPath(t *testing.T) {
	if _, err := (OSRunner{}).Run(context.Background(), Command{}); err == nil {
		t.Fatal("Run accepted an empty command path")
	}
}

func TestFakeReplaysResponses(t *testing.T) {
	fake := &Fake{
		Responses: []Output{{Stdout: []byte("one")}, {Stdout: []byte("two"), ExitCode: 1}},
		Errs:      []error{nil, nil},
	}
	first, err := fake.Run(context.Background(), Command{Path: "gnokey"})
	if err != nil || string(first.Stdout) != "one" {
		t.Fatalf("first = %q, %v", first.Stdout, err)
	}
	second, err := fake.Run(context.Background(), Command{Path: "gnokey"})
	if err != nil || string(second.Stdout) != "two" || second.ExitCode != 1 {
		t.Fatalf("second = %#v, %v", second, err)
	}
	if len(fake.Calls) != 2 {
		t.Errorf("len(Calls) = %d, want 2", len(fake.Calls))
	}
}
