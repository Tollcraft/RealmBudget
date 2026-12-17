package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// base is a minimal valid budget file. Each invalid case edits it.
const base = `[realm]
path = "gno.land/r/realmbudget/sample"
dir = "./realm"

[node]
source = "gnodev"
remote = "127.0.0.1:26657"
chain_id = "dev"
key = "mykey"

[[call]]
name = "Increment"
func = "Increment"
args = []
max_gas = 150000

[lint]
fail_on = "error"
`

type invalidCase struct {
	name      string
	old       string
	new       string
	wantField string
	wantKind  string // "validation" or "syntax"
}

func TestDecodeValid(t *testing.T) {
	cfg, err := Decode([]byte(base))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if got, want := cfg.Realm.Path, "gno.land/r/realmbudget/sample"; got != want {
		t.Errorf("Realm.Path = %q, want %q", got, want)
	}
	if got, want := cfg.Node.Source, "gnodev"; got != want {
		t.Errorf("Node.Source = %q, want %q", got, want)
	}
	if len(cfg.Calls) != 1 {
		t.Fatalf("len(Calls) = %d, want 1", len(cfg.Calls))
	}
	call := cfg.Calls[0]
	if call.MaxGas == nil || *call.MaxGas != 150000 {
		t.Errorf("Calls[0].MaxGas = %v, want 150000", call.MaxGas)
	}
	if call.Args == nil || len(call.Args) != 0 {
		t.Errorf("Calls[0].Args = %#v, want empty, non-nil", call.Args)
	}
	if got, want := cfg.Lint.FailOn, "error"; got != want {
		t.Errorf("Lint.FailOn = %q, want %q", got, want)
	}
}

func TestDecodeDefaults(t *testing.T) {
	const file = `[realm]
path = "gno.land/r/realmbudget/sample"
dir = "./realm"

[node]
source = "testnet"
remote = "https://rpc.onyx.testnets.gno.land:443"
chain_id = "onyx-1"
key = "mykey"

[[call]]
name = "List"
func = "List"

[[call]]
name = "Page"
func = "Page"
args = ["2"]
setup = ["List"]
`
	cfg, err := Decode([]byte(file))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if got, want := cfg.Lint.FailOn, defaultFailOn; got != want {
		t.Errorf("Lint.FailOn = %q, want the strict default %q", got, want)
	}
	if cfg.Calls[0].MaxGas != nil {
		t.Errorf("Calls[0].MaxGas = %v, want nil for an unbudgeted call", *cfg.Calls[0].MaxGas)
	}
	if got, want := cfg.Calls[1].Setup, []string{"List"}; len(got) != 1 || got[0] != want[0] {
		t.Errorf("Calls[1].Setup = %#v, want %#v", got, want)
	}
}

