// Command realmbudget measures gas per call for Gno realms, enforces budgets,
// lints .gno source, and publishes a summary to the budgetboard realm.
//
// This package is wiring only. All behaviour lives in internal/.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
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
  realmbudget <command> [flags] [args]

Commands:
  init      Write a starter realmbudget.toml
  lint      Lint .gno source for cost problems (defaults to the configured dir)
  measure   Run the configured calls and write a report
  check     Measure, compare against budgets and lint
  publish   Publish a report summary to the budgetboard realm
  version   Print the version and the detected toolchain versions

Global flags:
  --config   path to the budget file (default "realmbudget.toml")
  --format   output format: text, json or markdown (default "text")
  --timeout  timeout for each external command (default 60s)
  --verbose  print progress to stderr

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

	command, rest := splitCommand(args)

	fs := flag.NewFlagSet("realmbudget", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	configPath := fs.String("config", "realmbudget.toml", "path to the budget file")
	format := fs.String("format", "text", "output format: text, json or markdown")
	timeout := fs.Duration("timeout", 60*time.Second, "timeout for each external command")
	verbose := fs.Bool("verbose", false, "print progress to stderr")
	if err := fs.Parse(rest); err != nil {
		return exitConfig
	}
	if *verbose {
		fmt.Fprintf(os.Stderr, "config=%s format=%s timeout=%s\n", *configPath, *format, *timeout)
	}

	switch command {
	case "version":
		// TODO(ROADMAP 3.9): stamp the version and print toolchain versions.
		fmt.Fprintln(os.Stdout, "realmbudget devel")
		return exitPass
	case "init", "lint", "measure", "check", "publish":
		// TODO(ROADMAP 1.1): dispatch to internal packages once they exist.
		fmt.Fprintf(os.Stderr, "realmbudget: %s is not implemented yet (see ROADMAP.md)\n", command)
		return exitConfig
	case "":
		fmt.Fprint(os.Stderr, usage)
		return exitConfig
	default:
		fmt.Fprintf(os.Stderr, "realmbudget: unknown command %q\n\n%s", command, usage)
		return exitConfig
	}
}

// splitCommand returns the first argument that is not a flag as the command,
// leaving the rest for the flag set. This allows global flags on either side of
// the command name, as long as flag values are written as --flag=value.
func splitCommand(args []string) (string, []string) {
	command := ""
	rest := make([]string, 0, len(args))
	for _, arg := range args {
		if command == "" && !strings.HasPrefix(arg, "-") {
			command = arg
			continue
		}
		rest = append(rest, arg)
	}
	return command, rest
}
