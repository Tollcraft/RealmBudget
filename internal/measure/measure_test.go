package measure

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Tollcraft/RealmBudget/internal/exec"
)

func readFixture(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join("..", "..", "testdata", "gnokey", name)
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return string(body)
}

func newSource(t *testing.T, responses ...exec.Output) (*GNOKEYSource, *exec.Fake) {
	t.Helper()
	fake := &exec.Fake{Responses: responses}
	return &GNOKEYSource{
		PackagePath: "gno.land/r/realmbudget/sample",
		ChainID:     "dev",
		Remote:      "http://127.0.0.1:26657",
		Key:         "mykey",
		Runner:      fake,
	}, fake
}

func TestParseFixtures(t *testing.T) {
	cases := []struct {
		file    string
		gas     int64
		delta   int64
		fee     int64
		status  string
		errText string
	}{
		{
			file:   "increment.txt",
			gas:    1678077,
			delta:  10,
			fee:    1000,
			status: StatusPass,
		},
		{
			file:   "args-add.txt",
			gas:    1687932,
			delta:  10,
			fee:    1000,
			status: StatusPass,
		},
		{
			file:    "send-failed.txt",
			gas:     1967213,
			status:  StatusFailed,
			errText: "never read",
		},
		{
			// A realm refusal is a normal return value, so the receipt has an OK
			// line and a gas figure. It is still a failed call (2.10).
			file:    "publish-refused.txt",
			gas:     2821647,
			status:  StatusFailed,
			errText: "error: invalid summary",
		},
	}

	for _, tc := range cases {
		t.Run(tc.file, func(t *testing.T) {
			result, err := ParseOutput(readFixture(t, tc.file))
			if err != nil {
				t.Fatalf("ParseOutput: %v", err)
			}
			if result.Gas != tc.gas {
				t.Errorf("Gas = %d, want %d", result.Gas, tc.gas)
			}
			if result.StorageDelta != tc.delta {
				t.Errorf("StorageDelta = %d, want %d", result.StorageDelta, tc.delta)
			}
			if result.StorageFee != tc.fee {
				t.Errorf("StorageFee = %d, want %d", result.StorageFee, tc.fee)
			}
			if result.Status != tc.status {
				t.Errorf("Status = %q, want %q", result.Status, tc.status)
			}
			if tc.errText != "" && !strings.Contains(result.Error, tc.errText) {
				t.Errorf("Error = %q, want it to contain %q", result.Error, tc.errText)
			}
		})
	}
}

func TestParseOutputMalformed(t *testing.T) {
	if _, err := ParseOutput("Enter password.\nOK!\n"); err == nil {
		t.Fatal("ParseOutput accepted a receipt without GAS USED")
	}
	if _, err := ParseOutput("GAS USED:   lots\n"); err == nil {
		t.Fatal("ParseOutput accepted a non-numeric gas value")
	}
}

func TestMeasureBuildsCommand(t *testing.T) {
	source, fake := newSource(t, exec.Output{Stdout: []byte(readFixture(t, "increment.txt"))})
	result, err := source.Measure(context.Background(), Call{Name: "Increment", Func: "Increment"})
	if err != nil {
		t.Fatalf("Measure: %v", err)
	}
	if result.Name != "Increment" || result.Func != "Increment" {
		t.Errorf("Name, Func = %q, %q", result.Name, result.Func)
	}
	if result.Gas != 1678077 || result.Status != StatusPass {
		t.Errorf("Gas, Status = %d, %q", result.Gas, result.Status)
	}

	if len(fake.Calls) != 1 {
		t.Fatalf("len(Calls) = %d, want 1", len(fake.Calls))
	}
	command := fake.Calls[0]
	if command.Path != "gnokey" {
		t.Errorf("Path = %q, want gnokey", command.Path)
	}
	joined := strings.Join(command.Args, " ")
	for _, want := range []string{
		"maketx call",
		"-pkgpath gno.land/r/realmbudget/sample",
		"-func Increment",
		"-gas-fee 1000000ugnot",
		"-gas-wanted 1000000000",
		"-chainid dev",
		"-remote http://127.0.0.1:26657",
		"-simulate only mykey",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("command %q does not contain %q", joined, want)
		}
	}
	if strings.Contains(joined, "-send") || strings.Contains(joined, "-args") {
		t.Errorf("command %q sets -send or -args when the call has none", joined)
	}
}