func TestDecodeInvalid(t *testing.T) {
	cases := []invalidCase{
		{
			name:      "missing realm path",
			old:       `path = "gno.land/r/realmbudget/sample"`,
			new:       ``,
			wantField: "realm.path",
			wantKind:  "validation",
		},
		{
			name:      "realm path without the required prefix",
			old:       `path = "gno.land/r/realmbudget/sample"`,
			new:       `path = "sample"`,
			wantField: "realm.path",
			wantKind:  "validation",
		},
		{
			name:      "realm path with a separator",
			old:       `path = "gno.land/r/realmbudget/sample"`,
			new:       `path = "gno.land/r/realmbudget/sample|other"`,
			wantField: "realm.path",
			wantKind:  "validation",
		},
		{
			name:      "missing realm dir",
			old:       `dir = "./realm"`,
			new:       ``,
			wantField: "realm.dir",
			wantKind:  "validation",
		},
		{
			name:      "missing node source",
			old:       `source = "gnodev"`,
			new:       ``,
			wantField: "node.source",
			wantKind:  "validation",
		},
		{
			name:      "unknown node source",
			old:       `source = "gnodev"`,
			new:       `source = "devnet"`,
			wantField: "node.source",
			wantKind:  "validation",
		},
		{
			name:      "missing remote",
			old:       `remote = "127.0.0.1:26657"`,
			new:       ``,
			wantField: "node.remote",
			wantKind:  "validation",
		},
		{
			name:      "missing chain id",
			old:       `chain_id = "dev"`,
			new:       ``,
			wantField: "node.chain_id",
			wantKind:  "validation",
		},
		{
			name:      "missing key name",
			old:       `key = "mykey"`,
			new:       ``,
			wantField: "node.key",
			wantKind:  "validation",
		},
		{
			name:      "no calls",
			old:       "[[call]]\nname = \"Increment\"\nfunc = \"Increment\"\nargs = []\nmax_gas = 150000\n\n",
			new:       "",
			wantField: "call",
			wantKind:  "validation",
		},
		{
			name:      "duplicate scenario name",
			old:       "[[call]]\nname = \"Increment\"\nfunc = \"Increment\"\nargs = []\nmax_gas = 150000\n",
			new:       "[[call]]\nname = \"Increment\"\nfunc = \"Increment\"\nargs = []\nmax_gas = 150000\n\n[[call]]\nname = \"Increment\"\nfunc = \"Reset\"\nmax_gas = 1\n",
			wantField: "call[1].name",
			wantKind:  "validation",
		},
		{
			name:      "missing call func",
			old:       `func = "Increment"`,
			new:       ``,
			wantField: "call[0].func",
			wantKind:  "validation",
		},
		{
			name:      "call func with a dash",
			old:       `func = "Increment"`,
			new:       `func = "Increment-Now"`,
			wantField: "call[0].func",
			wantKind:  "validation",
		},
		{
			name:      "call max_gas is zero",
			old:       `max_gas = 150000`,
			new:       `max_gas = 0`,
			wantField: "call[0].max_gas",
			wantKind:  "validation",
		},
		{
			name:      "call max_gas is negative",
			old:       `max_gas = 150000`,
			new:       `max_gas = -1`,
			wantField: "call[0].max_gas",
			wantKind:  "validation",
		},
		{
			name:      "call setup names an unknown call",
			old:       `max_gas = 150000`,
			new:       `max_gas = 150000` + "\nsetup = [\"Reset\"]",
			wantField: "call[0].setup[0]",
			wantKind:  "validation",
		},
		{
			name:      "call setup names a later call",
			old:       `max_gas = 150000`,
			new:       `max_gas = 150000` + "\nsetup = [\"Later\"]",
			wantField: "call[0].setup[0]",
			wantKind:  "validation",
		},
		{
			name:      "lint fail_on is invalid",
			old:       `fail_on = "error"`,
			new:       `fail_on = "sometimes"`,
			wantField: "lint.fail_on",
			wantKind:  "validation",
		},
		{
			name:      "unknown top level field",
			old:       "[realm]",
			new:       "bogus = 1\n\n[realm]",
			wantField: "bogus",
			wantKind:  "validation",
		},
		{
			name:      "unknown field in a table",
			old:       `dir = "./realm"`,
			new:       "dir = \"./realm\"\nbogus = 1",
			wantField: "realm.bogus",
			wantKind:  "validation",
		},
		{
			name:      "malformed toml",
			old:       "[node]",
			new:       "[node\n",
			wantField: "",
			wantKind:  "syntax",
		},
		{
			name:      "invalid max_gas value",
			old:       `max_gas = 150000`,
			new:       `max_gas = "lots"`,
			wantField: "",
			wantKind:  "syntax",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			file := strings.Replace(base, tc.old, tc.new, 1)
			if file == base {
				t.Fatalf("case does not change the base file: old %q not found", tc.old)
			}
			_, err := Decode([]byte(file))
			if err == nil {
				t.Fatalf("Decode returned no error")
			}

			switch tc.wantKind {
			case "validation":
				var verr *ValidationError
				if !errors.As(err, &verr) {
					t.Fatalf("error = %T %v, want *ValidationError", err, err)
				}
				if verr.Field != tc.wantField {
					t.Errorf("Field = %q, want %q", verr.Field, tc.wantField)
				}
				if verr.Reason == "" {
					t.Errorf("Reason is empty")
				}
			case "syntax":
				var serr *SyntaxError
				if !errors.As(err, &serr) {
					t.Fatalf("error = %T %v, want *SyntaxError", err, err)
				}
				if serr.Reason == "" {
					t.Errorf("Reason is empty")
				}
			default:
				t.Fatalf("case has wantKind %q", tc.wantKind)
			}
		})
	}
}

