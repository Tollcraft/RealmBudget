# ARCHITECTURE: RealmBudget

Status: stub. `ARCHITECTURE_ESSENTIALS.md` holds the decisions that must not be
broken. This file grows into the full design as sections are needed.

> **ROADMAP RULE (mandatory):** every contribution updates `ROADMAP.md` in the
> same commit or PR. Changing a decision also updates
> `ARCHITECTURE_ESSENTIALS.md` and the decision log below.

## 1. Parts

TODO: wiring, boundaries, and the data flow from config to report to chain.

## 2. Data models in code

The draft models live next to the code that will use them:

| Model | File |
|-------|------|
| Config, Scenario, Budget | `internal/config/config.go` |
| Command, Output, Runner | `internal/exec/runner.go` |
| Call, Measurement, Source | `internal/measure/measure.go` |
| Report, Function, Status | `internal/report/model.go` |
| Finding, Rule, Engine | `internal/lint/engine.go` |
| Request, Plan | `internal/publish/publish.go` |
| Entry, FuncCost (on chain) | `gno/p/costreport/costreport.gno` |
| Board state and entry | `gno/r/budgetboard/budgetboard.gno` |

## 3. Decision log

| ID | Decision | Status |
|----|----------|--------|
| D1 | Measure with `gnokey maketx call -simulate only` | proposed, not run |
| D2 | Parse with `go/parser` | proposed, not run |
| D3 | On chain: per-function numbers and hash only | accepted |
| D4 | Self-reported, attributed, verifiable, no admin | accepted |
| D5 | Latest entry only, keyed realm path and publisher | accepted |
| D6 | Delimited wire format, not JSON | accepted |
| D7 | Budgets belong to scenarios, not functions | accepted |
| D8 | No lint rule without a measured fixture | accepted |
| D9 | The CLI never touches private keys | accepted |

## 4. Open assumptions

See `docs/assumptions.md`. Nothing has been run on this machine yet.
