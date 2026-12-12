// Package config loads and validates realmbudget.toml.
//
// The file shape is ARCHITECTURE section 4.1. Validation returns typed errors
// that name the field. There are no defaults that hide mistakes: a call without
// max_gas is unbudgeted, it is never treated as passing (section 3.1).
package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// Limits from ARCHITECTURE section 6 that the config can check locally.
const (
	maxRealmPath   = 200
	maxFunctions   = 64
	maxFunctionLen = 64
	defaultFailOn  = "error"
)

var funcName = regexp.MustCompile(`^[A-Za-z0-9_]{1,64}$`)

// Starter is the file `realmbudget init` writes. It is a real budget file, not
// a skeleton with empty values: Decode accepts it unchanged, so the first
// `check` fails on the realm's numbers rather than on the config. The
// placeholders are commented as such so a reader replaces them before use.
const Starter = `# realmbudget.toml: the realm under test, its calls and a gas budget per call.
# The check command measures every call and exits 1 when one is over budget.
# Replace the placeholder values below with your realm's.

[realm]
path = "gno.land/r/yourname/yourrealm"   # realm path, as deployed
dir = "."                                # .gno source directory for lint

[node]
source = "gnodev"                        # "gnodev", "testnet" or "mainnet"
remote = "http://127.0.0.1:26657"
chain_id = "dev"
key = "mykey"                            # a gnokey key name, never a secret

[[call]]
name = "Render"                          # scenario name, unique in this file
func = "Render"                          # realm function to call
args = ["home"]
max_gas = 2000000                        # omit for unbudgeted

[lint]
fail_on = "error"                        # "error", "warn" or "never"

# Required for the publish command:
# [board]
# path = "gno.land/r/yourname/budgetboard"
`

// Config mirrors one realmbudget.toml file.
type Config struct {
	Realm Realm  `toml:"realm"`
	Node  Node   `toml:"node"`
	Board Board  `toml:"board"`
	Calls []Call `toml:"call"`
	Lint  Lint   `toml:"lint"`
}

// Board names the budgetboard realm that publish sends to. It is optional
// for check and lint, and required for publish.
type Board struct {
	Path string `toml:"path"`
}

// Realm names the realm under test and the source directory for lint.
type Realm struct {
	Path string `toml:"path"`
	Dir  string `toml:"dir"`
}

// Node describes the chain the measurements run against. Key is a gnokey key
// name, never a secret.
type Node struct {
	Source  string `toml:"source"`
	Remote  string `toml:"remote"`
	ChainID string `toml:"chain_id"`
	Key     string `toml:"key"`
}

// Call is one named scenario. A nil MaxGas means the call is unbudgeted.
// Setup lists the names of earlier calls that must run first.
type Call struct {
	Name   string   `toml:"name"`
	Func   string   `toml:"func"`
	Args   []string `toml:"args"`
	Send   string   `toml:"send"`
	MaxGas *int64   `toml:"max_gas"`
	Setup  []string `toml:"setup"`
}

// Lint holds the lint policy. FailOn is "error", "warn" or "never".
type Lint struct {
	FailOn string `toml:"fail_on"`
}

// ValidationError names the field that failed and why.
type ValidationError struct {
	Field  string
	Reason string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("config: %s: %s", e.Field, e.Reason)
}

// SyntaxError reports a TOML parse error with its location. Validation errors
// name the field; this one carries the line and column because only the parser
// knows them.
type SyntaxError struct {
	Line   int
	Column int
	Reason string
}

func (e *SyntaxError) Error() string {
	return fmt.Sprintf("config: line %d, column %d: %s", e.Line, e.Column, e.Reason)
}

// Load reads and validates a budget file.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("config: read %s: %w", path, err)
	}
	cfg, err := Decode(data)
	if err != nil {
		return nil, fmt.Errorf("config: %s: %w", path, err)
	}
	return cfg, nil
}

