// Package config loads and validates realmbudget.toml.
//
// Loading is not implemented yet (ROADMAP 1.3). The types below are the shape
// the rest of the program will compile against.
package config

import (
	"errors"
	"fmt"
	"time"
)

// ErrNotImplemented marks scaffolding that later roadmap tasks replace.
var ErrNotImplemented = errors.New("config: not implemented yet (ROADMAP 1.3)")

// Config mirrors one realmbudget.toml file.
type Config struct {
	Realm     Realm      `toml:"realm"`
	Source    Source     `toml:"source"`
	Defaults  Defaults   `toml:"defaults"`
	Scenarios []Scenario `toml:"scenario"`
}

// Realm names the Gno realm under test and where its source lives.
type Realm struct {
	// Path is the on-chain package path, for example gno.land/r/<addr>/<name>.
	Path string `toml:"path"`
	Name string `toml:"name"`
	// PackageDir is the realm source directory used for linting.
	PackageDir string `toml:"package_dir"`
}

// Source describes where measurements come from. Only "gnokey" is planned (D1).
type Source struct {
	Kind      string        `toml:"kind"`
	ChainID   string        `toml:"chain_id"`
	Remote    string        `toml:"remote"`
	Key       string        `toml:"key"`
	GasWanted int64         `toml:"gas_wanted"`
	GasFee    string        `toml:"gas_fee"`
	Timeout   time.Duration `toml:"timeout"`
}

// Defaults apply to every scenario unless the scenario overrides them.
type Defaults struct {
	MaxFunctions int `toml:"max_functions"`
}

// Scenario is a named call with its own setup and budget. Budgets belong to
// scenarios, not functions (D7).
type Scenario struct {
	Name     string   `toml:"name"`
	Function string   `toml:"function"`
	Args     []string `toml:"args"`
	Setup    []Call   `toml:"setup"`
	Budget   Budget   `toml:"budget"`
}

// Call is one setup call, run on a local chain before measuring.
type Call struct {
	Function string   `toml:"function"`
	Args     []string `toml:"args"`
}

// Budget is the ceiling a scenario must stay under.
type Budget struct {
	MaxGas          int64 `toml:"max_gas"`
	MaxStorageBytes int64 `toml:"max_storage_bytes"`
}

// ValidationError names the field that failed and why. Typed errors let the
// CLI point at the exact TOML key.
type ValidationError struct {
	Field  string
	Reason string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("config: %s: %s", e.Field, e.Reason)
}

// Load reads and validates a TOML file.
func Load(path string) (*Config, error) {
	return nil, fmt.Errorf("%w: %s", ErrNotImplemented, path)
}

// Validate checks required fields and limits. Every scenario must name a
// function and set a non-negative gas budget.
func (c *Config) Validate() error {
	return ErrNotImplemented
}