func TestDecodeTooManyCalls(t *testing.T) {
	var file strings.Builder
	file.WriteString("[realm]\npath = \"gno.land/r/realmbudget/sample\"\ndir = \"./realm\"\n\n")
	file.WriteString("[node]\nsource = \"gnodev\"\nremote = \"127.0.0.1:26657\"\nchain_id = \"dev\"\nkey = \"mykey\"\n")
	for i := 0; i < maxFunctions+1; i++ {
		file.WriteString("\n[[call]]\nname = \"Call")
		file.WriteString(strings.Repeat("x", i%5+1))
		file.WriteString("\"\nfunc = \"F\"\nmax_gas = 1\n")
	}
	_, err := Decode([]byte(file.String()))
	var verr *ValidationError
	if !errors.As(err, &verr) {
		t.Fatalf("error = %T %v, want *ValidationError", err, err)
	}
	if verr.Field != "call" {
		t.Errorf("Field = %q, want %q", verr.Field, "call")
	}
}

func TestSyntaxErrorHasPosition(t *testing.T) {
	file := strings.Replace(base, "[node]", "[node\n", 1)
	_, err := Decode([]byte(file))
	var serr *SyntaxError
	if !errors.As(err, &serr) {
		t.Fatalf("error = %T %v, want *SyntaxError", err, err)
	}
	if serr.Line == 0 || serr.Column == 0 {
		t.Errorf("line and column = %d, %d, want both non-zero", serr.Line, serr.Column)
	}
}

func TestLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "realmbudget.toml")
	if err := os.WriteFile(path, []byte(base), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err != nil {
		t.Fatalf("Load: %v", err)
	}
}

func TestLoadMissingFile(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "absent.toml")); err == nil {
		t.Fatal("Load returned no error for a missing file")
	}
}

// TestLoadMainnetSource proves gnoland-1 can be labelled mainnet. Before
// 2026-12-12 the loader accepted only gnodev and testnet, so a mainnet publish
// would have reached the board with the wrong source label.
func TestLoadMainnetSource(t *testing.T) {
	path := filepath.Join(t.TempDir(), "realmbudget.toml")
	const file = `[realm]
path = "gno.land/r/realmbudget/sample"
dir = "./realm"

[node]
source = "mainnet"
remote = "https://rpc.gno.land:443"
chain_id = "gnoland-1"
key = "mykey"

[[call]]
name = "List"
func = "List"
`
	if err := os.WriteFile(path, []byte(file), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got, want := cfg.Node.Source, "mainnet"; got != want {
		t.Errorf("Node.Source = %q, want %q", got, want)
	}
	if got, want := cfg.Node.ChainID, "gnoland-1"; got != want {
		t.Errorf("Node.ChainID = %q, want %q", got, want)
	}
}

// TestThirdPartyConfigsLoad keeps the three example configs valid, so a copy and
// paste on deploy day cannot fail on a typo in the file.
func TestMainnetShowcaseConfigsLoad(t *testing.T) {
	paths := []string{"../../mainnet.toml"}
	more, err := filepath.Glob("../../examples/mainnet/*.toml")
	if err != nil {
		t.Fatalf("glob: %v", err)
	}
	if len(more) != 5 {
		t.Fatalf("found %d mainnet example configs, want 5", len(more))
	}
	paths = append(paths, more...)
	for _, path := range paths {
		if _, err := Load(path); err != nil {
			t.Errorf("%s: %v", path, err)
		}
	}
}

func TestThirdPartyConfigsLoad(t *testing.T) {
	paths, err := filepath.Glob("../../examples/third-party/*.toml")
	if err != nil {
		t.Fatalf("glob: %v", err)
	}
	if len(paths) != 3 {
		t.Fatalf("found %d third-party configs, want 3", len(paths))
	}
	for _, path := range paths {
		if _, err := Load(path); err != nil {
			t.Errorf("%s: %v", path, err)
		}
	}
}