// Decode parses and validates the bytes of a budget file. Non-zero returns for
// unknown keys, so a typo is an error rather than a silently ignored line.
func Decode(data []byte) (*Config, error) {
	var cfg Config
	decoder := toml.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&cfg); err != nil {
		var strict *toml.StrictMissingError
		if errors.As(err, &strict) && len(strict.Errors) > 0 {
			return nil, &ValidationError{
				Field:  strings.Join(strict.Errors[0].Key(), "."),
				Reason: "unknown field",
			}
		}
		var decodeErr *toml.DecodeError
		if errors.As(err, &decodeErr) {
			line, column := decodeErr.Position()
			return nil, &SyntaxError{
				Line:   line,
				Column: column,
				Reason: fmt.Sprintf("%s: %s", decodeErr.Key(), decodeErr.Error()),
			}
		}
		return nil, &SyntaxError{Reason: err.Error()}
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// Validate checks required fields and the limits the realm enforces. It returns
// the first problem as a typed error.
func (c *Config) Validate() error {
	if err := c.validateRealm(); err != nil {
		return err
	}
	if err := c.validateNode(); err != nil {
		return err
	}
	if err := c.validateBoard(); err != nil {
		return err
	}
	if err := c.validateCalls(); err != nil {
		return err
	}
	return c.validateLint()
}

func (c *Config) validateRealm() error {
	if c.Realm.Path == "" {
		return &ValidationError{Field: "realm.path", Reason: "required"}
	}
	if !strings.HasPrefix(c.Realm.Path, "gno.land/r/") {
		return &ValidationError{Field: "realm.path", Reason: `must start with "gno.land/r/"`}
	}
	if len(c.Realm.Path) > maxRealmPath {
		return &ValidationError{
			Field:  "realm.path",
			Reason: fmt.Sprintf("must be at most %d bytes", maxRealmPath),
		}
	}
	if strings.Contains(c.Realm.Path, "|") {
		return &ValidationError{Field: "realm.path", Reason: `must not contain "|"`}
	}
	if c.Realm.Dir == "" {
		return &ValidationError{Field: "realm.dir", Reason: "required"}
	}
	return nil
}

func (c *Config) validateBoard() error {
	if c.Board.Path == "" {
		return nil
	}
	if !strings.HasPrefix(c.Board.Path, "gno.land/r/") {
		return &ValidationError{Field: "board.path", Reason: `must start with "gno.land/r/"`}
	}
	if len(c.Board.Path) > maxRealmPath {
		return &ValidationError{
			Field:  "board.path",
			Reason: fmt.Sprintf("must be at most %d bytes", maxRealmPath),
		}
	}
	if strings.Contains(c.Board.Path, "|") {
		return &ValidationError{Field: "board.path", Reason: `must not contain "|"`}
	}
	return nil
}

func (c *Config) validateNode() error {
	switch c.Node.Source {
	case "":
		return &ValidationError{Field: "node.source", Reason: "required"}
	case "gnodev", "testnet", "mainnet":
	default:
		return &ValidationError{Field: "node.source", Reason: `must be "gnodev", "testnet" or "mainnet"`}
	}
	if c.Node.Remote == "" {
		return &ValidationError{Field: "node.remote", Reason: "required"}
	}
	if c.Node.ChainID == "" {
		return &ValidationError{Field: "node.chain_id", Reason: "required"}
	}
	if c.Node.Key == "" {
		return &ValidationError{Field: "node.key", Reason: "required"}
	}
	return nil
}

func (c *Config) validateCalls() error {
	if len(c.Calls) == 0 {
		return &ValidationError{Field: "call", Reason: "at least one call is required"}
	}
	if len(c.Calls) > maxFunctions {
		return &ValidationError{
			Field:  "call",
			Reason: fmt.Sprintf("at most %d calls, the realm stores %d functions", maxFunctions, maxFunctions),
		}
	}

	seen := make(map[string]int, len(c.Calls))
	for i, call := range c.Calls {
		if call.Name == "" {
			return fieldError(i, "name", "required")
		}
		if previous, ok := seen[call.Name]; ok {
			return &ValidationError{
				Field:  fmt.Sprintf("call[%d].name", i),
				Reason: fmt.Sprintf("duplicate of call[%d].name", previous),
			}
		}
		seen[call.Name] = i

		if call.Func == "" {
			return fieldError(i, "func", "required")
		}
		if !funcName.MatchString(call.Func) {
			return fieldError(i, "func",
				fmt.Sprintf("must use [A-Za-z0-9_], at most %d bytes", maxFunctionLen))
		}
		if call.MaxGas != nil && *call.MaxGas <= 0 {
			return fieldError(i, "max_gas", "must be positive when set, omit it for unbudgeted")
		}
		for j, name := range call.Setup {
			if _, ok := seen[name]; !ok || seen[name] >= i {
				return &ValidationError{
					Field:  fmt.Sprintf("call[%d].setup[%d]", i, j),
					Reason: fmt.Sprintf("%q must name an earlier call", name),
				}
			}
		}
	}
	return nil
}

func (c *Config) validateLint() error {
	switch c.Lint.FailOn {
	case "":
		// An empty policy means the default, which is the strict one.
		c.Lint.FailOn = defaultFailOn
		return nil
	case "error", "warn", "never":
		return nil
	default:
		return &ValidationError{Field: "lint.fail_on", Reason: `must be "error", "warn" or "never"`}
	}
}

func fieldError(index int, field string, reason string) error {
	return &ValidationError{Field: fmt.Sprintf("call[%d].%s", index, field), Reason: reason}
}
