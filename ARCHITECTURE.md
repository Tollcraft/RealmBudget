# ARCHITECTURE: RealmBudget

Version 0.1 | 2026-12-03 | Companion docs: `PRD.md`, `ARCHITECTURE_ESSENTIALS.md` (short form for agents), `project_structure.md`, `ROADMAP.md`

> **ROADMAP RULE (mandatory for everyone, human or agent):** every contribution must update `ROADMAP.md` in the same commit or pull request. Tick finished tasks, add any new work you discovered, adjust the progress numbers, and add a line to the progress log. A change without a matching roadmap update is not finished.

Convention: anything about the Gno toolchain or APIs that has not been run and confirmed is marked **[Unverified]** and listed in section 11. Do not build on an unverified item without first checking it.

---

## 1. System overview

```
 realm author's repo                          Gno.land testnet (onyx-1)
 +--------------------+                      +---------------------------+
 | realm/*.gno        |                      | r/<addr>/budgetboard      |
 | realmbudget.toml   |                      |   Publish / Render        |
 +---------+----------+                      |   imports p/.../costreport|
           |                                 +-------------^-------------+
           v                                               |
 +---------------------------------------------+           | gnokey maketx call
 |  realmbudget CLI (Go)                       |           |
 |  config -> measure -> check -> report ------+-----------+
 |         \-> lint -----------/               |
 +--------------+------------------------------+
                | os/exec (gnokey, gnodev)
                v
        local node (gnodev) or testnet RPC
```

