// Package check compares measured results with the budgets in a config and
// assigns each configured call one of the report statuses.
package check

import (
	"fmt"

	"github.com/Tollcraft/RealmBudget/internal/config"
	"github.com/Tollcraft/RealmBudget/internal/measure"
	"github.com/Tollcraft/RealmBudget/internal/report"
)

// Compare builds one report call per configured call. A configured call with no
// result, a result that is not configured, or a duplicate result is an error: a
// missing measurement is never treated as a pass.
//
// The status follows ARCHITECTURE section 4.2: a failed measurement is
// "failed", a call without max_gas is "unbudgeted", a call over its budget is
// "over", and everything else is "pass".
func Compare(cfg *config.Config, results []measure.Result) ([]report.Call, error) {
	byName := make(map[string]measure.Result, len(results))
	for _, result := range results {
		if _, ok := byName[result.Name]; ok {
			return nil, fmt.Errorf("check: duplicate result %q", result.Name)
		}
		byName[result.Name] = result
	}

	calls := make([]report.Call, 0, len(cfg.Calls))
	for _, configured := range cfg.Calls {
		result, ok := byName[configured.Name]
		if !ok {
			return nil, fmt.Errorf("check: no result for call %q", configured.Name)
		}
		delete(byName, configured.Name)

		call := report.Call{
			Name:   configured.Name,
			Func:   configured.Func,
			Gas:    result.Gas,
			Status: report.StatusPass,
		}
		if configured.MaxGas != nil {
			call.MaxGas = *configured.MaxGas
		}
		switch {
		case result.Status == measure.StatusFailed:
			call.Status = report.StatusFailed
			call.Error = result.Error
		case configured.MaxGas == nil:
			call.Status = report.StatusUnbudgeted
		case result.Gas > *configured.MaxGas:
			call.Status = report.StatusOver
		}
		calls = append(calls, call)
	}

	for name := range byName {
		return nil, fmt.Errorf("check: result %q is not in the config", name)
	}
	return calls, nil
}

// Failed reports whether any call is over its budget, failed to run, or has
// no budget. A missing budget is not a pass: it must be reported and fixed,
// so it fails the check too.
func Failed(calls []report.Call) bool {
	for _, call := range calls {
		if call.Status == report.StatusOver ||
			call.Status == report.StatusUnbudgeted ||
			call.Status == report.StatusFailed {
			return true
		}
	}
	return false
}
