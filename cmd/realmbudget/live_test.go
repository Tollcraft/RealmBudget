package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	stdos "os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/Tollcraft/RealmBudget/internal/exec"
	"github.com/Tollcraft/RealmBudget/internal/report"
)

const liveCheckKey = "livecheckkey"

var liveAddressPattern = regexp.MustCompile(`addr: (g1[a-z0-9]+)`)

// TestLiveCheckEndToEnd starts gnodev on testdata/live-realm, writes a config
// with a real budget, and runs the check command through run() with the
// passphrase piped through the opt-in stdin flag. A second run with a budget
// of 1 must exit 1. It is opt-in with REALMBUDGET_LIVE=1.
func TestLiveCheckEndToEnd(t *testing.T) {
	if os.Getenv("REALMBUDGET_LIVE") != "1" {
		t.Skip("set REALMBUDGET_LIVE=1 to start a temporary gnodev and run check")
	}
	for _, name := range []string{"gnodev", "gnokey"} {
		if _, err := stdos.LookPath(name); err != nil {
			t.Skipf("%s is not installed; see AGENTS.md", name)
		}
	}

	home := t.TempDir()
	t.Setenv("GNOHOME", home)
	env := []string{"GNOHOME=" + home}
	password := livePassword(t)
	runner := exec.OSRunner{Timeout: 30 * time.Second}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	created, err := runner.Run(ctx, exec.Command{
		Path:  "gnokey",
		Args:  []string{"add", "-insecure-password-stdin", "-nobackup", "-quiet", liveCheckKey},
		Env:   env,
		Stdin: []byte(password + "\n" + password + "\n"),
	})
	if err != nil || created.ExitCode != 0 {
		t.Fatalf("gnokey add: %v\n%s%s", err, created.Stdout, created.Stderr)
	}

	listed, err := runner.Run(ctx, exec.Command{Path: "gnokey", Args: []string{"list"}, Env: env})
	if err != nil || listed.ExitCode != 0 {
		t.Fatalf("gnokey list: %v\n%s%s", err, listed.Stdout, listed.Stderr)
	}
	match := liveAddressPattern.FindSubmatch(listed.Stdout)
	if match == nil {
		t.Fatalf("gnokey list has no address:\n%s", listed.Stdout)
	}
	address := string(match[1])

	port := liveFreeAddress(t)
	remote := "http://" + port
	realmDir := filepath.Join("..", "..", "testdata", "live-realm")

	gnodev := stdos.CommandContext(ctx, "gnodev", "local",
		"-home", home, "-no-web", "-node-rpc-listener", port, realmDir)
	var nodeLog bytes.Buffer
	gnodev.Stdout = &nodeLog
	gnodev.Stderr = &nodeLog
	if err := gnodev.Start(); err != nil {
		t.Fatalf("start gnodev: %v", err)
	}
	defer func() {
		_ = gnodev.Process.Kill()
		_, _ = gnodev.Process.Wait()
	}()

	liveWaitForNode(t, ctx, runner, env, remote, address, &nodeLog)

	goodPath := filepath.Join(t.TempDir(), "good.toml")
	liveWriteConfig(t, goodPath, remote, 2000000)
	code, body, stderr := liveRunCheck(t, goodPath, password)
	if code != exitPass {
		t.Fatalf("good check exit = %d, want %d\nstdout: %s\nstderr: %s", code, exitPass, body, stderr)
	}
	var document report.Report
	if err := json.Unmarshal(body, &document); err != nil {
		t.Fatalf("good check JSON: %v\n%s", err, body)
	}
	if document.Realm != "gno.land/r/myname/myrealm" {
		t.Errorf("realm = %q", document.Realm)
	}
	if len(document.Calls) != 1 || document.Calls[0].Status != report.StatusPass {
		t.Errorf("calls = %+v", document.Calls)
	}
	if document.Hash == "" {
		t.Error("good check JSON has no hash")
	}

	badPath := filepath.Join(t.TempDir(), "bad.toml")
	liveWriteConfig(t, badPath, remote, 1)
	code, body, stderr = liveRunCheck(t, badPath, password)
	if code != exitViolation {
		t.Fatalf("bad check exit = %d, want %d\nstderr: %s", code, exitViolation, stderr)
	}
	if !strings.Contains(string(body), `"status":"over"`) {
		t.Errorf("bad check did not report over:\n%s", body)
	}
}

// liveRunCheck calls run with os.Stdin, os.Stdout and os.Stderr redirected:
// a pipe feeds the passphrase to gnokey and temporary files capture output.
func liveRunCheck(t *testing.T, configPath, password string) (int, []byte, string) {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("stdin pipe: %v", err)
	}
	stdoutFile, err := os.CreateTemp(t.TempDir(), "stdout")
	if err != nil {
		t.Fatalf("stdout file: %v", err)
	}
	stderrFile, err := os.CreateTemp(t.TempDir(), "stderr")
	if err != nil {
		t.Fatalf("stderr file: %v", err)
	}

	oldStdin, oldStdout, oldStderr := os.Stdin, os.Stdout, os.Stderr
	os.Stdin, os.Stdout, os.Stderr = reader, stdoutFile, stderrFile
	written := make(chan error, 1)
	go func() {
		_, err := io.WriteString(writer, password+"\n")
		if closeErr := writer.Close(); err == nil {
			err = closeErr
		}
		written <- err
	}()

	code := run([]string{
		"check",
		"--config=" + configPath,
		"--format=json",
		"--timeout=60s",
		"--insecure-password-stdin",
	})

	os.Stdin, os.Stdout, os.Stderr = oldStdin, oldStdout, oldStderr
	_ = reader.Close()
	if err := <-written; err != nil {
		t.Fatalf("write passphrase: %v", err)
	}

	stdout, err := os.ReadFile(stdoutFile.Name())
	if err != nil {
		t.Fatalf("read stdout: %v", err)
	}
	stderr, err := os.ReadFile(stderrFile.Name())
	if err != nil {
		t.Fatalf("read stderr: %v", err)
	}
	return code, stdout, string(stderr)
}

func liveWriteConfig(t *testing.T, path, remote string, maxGas int64) {
	t.Helper()
	body := fmt.Sprintf(`[realm]
path = "gno.land/r/myname/myrealm"
dir = "../../testdata/live-realm"

[node]
source = "gnodev"
remote = %q
chain_id = "dev"
key = %q

[[call]]
name = "Increment"
func = "Increment"
max_gas = %d

[lint]
fail_on = "error"
`, remote, liveCheckKey, maxGas)
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
}

func liveWaitForNode(t *testing.T, ctx context.Context, runner exec.OSRunner, env []string, remote, address string, nodeLog *bytes.Buffer) {
	t.Helper()
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		out, err := runner.Run(ctx, exec.Command{
			Path: "gnokey",
			Args: []string{"query", "bank/balances/" + address, "-remote", remote},
			Env:  env,
		})
		if err == nil && out.ExitCode == 0 {
			return
		}
		time.Sleep(time.Second)
	}
	t.Fatalf("node did not answer a bank query:\n%s", nodeLog.String())
}

func livePassword(t *testing.T) string {
	t.Helper()
	body := make([]byte, 16)
	if _, err := rand.Read(body); err != nil {
		t.Fatalf("random password: %v", err)
	}
	return hex.EncodeToString(body)
}

func liveFreeAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("find a free port: %v", err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatalf("release the port: %v", err)
	}
	return address
}