Three deployable parts:
- **CLI** (Go, runs on the author's machine or in CI).
- **Package** `p/<addr>/costreport` (Gno): report types, parsing, validation.
- **Realm** `r/<addr>/budgetboard` (Gno): stores published summaries and renders them.

The CLI never holds private keys. It shells out to `gnokey`, which owns key storage.

## 2. Tech stack

| Layer | Choice | Reason |
|-------|--------|--------|
| CLI language | Go 1.24+ [Unverified minimum; one participant repo states it] | Gno is Go-like; same toolchain; single static binary. |
| Source parsing | Go standard library `go/parser`, `go/ast` | No heavy dependency. Fallback: gnovm's own parser. |
| Config | TOML via `github.com/pelletier/go-toml/v2` | Human-editable, comments allowed. |
| CLI framework | Standard library `flag` with subcommand dispatch | Fewer dependencies; five commands do not need cobra. |
| Gno code | Gno realm and package | Required by the hackathon. |
| Ordered storage in the realm | `avl.Tree` from `gno.land/p/nt/avl/v0` | Avoids unbounded cost on writes. |
| Test (Go) | `go test`, golden files, recorded fixtures | Deterministic, no network. |
| Test (Gno) | `gno test`, `_test.gno` and `_filetest.gno` | Native. |
| CI | GitHub Actions | Lives next to the repo. |
| Deploy | `gnokey maketx addpkg` via `scripts/deploy.sh` | One command from empty chain to working board. |

New dependencies need an entry in the decision log (section 12).

## 3. Component design

### 3.1 `internal/config`
Loads and validates `realmbudget.toml`. Returns typed errors that name the field. No defaults that hide mistakes: if `max_gas` is missing, the call has no budget, is reported as "unbudgeted", and fails the check, never passing.

### 3.2 `internal/exec`
Thin wrapper around `os/exec` behind an interface so tests inject recorded output. Every external command has a timeout and returns stdout, stderr, and exit code separately.

### 3.3 `internal/measure`
```go
type Source interface {
    Name() string                                   // "gnodev", "onyx-1"
    Measure(ctx context.Context, c Call) (Result, error)
}
```
One implementation ships (see decision D1). The interface exists so tests can fake it, not so we can build several sources.

### 3.4 `internal/lint`
```go
type Rule interface {
    ID() string
    Run(fset *token.FileSet, f *ast.File) []Finding
}
```
Rules are pure functions of the syntax tree. Findings are sorted by file, line, rule ID so output is deterministic. Test files (`*_test.gno`, `*_filetest.gno`) are skipped.

Initial rules. Each ships only with a fixture pair and a measured gas difference recorded in `docs/lint-rules.md`. A rule without a measurement is deleted, not kept as a guess.

| ID | Pattern | Why it matters (to be confirmed by measurement) |
|----|---------|-------------------------------------------------|
| RB001 | `for range` over a package-level collection with no bound or pagination | Docs say each iterator step over stored data costs gas and advise bounded, paginated loops. [Documented] |
| RB002 | Package-level `map` used as persistent state | Docs advise tree-backed indexes for large or growing data. Map iteration order is insertion order, so this is a cost flag, not a correctness one. Confirm by measurement. |
| RB003 | String concatenation with `+=` inside a loop | Repeated allocation. |
| RB004 | `append` to a package-level slice with no length cap | Unbounded growth. |
| RB005 | `Render` that iterates a whole collection with no paging | Render cost grows until it fails. |
| RB006 | Nested loops that both range over state | Quadratic cost. |

### 3.5 `internal/report`
Builds the report from measurements and findings, marshals canonical JSON (sorted keys, no timestamp inside the hashed section), computes SHA-256, and renders Markdown.

### 3.6 `internal/publish`
Builds the `gnokey maketx call` invocation for `Publish`, runs it through `internal/exec`, and surfaces the transaction result. It validates sizes locally with the same limits the realm enforces.

### 3.7 `p/<addr>/costreport` (Gno)
Pure package, no state. Contains `FuncCost`, `Summary`, `ParseFuncs(string)`, and `Validate(Summary)`. Everything the realm accepts is checked here, so the realm itself stays small and the validation can be reused by other realms.

### 3.8 `r/<addr>/budgetboard` (Gno)
Holds state and authentication. Public functions: `Publish`, `Render`. `Retract` is deliberately not in the first version.

## 4. Data models

### 4.1 Budget file (`realmbudget.toml`)
```toml
[realm]
path = "gno.land/r/<addr>/counter"   # path under test
dir  = "./realm"                      # source directory for lint

[node]
source   = "gnodev"                   # or "testnet" or "mainnet"
remote   = "127.0.0.1:26657"
chain_id = "dev"
key      = "mykey"                    # gnokey key name, never a secret

[board]
path = "gno.land/r/<addr>/budgetboard"  # required for publish

[[call]]
name    = "Increment"                 # scenario name, unique
func    = "Increment"                 # realm function
args    = []
send    = ""                          # coins to attach, optional
max_gas = 150000                      # omit for "unbudgeted"
setup   = []                          # names of earlier calls to run first

[lint]
fail_on = "error"                     # "error" or "warn" or "never"
```

### 4.2 Report (JSON, off-chain)
```json
{
  "schema": 1,
  "tool_version": "0.1.0",
  "source": "gnodev",
  "realm": "gno.land/r/<addr>/counter",
  "calls": [
    {"name": "Increment", "func": "Increment", "gas": 98123,
     "max_gas": 150000, "status": "pass"}
  ],
  "lint": {"errors": 0, "warnings": 2, "findings": []},
  "hash": "sha256:<hex of everything above this line, canonical form>"
}
```
`status` is one of `pass`, `over`, `unbudgeted`, `failed` (the call itself panicked). An `unbudgeted` call fails the check: a missing budget is not a pass.

### 4.3 On-chain entry (Gno)
```go
type FuncCost struct {
    Name   string
    Gas    int64
    Max    int64  // 0 means unbudgeted
    Status string // "pass" | "over" | "unbudgeted" | "failed"
}

type Entry struct {
    Realm       string
    Publisher   address
    ToolVersion string
    Source      string
    Funcs       []FuncCost // capped at 64
    LintErrors  int
    LintWarns   int
    ReportHash  string
    Height      int64
}
```
Storage: one `avl.Tree` keyed by `realmPath + "|" + publisherAddress`. Latest entry wins; no history. `realmPath` must not contain `|`.

### 4.4 Wire format for `Publish`
Arguments are plain strings, not JSON, so the realm needs no JSON dependency:

```
Publish(cur realm, realmPath, toolVersion, source, funcs string,
        lintErrors, lintWarns int, reportHash string) string
```
`funcs` is `Name:gas:max:status;Name:gas:max:status`. The parser lives in `costreport` and rejects anything malformed. `Publish` returns `ok` on success; invalid input returns `error: ...` and stores nothing, because a VM panic from a crossing call cannot be recovered in a test. The caller address comes from `chain/runtime/unsafe` (`PreviousRealm().Address()`), which the publish tests exercise with `testing.SetRealm`; the two-key test (ROADMAP 2.8) still needs the live chain.

## 5. Key decisions

**D1. Measurement source.** Run each measured call with `gnokey maketx call ... -simulate only` and parse `GAS USED`, `STORAGE DELTA`, and `STORAGE FEE` from the printed receipt. The docs describe this mode as not executing on chain and not advancing the account sequence, and state that the same transaction on the same state uses the same gas every time. Setup calls that must change state run as real transactions on a local `gnodev` only, never on the testnet. Rejected: parsing `gno test` metrics (not documented), and embedding the Gno VM as a library (heavy dependency, version churn). Still to confirm by running (ROADMAP 0.5): `-simulate only` on `maketx call` (the docs show it for `addpkg`), three identical runs, and the gap between `gnodev` and the testnet. If it fails, see the fallback in section 9.

**D2. Parser.** `go/parser` first. Switch to gnovm's parser only if spike S2 shows real realms fail to parse.

**D3. What goes on chain.** Per-function numbers and a hash, not the full report. Chain storage is paid for and bounded; the full report lives in the author's repo, and the hash lets anyone check it.

**D4. Trust model.** Entries are self-reported and attributed to the publisher address. The board makes no claim of verification. Anyone can re-run the CLI and compare against the stored hash. No admin, no authority.

**D5. Latest only.** No history of reports in the realm. History is the author's git log.

**D6. Wire format.** Delimited strings over JSON, to avoid a JSON dependency on chain.

**D7. Budgets are per scenario.** Cost depends on arguments and state, so the unit is a named call, not a function.

**D8. Lint rules require evidence.** No rule ships without a measured fixture.

**D9. No key handling.** The CLI delegates signing to `gnokey`.

## 6. Realm behaviour and limits

- `Publish` is a crossing function; the caller address becomes `Publisher`.
- Limits enforced in `costreport.Validate`: realm path must start with `gno.land/r/` and be at most 200 bytes; at most 64 functions (a full entry is 1.8% of a block, see D18); function names at most 64 bytes using `[A-Za-z0-9_]`; `Source` and `ToolVersion` 1 to 32 bytes of `[A-Za-z0-9._-]`; gas values non-negative; status from the fixed set; hash must be `sha256:` plus 64 hex characters.
- All loops in the realm are bounded by these limits.
- `Render` paths: `""` (board: realms, latest status, publisher), `realm/<path>` (detail), `about`. Every user-supplied string is escaped before output. Use the community sanitizer package if one exists at a stable path [Unverified; one entry's README references `gno.land/p/nt/markdown/sanitize/v0`], otherwise write a small escaper in `costreport` and test it.
- The board pages are paginated at 20 entries.

## 7. CLI contract

| Command | Purpose | Exit codes |
|---------|---------|-----------|
| `realmbudget init` | Write a starter `realmbudget.toml`. | 0 or 2 |
| `realmbudget lint [dir]` | Run lint rules. | 0, 1 findings at or above `fail_on`, 2 config |
| `realmbudget measure` | Run scenarios, write report. | 0, 3 environment failure |
| `realmbudget check` | measure plus compare plus lint. | 0 all pass, 1 over, unbudgeted or failed, 2 config, 3 environment or result mismatch |
| `realmbudget publish` | Send summary to the board. | 0, 2, 3 |
| `realmbudget version` | Print version and detected toolchain versions. | 0 |

Global flags: `--config`, `--format text|json|markdown`, `--timeout`, `--verbose`. Human messages go to stderr; only the requested format goes to stdout.

## 8. Error handling and determinism

- Errors wrap with context (`fmt.Errorf("measure %q: %w", name, err)`); no panics outside `main`.
- No global mutable state; clock and exec are injected.
- Report JSON is canonical: sorted keys, fixed number formatting, UTF-8, trailing newline.
- A result mismatch (missing, extra or duplicate result for a configured call) exits 3: the node and the config disagree, which is an environment failure, not a config error.
- A call that panics on chain is recorded as `failed` with the gas it consumed if available, never silently dropped.

## 9. Fallback if D1 fails

If gas cannot be read per call by any available method by 2026-12-05 EOD:
1. Keep the lint engine and registry.
2. Replace "measure" with "declare": the author supplies observed gas numbers manually or from a transaction receipt, and `check` compares those. This is weaker and must be described honestly in the README.
3. Reconsider the project: a linter plus registry is a thin entry. Write down in `ROADMAP.md` whether to continue or switch idea.

## 10. Testing strategy

- **Go unit tests:** config validation, report canonicalisation, lint rules (golden files), exit codes.
- **Fixtures:** recorded `gnokey` and `gnodev` output in `testdata/`; the measurement parser is tested against them, so drift is visible as a failing test after a re-record.
- **Gno tests:** `costreport` parsing and validation including malformed and hostile input; `budgetboard` publish, overwrite, size limits, render escaping.
- **End to end:** `scripts/demo.sh` runs init, measure, check, publish against local `gnodev`; a manual run against the testnet before submission.
- A deliberate "bad" sample realm and a "good" version prove the tool catches regressions.

## 11. Assumptions register

Status key: **Documented** means confirmed in the official docs on 2026-12-03 but not yet run on our machine. **Run** means we executed it and recorded the output in `docs/assumptions.md`. A1, A2, A9 and A11 are marked Run.

| ID | Assumption | Status |
|----|-----------|--------|
| A1 | Gas used per call is readable from outside the node. | Run on `gnodev`: GAS USED 1678077, STORAGE DELTA 10 bytes, STORAGE FEE 1000ugnot |
| A2 | `-simulate only` reports gas without executing on chain or advancing the account sequence. | Run: `maketx call -simulate only` printed HEIGHT 0 and an empty TX HASH, with the sequence unchanged |
| A3 | `gnodev` gas matches the testnet closely enough for regression use. | Unverified. Docs say the same transaction on the same state uses the same gas, which says nothing about parity across chains. |
| A4 | Real `.gno` files parse with `go/parser`. | Run 2026-12-04: 17 files, 0 failures |
| A5 | Crossing functions are `func F(cur realm, ...)` or `func F(_ realm, ...)`; tests call `F(cross(cur), ...)`. | Documented |
| A6 | `avl` is `gno.land/p/nt/avl/v0`; sequential IDs via `gno.land/p/nt/seqid/v0`. | Documented |
| A7 | `gno test` prints gas metrics. | Unverified; no longer needed |
| A8 | `Render(path string) string` returns Markdown; `gnokey query vm/qrender` reads it with no gas. | Documented |
| A9 | Top-level realm variables persist; storage is billed as a deposit of 100ugnot per byte, reported as `STORAGE DELTA` and `STORAGE FEE`. | Run for the fee: 1000ugnot for 10 bytes. Persistence not re-checked |
| A10 | Caller and chain info: `chain/runtime/unsafe` has `OriginCaller()` and `PreviousRealm()`; `chain/runtime` has `ChainID()` and `ChainHeight()`; tests use `testing.SetOriginCaller`, `testing.NewUserRealm`, `testing.SetRealm`. | Documented |
| A11 | Networks: local `dev`, testnet `onyx-1` at `https://rpc.onyx.testnets.gno.land:443`, mainnet `gnoland-1` at `rpc.gno.land`, staging `staging` (`pearl-1` retired). The chain ID changes with each testnet. | Run 2026-12-04: the Onyx endpoint answered `/status` with `onyx-1`, and a balance query returned 300,000,000ugnot for the funded key |
| A12 | No equivalent cost-regression tool exists. | Unverified. `gno lint` exists but checks common mistakes, not cost. |
| A13 | Module file is `gnomod.toml` with `module = "<path>"` and `gno = "0.9"`; created by `gno mod init <path>`. | Documented |
| A14 | Install: one-line installer, binaries in `$HOME/.gno/bin`; Linux and macOS only, WSL on Windows. | Documented |
| A15 | Deploy with `gnokey maketx addpkg -pkgpath -pkgdir -gas-fee -gas-wanted -chainid -remote <key>`; faucet at `faucet.gno.land`; own namespace is `gno.land/r/<g1-address>/...`; optional `-max-deposit`. | Documented |
| A16 | `gno fmt`, `gno lint`, `gno test ./...` and `gnodev .` (local chain, gnoweb on port 8888) exist. | Documented |
| A18 | A root `gnowork.toml` resolves a realm import of `gno.land/p/realmbudget/costreport` in `gno test`; deployment rewrites both module paths. | Run 2026-12-04 |
| A19 | `fmt` is not a Gno stdlib package; `gno test` resolves Go's native `fmt`, but `addpkg` fails on it. `errors` is a chain stdlib at import path `errors`. | Run 2026-12-04 |
| A20 | `addpkg` stores at 100ugnot per byte, deploys a `p/` package under the address namespace, and a second `addpkg` of the same path fails with `package already exists` (public packages are immutable). | Run 2026-12-04 on a local `gnodev` |

Evidence and sources: `docs/assumptions.md`. Resolve the remaining rows there with the command you ran and its output.

## 12. Decision log

| Date | Decision | By |
|------|----------|----|
| 2026-12-17 | D20: pre-launch review fixes. `costreport.Validate` caps `Source` and `ToolVersion` at 32 bytes of `[A-Za-z0-9._-]`, so one publish cannot inject `|` or newlines into the markdown table in `Render`; existing `gnodev`, `testnet`, `mainnet` and `0.1.0` labels still pass. `internal/publish` defaults to 100,000ugnot, 25% above the 80,000ugnot mainnet floor for its 80,000,000 gas limit, instead of 1,000,000ugnot. `measure` refuses configs with `send` or `setup`, so the recording command never broadcasts or moves coins; `check` keeps the setup path. Both scripts tell a parked realm from a broken one through `vm/qpkgmeta_json`. The mainnet and testnet deployments were submitted before this row, so their immutable bytes keep the old label validation; the repo and tests carry the cap for any new deploy. | agent |
| 2026-12-17 | D21: `budgetboard` keeps `byRealm`, an ordered list of entry keys per realm, so `renderDetail` reads one realm's rows instead of scanning the whole board. `Publish` appends a key only when it is new, so an overwrite keeps one detail row. The deployed bytes predate this index as well; the repo and tests carry it. | agent |
| 2026-12-12 | D19: `measure` records, `check` gates. Both build the same report through one `buildReport`, so the numbers cannot drift, and `measure` exits 0 on a call over budget but 1 on a call with no number. The alternative was to delete the command, since `check --format json` already prints the report; it stays because `--output` gives `publish` its input and a recorder is what a CI job wants before it turns the gate on. |
| 2026-12-03 | Initial decisions D1 to D9 proposed. D1 open pending spike. | draft |
| 2026-12-03 | D1 refined: measure with `-simulate only`; state-changing setup only on local `gnodev`. Docs verification recorded in `docs/assumptions.md`. | agent |
| 2026-12-03 | New dependency for roadmap task 1.3: TOML parsing uses `github.com/pelletier/go-toml/v2` v2.4.3, the library section 2 names. A short attempt with BurntSushi/toml was reverted on owner instruction; section 2 is unchanged and carries the version. | agent |
| 2026-12-03 | D11: the program may add gnokey's `-insecure-password-stdin` flag behind an explicit opt-in (`InsecurePasswordStdin`), so test and CI runs can pipe a throwaway development passphrase. D9 still holds: the program never reads, stores, logs or writes a passphrase, and the flag is off by default. | agent |
| 2026-12-04 | D13: the sample realms run through the Gno VM in a Go test (`internal/samplevm`), not through gnodev, because gnodev cannot call a realm under `examples/`; D14 adds `github.com/gnolang/gno` v1.8.1 as a test dependency, which moves Go to 1.25.9. | agent |
| 2026-12-04 | D15: `scripts/deploy.sh` stages copies of both Gno directories, drops test files and rewrites the module paths and imports to the deployer namespace, instead of editing the repository in place. A path that is already live is skipped (`package already exists`), because a public package cannot be updated; a changed package needs a new path. | agent |
| 2026-12-03 | D12: a simulated receipt's gas is not reproducible across signers, and the exact 76 gas line item is not pinned. On one node and state, one key measured 1678077 and two others 1678153; source and calibration rule out the call, the tx-size charge (10 gas per byte) and signature verification (a constant per key type). A real transaction also moved a later measurement to about 1345k, so the realm's cache state matters too. The live test therefore measures twice with the same key and state and requires an exact match, checks the storage delta and fee exactly, and fails above a 1,678,200 gas budget. The budget is the fixture gas plus the observed signer spread (1,678,077 and 1,678,153 on cold keys), so it catches a regression without a committed key. The fixture gas is a recorded reference, not a target, and no percentage tolerance is used. Test keys are generated and never committed (D9). | agent |

| 2026-12-06 | D16: `version` reads the module version from `debug.ReadBuildInfo` and appends `-dev` to `toolVersion` when there is none. A tagged install prints `v0.1.0`; a local build prints `0.1.0-dev`. Reports keep the bare `toolVersion`. | agent |

| 2026-12-06 | D18: the per-entry cap stays at 64 and `publish` sends `-gas-wanted 64000000`. D17's 16 cap was set against the tool's old 5,000,000 gas limit rather than against the chain: `onyx-1` allows 3,000,000,000 gas per block, a measured 64 function entry is 52,696,422 gas (1.8% of a block), and a raw 64 function publish landed on a local `gnodev` at 52,696,232 gas, and the `publish` command published a 64 call report at 58,153,386 gas, height 7, with 64 rows on the board. The 16 cap also made the CLI refuse entries the already-deployed realm accepts, which is worse than paying for the gas, since the fee is fixed at 1,000,000ugnot and 80,000,000 gas at 1ugnot per 1000 is 80,000ugnot. Superseded row, same date. | agent |
| 2026-12-06 | D17: the per-entry function cap is 16, not 64, and `publish` raises its gas limit to 20,000,000. The board's own `Publish` costs about 768,500 gas per function, so 16 functions (15,644,829 measured) fit a 20,000,000 transaction with 22% headroom while 32 (27,994,158) does not. The old 5,000,000 limit would have failed at two functions; it only survived because every published report so far had one call. The live `onyx-1` packages still enforce 64 until they are redeployed, because a public package is immutable (D15), so the CLI is now stricter than the chain. | agent |

Add a row for every new dependency or changed decision, and update `ARCHITECTURE_ESSENTIALS.md` in the same change.

## 13. Hard questions

### What would break?
1. **D1.** Everything measurement-related. Mitigation: spike first, gate G1, section 9 fallback.
2. **Chain-side limits (answered 2026-12-06).** Our `Publish` does cost real gas: measured with RealmBudget on a local `gnodev`, one function costs 4,278,425 gas and 64 cost 52,696,422, about 768,500 per function. It stays inside the limits, so the cap stays at 64: `onyx-1` allows 3,000,000,000 gas per block, a full entry is 1.8% of that, a raw 64 function publish landed on a local `gnodev` at 52,696,232 gas, and the `publish` command published a 64 call report at 58,153,386 gas, height 7, with the board rendering 64 rows. A cap of 16 was tried first and rejected (D18) because it refused entries the deployed realm accepts. The `publish` gas limit is 80,000,000, since the old 5,000,000 would have failed at two functions. Numbers in `docs/assumptions.md` A25 and `scripts/measure-cap.sh`.
3. **Hash mismatch.** If canonicalisation differs between runs or operating systems, the hash is useless. Golden tests on Linux and macOS.
4. **Realm upgrade story.** Gno realms are hard to change once deployed. If the wire format changes after launch, old entries and new clients disagree. Version the wire format in the first argument or accept that a redeploy is the upgrade path.
5. **Resource exhaustion on `Render`.** Paginate and bound everything.
6. **Authentication confusion.** If the caller identity API differs from what we expect, `Publisher` could be wrong or empty. Test with two different keys.

### What edge cases are we missing?
- Calls with attached coins, different callers, or multi-step setup.
- Different gas for the first call (cold) and later calls (warm).
- The same function measured with different arguments.
- Negative or overflow gas values from a malicious publisher.
- Publishing for a realm path that does not exist on chain.
- Unicode, newline, or delimiter characters in names and strings.
- Chain halted or RPC slow: timeouts and retries.
- Clock or block height unavailable.
- Two entries from the same publisher in the same block.
- Lint false positives on bounded loops that look unbounded.

### What is overengineered?
- Section 3.3's interface for one implementation: keep it only because tests need the seam.
- A per-publisher keyspace in the registry; one entry per realm would be simpler, but it removes the ability to compare two people's measurements. Keep unless time is tight.
- Schema versioning and canonical hashing: valuable only if people verify. If nobody does, it is ceremony. Keep the hash; skip everything beyond it.
- Six lint rules: ship five, drop RB006 first.
- CLI `--format markdown` for every command: only `check` and `measure` need it.

### Findings from the 2026-12-06 review

The three answers above were re-checked against a clean clone, a tagged install and CI.

- **The happy path could pass without running the product.** The quickstart built, vetted and tested, and CI was green, but neither ran `check` or `gno test`. Fixed: `scripts/local-check.sh` starts a throwaway `gnodev`, deploys, and runs `check` (4,442,237 gas on a clean clone), and CI installs Gno v1.8.1 and runs `gno test ./...` (step 9 green on `442f1f1`).
- **`version` disagreed with every report.** It printed `devel` while reports said `0.1.0`, so a tagged binary could not identify itself. Fixed: it reads the module version from the build info, so `go install ...@v0.1.0` prints `v0.1.0` and a local build prints `0.1.0-dev`.
- **The requirements were wrong in both directions.** The README asked for Go 1.23.4 while `go.mod` needs 1.25.9, and it presented `GNOROOT` as required when the v1.8.1 binaries passed `gno test` without it. Fixed: the README names 1.25.9 and keeps the checkout as a fallback.

Still open: the scripts are bash-only and were not run on Windows; `local-check.sh` has a fixed default port and refuses a busy one instead of picking another.