func TestMeasureArgsAndSend(t *testing.T) {
	source, fake := newSource(t, exec.Output{Stdout: []byte(readFixture(t, "args-add.txt"))})
	_, err := source.Measure(context.Background(), Call{
		Name: "Add",
		Func: "Add",
		Args: []string{"5"},
		Send: "10ugnot",
	})
	if err != nil {
		t.Fatalf("Measure: %v", err)
	}
	joined := strings.Join(fake.Calls[0].Args, " ")
	for _, want := range []string{"-args 5", "-send 10ugnot"} {
		if !strings.Contains(joined, want) {
			t.Errorf("command %q does not contain %q", joined, want)
		}
	}
}

func TestMeasureMultipleArgs(t *testing.T) {
	source, fake := newSource(t, exec.Output{Stdout: []byte(readFixture(t, "increment.txt"))})
	_, err := source.Measure(context.Background(), Call{
		Name: "Add",
		Func: "Add",
		Args: []string{"5", "7"},
	})
	if err != nil {
		t.Fatalf("Measure: %v", err)
	}
	joined := strings.Join(fake.Calls[0].Args, " ")
	if !strings.Contains(joined, "-args 5 -args 7") {
		t.Errorf("command %q does not pass one -args flag per argument", joined)
	}
	if strings.Contains(joined, "5,7") {
		t.Errorf("command %q joins arguments with a comma", joined)
	}
}

func TestMeasureFailedSend(t *testing.T) {
	source, _ := newSource(t, exec.Output{Stdout: []byte(readFixture(t, "send-failed.txt")), ExitCode: 1})
	result, err := source.Measure(context.Background(), Call{
		Name: "Increment",
		Func: "Increment",
		Send: "10ugnot",
	})
	if err != nil {
		t.Fatalf("Measure returned an error for a failed call: %v", err)
	}
	if result.Status != StatusFailed {
		t.Errorf("Status = %q, want failed", result.Status)
	}
	if result.Gas != 1967213 {
		t.Errorf("Gas = %d, want the gas the failed call still used", result.Gas)
	}
	if !strings.Contains(result.Error, "never read") {
		t.Errorf("Error = %q, want the receipt failure text", result.Error)
	}
}

func TestMeasureParseDrift(t *testing.T) {
	source, _ := newSource(t, exec.Output{Stdout: []byte("gnokey: something changed\n")})
	if _, err := source.Measure(context.Background(), Call{Name: "Increment", Func: "Increment"}); err == nil {
		t.Fatal("Measure accepted output with no receipt and a zero exit")
	}
}

func TestMeasureRejectsSetup(t *testing.T) {
	source, _ := newSource(t)
	_, err := source.Measure(context.Background(), Call{Name: "Increment", Func: "Increment", Setup: []string{"Seed"}})
	if err == nil || !strings.Contains(err.Error(), "use Run") {
		t.Fatalf("Measure error = %v, want a pointer to Run", err)
	}
}

