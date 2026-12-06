package publish

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/Tollcraft/RealmBudget/internal/exec"
	"github.com/Tollcraft/RealmBudget/internal/report"
)

func sampleRequest() Request {
	return Request{
		RealmPath:   "gno.land/r/example/counter",
		ToolVersion: "0.1.0",
		Source:      "gnodev",
		Funcs: []FuncCost{
			{Name: "Increment", Gas: 100000, Max: 150000, Status: "pass"},
		},
		LintErrors: 0,
		LintWarns:  2,
		ReportHash: "sha256:" + strings.Repeat("a", 64),
	}
}

func sampleOpts() Options {
	return Options{
		BoardPath: "gno.land/r/deployer/budgetboard",
		ChainID:   "dev",
		Remote:    "http://127.0.0.1:26657",
		Key:       "mykey",
	}
}

func TestBuildSuccess(t *testing.T) {
	plan, err := Build(sampleRequest(), sampleOpts())
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if plan.Path != "gnokey" {
		t.Errorf("Path = %q, want gnokey", plan.Path)
	}
	if plan.Key != "mykey" {
		t.Errorf("Key = %q", plan.Key)
	}
	got := strings.Join(plan.Args, " ")
	for _, want := range []string{
		"maketx call",
		"-pkgpath gno.land/r/deployer/budgetboard",
		"-func Publish",
		"-args gno.land/r/example/counter",
		"-args 0.1.0",
		"-args gnodev",
		"-args Increment:100000:150000:pass",
		"-args 0",
		"-args 2",
		"-gas-fee 1000000ugnot",
		"-gas-wanted 80000000",
		"-chainid dev",
		"-remote http://127.0.0.1:26657",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("args %q does not contain %q", got, want)
		}
	}
	if strings.Contains(got, "-insecure-password-stdin") {
		t.Errorf("insecure flag present without opt-in")
	}
}

func TestBuildInsecureFlag(t *testing.T) {
	opts := sampleOpts()
	opts.InsecurePasswordStdin = true
	plan, err := Build(sampleRequest(), opts)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if !strings.Contains(strings.Join(plan.Args, " "), "-insecure-password-stdin") {
		t.Errorf("insecure flag missing")
	}
}

func TestBuildDefaults(t *testing.T) {
	opts := sampleOpts()
	opts.GasFee = ""
	opts.GasWanted = 0
	plan, err := Build(sampleRequest(), opts)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	got := strings.Join(plan.Args, " ")
	if !strings.Contains(got, "-gas-fee 1000000ugnot") {
		t.Errorf("default gas fee missing: %s", got)
	}
	if !strings.Contains(got, "-gas-wanted 80000000") {
		t.Errorf("default gas wanted missing: %s", got)
	}
}

func TestBuildWireMultipleFuncs(t *testing.T) {
	req := sampleRequest()
	req.Funcs = []FuncCost{
		{Name: "A", Gas: 1, Max: 2, Status: "pass"},
		{Name: "B", Gas: 3, Max: 0, Status: "unbudgeted"},
	}
	plan, err := Build(req, sampleOpts())
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	got := strings.Join(plan.Args, " ")
	if !strings.Contains(got, "-args A:1:2:pass;B:3:0:unbudgeted") {
		t.Errorf("wire format wrong: %s", got)
	}
}

func TestBuildValidations(t *testing.T) {
	cases := []struct {
		name string
		mut  func(*Request, *Options)
	}{
		{"bad realm", func(r *Request, _ *Options) { r.RealmPath = "gno.land/p/x" }},
		{"long realm", func(r *Request, _ *Options) { r.RealmPath = "gno.land/r/" + strings.Repeat("a", 200) }},
		{"pipe realm", func(r *Request, _ *Options) { r.RealmPath += "|" }},
		{"bad board", func(_ *Request, o *Options) { o.BoardPath = "nope" }},
		{"no chain", func(_ *Request, o *Options) { o.ChainID = "" }},
		{"no remote", func(_ *Request, o *Options) { o.Remote = "" }},
		{"no key", func(_ *Request, o *Options) { o.Key = "" }},
		{"too many funcs", func(r *Request, _ *Options) {
			r.Funcs = make([]FuncCost, MaxFunctions+1)
			for i := range r.Funcs {
				r.Funcs[i] = FuncCost{Name: "F", Gas: 1, Max: 1, Status: "pass"}
			}
		}},
		{"bad func name", func(r *Request, _ *Options) { r.Funcs[0].Name = "bad-name" }},
		{"negative gas", func(r *Request, _ *Options) { r.Funcs[0].Gas = -1 }},
		{"bad status", func(r *Request, _ *Options) { r.Funcs[0].Status = "nope" }},
		{"bad hash", func(r *Request, _ *Options) { r.ReportHash = "sha256:abc" }},
		{"negative lint", func(r *Request, _ *Options) { r.LintErrors = -1 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := sampleRequest()
			opts := sampleOpts()
			tc.mut(&req, &opts)
			if _, err := Build(req, opts); err == nil {
				t.Fatalf("expected error, got nil")
			}
		})
	}
}

