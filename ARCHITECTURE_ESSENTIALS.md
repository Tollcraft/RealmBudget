# ARCHITECTURE ESSENTIALS: RealmBudget

Outline of the decisions that must not be broken. Read this first. Open `ARCHITECTURE.md` only for the section you need.

> **ROADMAP RULE (mandatory):** every contribution updates `ROADMAP.md` in the same commit or PR (tick tasks, add discovered work, update progress numbers, add a log line). Changing a decision below also means updating this file and the decision log in `ARCHITECTURE.md`.

## 1. What it is
- Go CLI + Gno package (`costreport`) + Gno realm (`budgetboard`).
- Measures gas per scenario call, enforces budgets, lints `.gno` source, publishes summaries on chain.

## 2. Parts and boundaries
- `cmd/realmbudget`: wiring only, no logic.
- `internal/config`: TOML load and validation.
- `internal/exec`: the only place that runs external commands. Injectable.
- `internal/measure`: one `Source` interface, one implementation.
- `internal/lint`: pure rules over the syntax tree.
- `internal/report`: canonical JSON, hash, Markdown.
- `internal/publish`: builds the `gnokey` call.
- `gno/p/costreport`: stateless types, parsing, validation.
- `gno/r/budgetboard`: state, auth, `Render`.

## 3. Decisions (D1 to D15)
- D1 Measurement: `gnokey maketx call ... -simulate only`, parse `GAS USED`, `STORAGE DELTA`, `STORAGE FEE`. State-changing setup runs only on local `gnodev`. Documented, **not yet run (ROADMAP 0.5)**.
- D2 Parser: `go/parser`; fall back to gnovm parser only if spike S2 fails.
- D3 On chain: per-function numbers plus hash, never the full report.
- D4 Trust: self-reported, attributed to publisher, verifiable by re-running. No admin.
- D5 Latest entry only, keyed `realmPath|publisherAddr`. No history.
- D6 Wire format: delimited strings, not JSON.
- D7 Budgets belong to named scenarios, not functions.
- D8 A lint rule ships only with a measured fixture.
- D9 CLI never touches private keys; `gnokey` signs.
- D10 TOML parsing uses `github.com/pelletier/go-toml/v2` v2.4.3, the library the stack table names.
- D11 gnokey's `-insecure-password-stdin` is an explicit opt-in for tests and CI. The program never reads, stores or logs a passphrase; the flag is off by default.
- D12 simulated gas is not reproducible across signers, and test keys are never committed. The live test compares two runs with the same key exactly, checks the storage delta and fee exactly, and fails above a 1,678,200 gas budget derived from the coldest keys; the fixture gas is a reference.
- D13 the sample realms run through the Gno VM in a Go test, not gnodev; D14 adds `github.com/gnolang/gno` v1.8.1 as a test dependency, which moves Go to 1.25.9.
- D15 deployment stages copies of both Gno directories, drops test files and rewrites the module paths to the deployer namespace. Public packages cannot be updated, so an already-live path is skipped and a changed package needs a new path.

## 4. Invariants
- Same inputs give a byte-identical report.
- Every loop in the realm is bounded by a validated limit.
- All user-supplied text is escaped in `Render`.
- A panicking call is recorded as `failed`, never dropped.
- Exit codes: 0 pass, 1 budget or lint failure, 2 config error, 3 environment failure or a result mismatch. A call with no budget fails the check.
- Reports record where they were measured; never compare across sources.
- Test files are excluded from lint.
- The repository keeps its local module paths; a deploy stages copies and rewrites them.

## 5. Never do
- Name anything with the `Gno` prefix or imply an official link.
- Commit keys, mnemonics, or passphrases.
- Add a dependency without a decision-log row.
- Invent Gno APIs: check docs or run it, then record the result in `docs/assumptions.md`.
- Add a lint rule without a fixture pair and a measurement.
- Add history, ranking, retract, or a frontend before the minimum winning slice is done.

## 6. Limits enforced on chain
- Realm path starts with `gno.land/r/`, at most 200 bytes, no `|`.
- At most 64 functions per entry (a full entry costs 52,696,422 gas, 1.8% of a 3,000,000,000 gas block, and `publish` sends `-gas-wanted 64000000`); names at most 64 bytes, `[A-Za-z0-9_]`.
- Gas values non-negative; status in `pass|over|unbudgeted|failed`.
- Hash is `sha256:` plus 64 hex characters.
- Board paginated at 20.

## 7. Open assumptions that block work
- Still unverified: A3 `gnodev` versus testnet gas parity.
- Documented but not yet run: A5, A6, A10. Run: A1, A2, A4, A9, A11, A16, A17, A18, A19, A20. Full list: `ARCHITECTURE.md` section 11 and `docs/assumptions.md`.

## 8. Hard questions, short form
- **Breaks:** D1 fails; testnet reset; gas differs between local and testnet; toolchain output changes; fake or spam reports; Render injection; the docs and CI passing without running the product (fixed 2026-12-06: `local-check.sh` and `gno test` in CI); a tagged build reporting `devel` (fixed: `version` reads the build info).
- **Missing edge cases:** coins and callers; panicking calls; arguments change cost; cold versus warm calls; hostile numbers on chain; delimiter characters in strings; a busy local port (`local-check.sh` refuses it and takes `REALMBUDGET_PORT`); Windows scripts remain untested.
- **Overengineered:** registry history and ranking, pluggable sources, extra lint rules, formatting options beyond `check` and `measure`. The 2026-12-06 review added no feature: the quickstart script replaced the manual commands.
