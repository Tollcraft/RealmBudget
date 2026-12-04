package measure

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"net"
	"os"
	stdos "os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/Tollcraft/RealmBudget/internal/exec"
)

const (
	liveRealmPath = "gno.land/r/myname/myrealm"
	liveKeyName   = "livekey"
)

var addressPattern = regexp.MustCompile(`addr: (g1[a-z0-9]+)`)

// stdinRunner feeds input and the isolated GNOHOME to gnokey. Only the live
// test uses it. The program never reads or stores a passphrase (D9, D11).
type stdinRunner struct {
	base  exec.OSRunner
	stdin []byte
	env   []string
}

func (r stdinRunner) Run(ctx context.Context, cmd exec.Command) (exec.Output, error) {
	cmd.Stdin = r.stdin
	cmd.Env = append(cmd.Env, r.env...)
	return r.base.Run(ctx, cmd)
}

func randomPassword(t *testing.T) string {
	t.Helper()
	body := make([]byte, 16)
	if _, err := rand.Read(body); err != nil {
		t.Fatalf("random password: %v", err)
	}
	return hex.EncodeToString(body)
}

func freeAddress(t *testing.T) string {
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

// TestLiveMeasureMatchesFixture starts its own gnodev on the vendored realm in
// a temporary GNOHOME and a free port, then runs a real call through measure
// and compares it with the recorded fixture. No clean checkout state is needed
// beyond the Gno toolchain. It is opt-in with REALMBUDGET_LIVE=1.
func TestLiveMeasureMatchesFixture(t *testing.T) {
	if os.Getenv("REALMBUDGET_LIVE") != "1" {
		t.Skip("set REALMBUDGET_LIVE=1 to start a temporary gnodev and measure")
	}
	gnodev, err := stdos.LookPath("gnodev")
	if err != nil {
		t.Skip("gnodev is not installed; see AGENTS.md")
	}
	if _, err := stdos.LookPath("gnokey"); err != nil {
		t.Skip("gnokey is not installed; see AGENTS.md")
	}

	home := t.TempDir()
	env := []string{"GNOHOME=" + home}
	password := randomPassword(t)
	runner := exec.OSRunner{Timeout: 30 * time.Second}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	created, err := runner.Run(ctx, exec.Command{
		Path:  "gnokey",
		Args:  []string{"add", "-insecure-password-stdin", "-nobackup", "-quiet", liveKeyName},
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
	match := addressPattern.FindSubmatch(listed.Stdout)
	if match == nil {
		t.Fatalf("gnokey list has no address:\n%s", listed.Stdout)
	}
	address := string(match[1])

	rpcAddress := freeAddress(t)
	remote := "http://" + rpcAddress

	realmDir := filepath.Join("..", "..", "testdata", "live-realm")
	node := stdos.CommandContext(ctx, gnodev,
		"local", "-home", home, "-no-web", "-node-rpc-listener", rpcAddress, realmDir)
	var nodeOutput bytes.Buffer
	node.Stdout = &nodeOutput
	node.Stderr = &nodeOutput
	if err := node.Start(); err != nil {
		t.Fatalf("start gnodev: %v", err)
	}
	t.Cleanup(func() {
		cancel()
		done := make(chan error, 1)
		go func() { done <- node.Wait() }()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			t.Log("gnodev did not exit after cancel")
		}
	})

	deadline := time.Now().Add(60 * time.Second)
	for {
		query, queryErr := runner.Run(ctx, exec.Command{
			Path: "gnokey",
			Args: []string{"query", "bank/balances/" + address, "-remote", remote},
			Env:  env,
		})
		if queryErr == nil && query.ExitCode == 0 && strings.Contains(string(query.Stdout), "ugnot") {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("gnodev did not answer queries: %v\n%s", queryErr, nodeOutput.String())
		}
		time.Sleep(250 * time.Millisecond)
	}

	source := &GNOKEYSource{
		PackagePath:           liveRealmPath,
		ChainID:               "dev",
		Remote:                remote,
		Key:                   liveKeyName,
		InsecurePasswordStdin: true,
		Runner: stdinRunner{
			base:  runner,
			stdin: []byte(password + "\n"),
			env:   env,
		},
	}

	// Simulated gas is not reproducible across signers: a fresh key measured
	// 1678077 or 1678153 on one node, depending on the key, and a real
	// transaction moved a later measurement to about 1345k. The comparison
	// therefore repeats the call with the same key and state and requires an
	// exact match, then checks the storage delta and fee, which do not depend
	// on the signer. The fixture's gas is a recorded reference, not a target,
	// and the budget below is a hard ceiling above the highest cold
	// measurement (D12).
	const gasBudget = 1678200
	first, err := source.Measure(ctx, Call{Name: "Increment", Func: "Increment"})
	if err != nil {
		t.Fatalf("Measure through the real runner: %v", err)
	}
	second, err := source.Measure(ctx, Call{Name: "Increment", Func: "Increment"})
	if err != nil {
		t.Fatalf("Measure the second time: %v", err)
	}

	if first.Status != StatusPass || second.Status != StatusPass {
		t.Fatalf("live status = %q and %q: %s", first.Status, second.Status, first.Error)
	}
	if first != second {
		t.Errorf("two runs with the same key and state differ: %+v and %+v", first, second)
	}
	if first.Gas > gasBudget {
		t.Errorf("Gas = %d, over the budget %d", first.Gas, gasBudget)
	}

	want, err := ParseOutput(readFixture(t, "increment.txt"))
	if err != nil {
		t.Fatalf("parse fixture: %v", err)
	}
	if first.StorageDelta != want.StorageDelta {
		t.Errorf("StorageDelta = %d, fixture says %d", first.StorageDelta, want.StorageDelta)
	}
	if first.StorageFee != want.StorageFee {
		t.Errorf("StorageFee = %d, fixture says %d", first.StorageFee, want.StorageFee)
	}
	t.Logf("live: two runs agree at gas=%d delta=%d fee=%d status=%s; budget=%d, the fixture gas %d is a signer-dependent reference",
		first.Gas, first.StorageDelta, first.StorageFee, first.Status, gasBudget, want.Gas)
}