func TestFromReport(t *testing.T) {
	r := report.Report{
		Schema:      report.CurrentSchema,
		ToolVersion: "0.1.0",
		Source:      "gnodev",
		Realm:       "gno.land/r/example/counter",
		Calls: []report.Call{
			{Name: "Increment", Func: "Increment", Gas: 100, MaxGas: 150, Status: report.StatusPass},
		},
		Lint: report.Lint{Errors: 1, Warnings: 2},
	}
	req, err := FromReport(r)
	if err != nil {
		t.Fatalf("FromReport: %v", err)
	}
	if req.RealmPath != r.Realm {
		t.Errorf("realm = %q", req.RealmPath)
	}
	if req.LintErrors != 1 || req.LintWarns != 2 {
		t.Errorf("lint counts = %d/%d", req.LintErrors, req.LintWarns)
	}
	if len(req.Funcs) != 1 || req.Funcs[0].Status != "pass" {
		t.Errorf("funcs = %+v", req.Funcs)
	}
	hash, _ := report.Hash(r)
	if req.ReportHash != hash {
		t.Errorf("hash mismatch: %s vs %s", req.ReportHash, hash)
	}
	// stored hash must match
	r2 := r
	r2.Hash = hash
	req2, err := FromReport(r2)
	if err != nil {
		t.Fatalf("FromReport with stored hash: %v", err)
	}
	if req2.ReportHash != hash {
		t.Errorf("hash = %s", req2.ReportHash)
	}
}

func TestFromReportBadHash(t *testing.T) {
	r := report.Report{
		Schema: report.CurrentSchema,
		Realm:  "gno.land/r/example/counter",
		Calls:  []report.Call{{Name: "X", Status: report.StatusPass}},
	}
	r.Hash = "sha256:" + strings.Repeat("b", 64)
	if _, err := FromReport(r); err == nil {
		t.Fatal("expected hash mismatch error")
	}
}

func TestFromReportBadSchema(t *testing.T) {
	r := report.Report{Schema: 99, Realm: "gno.land/r/example/counter"}
	if _, err := FromReport(r); err == nil {
		t.Fatal("expected schema error")
	}
}

func TestParseResult(t *testing.T) {
	cases := []struct {
		name   string
		stdout string
		want   error
	}{
		{"ok", "ok\nOK!\n", nil},
		{"error", "error: bad input\n", nil}, // returns error
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ParseResult(tc.stdout)
			if tc.name == "error" {
				if err == nil {
					t.Fatal("expected error")
				}
				if !strings.Contains(err.Error(), "error: bad input") {
					t.Errorf("err = %v", err)
				}
			} else {
				if err != nil {
					t.Errorf("err = %v", err)
				}
			}
		})
	}
	_ = errors.New
}

func TestExecute(t *testing.T) {
	fake := &exec.Fake{
		Responses: []exec.Output{{Stdout: []byte("ok\nOK!\n"), ExitCode: 0}},
	}
	plan, err := Build(sampleRequest(), sampleOpts())
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	out, err := Execute(context.Background(), fake, plan, nil)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if out.ExitCode != 0 {
		t.Errorf("exit = %d", out.ExitCode)
	}
	if len(fake.Calls) != 1 {
		t.Fatalf("calls = %d", len(fake.Calls))
	}
	cmd := fake.Calls[0]
	if cmd.Path != "gnokey" {
		t.Errorf("path = %q", cmd.Path)
	}
	if cmd.Args[len(cmd.Args)-1] != "mykey" {
		t.Errorf("last arg = %q, want key", cmd.Args[len(cmd.Args)-1])
	}
}

func TestExecuteStdinForwarded(t *testing.T) {
	fake := &exec.Fake{Responses: []exec.Output{{Stdout: []byte("ok\n"), ExitCode: 0}}}
	plan, _ := Build(sampleRequest(), sampleOpts())
	// use a temp file handle
	f, err := osCreateTemp(t)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	_, err = Execute(context.Background(), fake, plan, f)
	if err != nil {
		t.Fatal(err)
	}
	if fake.Calls[0].StdinFile != f {
		t.Errorf("stdin not forwarded")
	}
}

// helper to avoid import cycle naming
func osCreateTemp(t *testing.T) (*os.File, error) {
	t.Helper()
	return os.CreateTemp(t.TempDir(), "pass")
}

func TestExecuteNilRunner(t *testing.T) {
	plan, _ := Build(sampleRequest(), sampleOpts())
	if _, err := Execute(context.Background(), nil, plan, nil); err == nil {
		t.Fatal("expected error")
	}
}

// keep json import used
var _ = json.Marshal
