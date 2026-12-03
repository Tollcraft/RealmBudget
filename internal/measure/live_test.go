package measure

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/Tollcraft/RealmBudget/internal/exec"
)

// stdinRunner feeds input to gnokey. Only the live test uses it, for the
// throwaway development key. The CLI never sets it (D9).
type stdinRunner struct {
	exec.OSRunner
	stdin []byte
}

func (r stdinRunner) Run(ctx context.Context, cmd exec.Command) (exec.Output, error) {
	cmd.Stdin = r.stdin
	return r.OSRunner.Run(ctx, cmd)
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

// TestLiveMeasureMatchesFixture runs the real os runner against a local
// gnodev and compares the numbers with the recorded fixture. It is opt-in:
// REALMBUDGET_LIVE=1, REALMBUDGET_KEY_PASSWORD set, and gnodev running.
func TestLiveMeasureMatchesFixture(t *testing.T) {
	if os.Getenv("REALMBUDGET_LIVE") != "1" {
		t.Skip("set REALMBUDGET_LIVE=1 with gnodev running to use the real runner")
	}
	password := os.Getenv("REALMBUDGET_KEY_PASSWORD")
	if password == "" {
		t.Skip("set REALMBUDGET_KEY_PASSWORD for the development key")
	}

	source := &GNOKEYSource{
		PackagePath:           envOr("REALMBUDGET_PKG_PATH", "gno.land/r/myname/myrealm"),
		ChainID:               envOr("REALMBUDGET_CHAIN_ID", "dev"),
		Remote:                envOr("REALMBUDGET_REMOTE", "http://127.0.0.1:26657"),
		Key:                   envOr("REALMBUDGET_KEY", "alice"),
		InsecurePasswordStdin: true,
		Runner: stdinRunner{
			OSRunner: exec.OSRunner{Timeout: 30 * time.Second},
			stdin:    []byte(password + "\n"),
		},
	}

	result, err := source.Measure(context.Background(), Call{Name: "Increment", Func: "Increment"})
	if err != nil {
		t.Fatalf("Measure through the real runner: %v", err)
	}

	if result.Status != StatusPass {
		t.Logf("live failure text: %s", result.Error)
	}

	want, err := ParseOutput(readFixture(t, "increment.txt"))
	if err != nil {
		t.Fatalf("parse fixture: %v", err)
	}
	if result.Gas != want.Gas {
		t.Errorf("Gas = %d, fixture says %d", result.Gas, want.Gas)
	}
	if result.StorageDelta != want.StorageDelta {
		t.Errorf("StorageDelta = %d, fixture says %d", result.StorageDelta, want.StorageDelta)
	}
	if result.StorageFee != want.StorageFee {
		t.Errorf("StorageFee = %d, fixture says %d", result.StorageFee, want.StorageFee)
	}
	if result.Status != want.Status {
		t.Errorf("Status = %q, fixture says %q", result.Status, want.Status)
	}
	t.Logf("live: gas=%d delta=%d fee=%d status=%s", result.Gas, result.StorageDelta, result.StorageFee, result.Status)
}
