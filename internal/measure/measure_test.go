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

func TestMeasureSetupNotImplemented(t *testing.T) {
	source, _ := newSource(t)
	_, err := source.Measure(context.Background(), Call{Name: "Increment", Func: "Increment", Setup: []string{"List"}})
	if err == nil || !strings.Contains(err.Error(), "ROADMAP 1.5") {
		t.Fatalf("Measure error = %v, want the setup deferral", err)
	}
}

func TestMeasureNoRunner(t *testing.T) {
	source := &GNOKEYSource{PackagePath: "gno.land/r/realmbudget/sample"}
	if _, err := source.Measure(context.Background(), Call{Name: "Increment", Func: "Increment"}); err == nil {
		t.Fatal("Measure ran without a runner")
	}
}
