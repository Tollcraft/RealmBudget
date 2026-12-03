// Command realmbudget measures gas per call for Gno realms, enforces budgets,
// lints .gno source, and publishes a summary to the budgetboard realm.
//
// This package is wiring only. All behaviour lives in internal/.
package main

import (
	"fmt"
	"os"
)

// Exit codes are fixed by ARCHITECTURE_ESSENTIALS.md section 4.
const (
	exitPass      = 0
	exitViolation = 1
	exitConfig    = 2
	exitEnv       = 3
)

const usage = `realmbudget: cost regression toolkit for Gno realms

Usage:
  realmbudget <command> [flags]

Commands:
  check     Measure scenarios and compare them against budgets
  measure   Measure scenarios and write a report
  lint      Lint .gno source for cost problems
  publish   Publish a report summary to the budgetboard realm
  init      Write a starter realmbudget.toml
  version   Print the version

Exit codes:
  0 pass, 1 budget or lint failure, 2 config error, 3 environment failure
`

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		fmt.Fprint(os.Stderr, usage)
		return exitConfig
	}

	command := args[0]
	switch command {
	case "version":
		// TODO(ROADMAP 3.9): stamp version and commit at build time.
		fmt.Fprintln(os.Stdout, "realmbudget devel")
		return exitPass
	case "check", "measure", "lint", "publish", "init":
		// TODO(ROADMAP 1.1): dispatch to internal packages once they exist.
		fmt.Fprintf(os.Stderr, "realmbudget: %s is not implemented yet (see ROADMAP.md)\n", command)
		return exitConfig
	default:
		fmt.Fprintf(os.Stderr, "realmbudget: unknown command %q\n\n%s", command, usage)
		return exitConfig
	}
}