func TestRunAppliesSetupOnceAndMeasuresAll(t *testing.T) {
	receipt := exec.Output{Stdout: []byte(readFixture(t, "increment.txt"))}
	source, fake := newSource(t, receipt, receipt, receipt, receipt)
	results, err := source.Run(context.Background(), Scenario{Calls: []Call{
		{Name: "Seed", Func: "Increment"},
		{Name: "Add", Func: "Add", Args: []string{"5"}, Setup: []string{"Seed"}},
		{Name: "Double", Func: "Double", Setup: []string{"Seed"}},
	}})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(results) != 3 {
		t.Fatalf("len(results) = %d, want 3", len(results))
	}
	for i, want := range []string{"Seed", "Add", "Double"} {
		if results[i].Name != want {
			t.Errorf("results[%d].Name = %q, want %q", i, results[i].Name, want)
		}
	}

	if len(fake.Calls) != 4 {
		t.Fatalf("len(Calls) = %d, want 4", len(fake.Calls))
	}
	if !strings.Contains(strings.Join(fake.Calls[0].Args, " "), "-simulate only") {
		t.Errorf("first call %q is not simulated", fake.Calls[0].Args)
	}
	setup := strings.Join(fake.Calls[1].Args, " ")
	if strings.Contains(setup, "-simulate") {
		t.Errorf("setup call %q is simulated, so it cannot change state", setup)
	}
	if !strings.Contains(setup, "-func Increment") || !strings.Contains(setup, "mykey") {
		t.Errorf("setup call %q does not run the named call", setup)
	}
	simulated := 0
	for _, command := range fake.Calls {
		if strings.Contains(strings.Join(command.Args, " "), "-simulate only") {
			simulated++
		}
	}
	if simulated != 3 {
		t.Errorf("simulated calls = %d, want 3 measured calls and one real setup", simulated)
	}
}

func TestRunSetupFailureStops(t *testing.T) {
	source, fake := newSource(t,
		exec.Output{Stdout: []byte(readFixture(t, "increment.txt"))},
		exec.Output{Stdout: []byte(readFixture(t, "send-failed.txt")), ExitCode: 1},
	)
	_, err := source.Run(context.Background(), Scenario{Calls: []Call{
		{Name: "Seed", Func: "Increment"},
		{Name: "Add", Func: "Add", Setup: []string{"Seed"}},
	}})
	if err == nil {
		t.Fatal("Run accepted a failed setup call")
	}
	for _, want := range []string{`setup call "Seed" failed`, `measure "Add"`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("Run error = %v, want %q", err, want)
		}
	}
	if len(fake.Calls) != 2 {
		t.Errorf("len(Calls) = %d, want the measured Seed and the failed setup", len(fake.Calls))
	}
}

func TestRunRejectsUnknownSetup(t *testing.T) {
	source, fake := newSource(t, exec.Output{Stdout: []byte(readFixture(t, "increment.txt"))})
	_, err := source.Run(context.Background(), Scenario{Calls: []Call{
		{Name: "Add", Func: "Add", Setup: []string{"Missing"}},
	}})
	if err == nil || !strings.Contains(err.Error(), "is not in the scenario") {
		t.Fatalf("Run error = %v, want the unknown setup error", err)
	}
	if len(fake.Calls) != 0 {
		t.Errorf("Run ran %d calls before rejecting the scenario", len(fake.Calls))
	}
}

func TestRunPanickingCallIsFailed(t *testing.T) {
	source, _ := newSource(t, exec.Output{Stdout: []byte("GAS USED:   1000\nSTORAGE DELTA:  0 bytes\nSTORAGE FEE:    0ugnot\nData: panic: boom\n")})
	results, err := source.Run(context.Background(), Scenario{Calls: []Call{
		{Name: "Increment", Func: "Increment"},
	}})
	if err != nil {
		t.Fatalf("Run dropped a panicking call: %v", err)
	}
	if len(results) != 1 || results[0].Status != StatusFailed {
		t.Fatalf("results = %+v, want one failed result", results)
	}
	if results[0].Gas != 1000 || !strings.Contains(results[0].Error, "panic") {
		t.Errorf("result = %+v, want the consumed gas and the panic text", results[0])
	}
}

func TestMeasureNoRunner(t *testing.T) {
	source := &GNOKEYSource{PackagePath: "gno.land/r/realmbudget/sample"}
	if _, err := source.Measure(context.Background(), Call{Name: "Increment", Func: "Increment"}); err == nil {
		t.Fatal("Measure ran without a runner")
	}
}
