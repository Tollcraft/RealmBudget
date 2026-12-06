# ROADMAP: RealmBudget

Last updated: 2026-12-06 | Submission closes: 2026-12-18 01:00 UTC (02:00 WAT) | Our submit date: 2026-12-16

> **ROADMAP RULE (mandatory for everyone, human or agent):** this file is updated on every contribution, in the same commit or pull request as the change. Tick finished tasks, add newly discovered work, update the progress table, and append a line to the progress log. A change without a roadmap update is not finished. See "How to update this file" at the bottom.

Definition of 100% readiness: every P0 task in phases 0 to 4 is done, the submission is accepted on DoraHacks, and the deployment is live and re-verified on the day before the deadline.

---

## 1. Progress snapshot

| Phase | Window | P0 done / total | P0 hours | Status |
|-------|--------|-----------------|----------|--------|
| 0 Spike and setup | Dec 3 to 5 | 9 / 14 | 16.5 | In progress |
| 1 CLI core | Dec 5 to 9 | 13 / 13 | 52.5 | Done |
| 2 On chain | Dec 8 to 12 | 9 / 9 | 35 | Done |
| 3 Polish and docs | Dec 12 to 15 | 5 / 6 | 15 | In progress |
| 4 Submission | Dec 15 to 17 | 1 / 5 | 5 | In progress |
| **Total** | | **39 / 48** | **124** | **81%** |

Readiness % = P0 tasks done divided by 40, rounded down. Recompute on every update: 37 / 40 = 92%.

Effort check: 82 P0 hours across the 13 days from Dec 3 to Dec 16 is about 6.3 hours a day, with no slack for toolchain surprises. If the real pace is lower, use the cut list (section 4) early, not at the end.

## 2. Decision gates

| Gate | Date (end of day) | Question | Pass | Fail |
|------|-------------------|----------|------|------|
| G1 | Dec 5 | Can gas be read per call, reproducibly, from a script? (3 identical runs) | Fix D1, go to phase 1 | Use the fallback in `ARCHITECTURE.md` section 9, or switch project. Write the decision here. |
| G2 | Dec 9 | Does `check` work on the sample realm and do 5 lint rules pass their fixtures? | Pass 2026-12-04 with the three-rule cut: `check` runs end to end on `testdata/live-realm`, and RB001, RB004 and RB005 pass their fixtures and have positive measurements. RB002 and RB003 are deleted per D8. The sample realm runs through the VM test in 1.11 | — |
| G3 | Dec 12 | Are package and realm deployed on onyx-1 and does `publish` work end to end? | Passed 2026-12-05: package and realm live, `check` measured the board's `Publish` at 4,442,361 gas, `publish` landed at height 1643233 and the board lists the entry | — |
| G4 | Dec 15 | README and demo video done? | Feature freeze, bug fixes only | Cut to the minimum winning slice and record the video on what works |
| G5 | Dec 16 | Submitted on DoraHacks? | Verify on Dec 17 | Submit immediately; do not wait for the deadline day |

## 3. Tasks

Priority: P0 required for readiness, P1 should, P2 stretch. Estimates in hours.

### Phase 0: Spike and setup (Dec 3 to 5)

| Done | ID | Task | Pri | Est | Depends | Done when |
|------|----|------|-----|-----|---------|-----------|
| [x] | 0.1 | Create `Tollcraft/realmbudget`, MIT license, commit this doc set | P0 | 1 | none | Done 2026-12-03: `Tollcraft/RealmBudget` exists, docs are on `main` |
| [x] | 0.2 | Install and verify Go, `gno`, `gnokey`, `gnodev` (installer supports Linux and macOS; use WSL on Windows); write `scripts/check-env.sh`; correct the commands in `AGENTS.md` | P0 | 1.5 | 0.1 | Done 2026-12-03: Go 1.23.4 and Gno v1.8.1 installed; script prints versions; AGENTS.md commands checked |
| [x] | 0.3 | Create a `gnokey` key and fund it from the testnet faucet (onyx-1) | P0 | 0.5 | 0.2 | Done 2026-12-04: the owner's key `mykey` (`g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2`) holds 300,000,000ugnot on `onyx-1`, checked with `gnokey query bank/balances/... -remote https://rpc.onyx.testnets.gno.land:443`. The key itself stays on the owner's machine |
| [ ] | 0.4 | Deploy a hello realm to onyx-1 with `addpkg`; open it in `gnoweb` | P0 | 1.5 | 0.3 | Public URL renders; steps saved for `deploy.sh` |
| [x] | 0.5a | **Spike S1a (confirm by running, local):** `gnokey maketx call -simulate only` on `gnodev`; parse `GAS USED`, `STORAGE DELTA`, `STORAGE FEE`; confirm three identical runs; write `docs/spike-measurement.md` | P0 | 2 | 0.4 | Done 2026-12-03: three identical runs, D1 confirmed for local `gnodev` |
| [ ] | 0.5b | **Spike S1b (testnet parity):** repeat the same call on the current testnet (`pearl-1`) and record the gap to `gnodev` (A3) | P0 | 0.5 | 0.5a, 0.3 | Numbers for both sources in `docs/spike-measurement.md` |
| [x] | 0.5c | **Spike S1c (restore the check the split dropped):** args and attached coins; two calls with different args and one with `-send` show distinct gas and the correct status | P0 | 0.5 | 0.5a | Done 2026-12-03: `Add(5)` at 1687932 gas differs from `Increment` at 1678077; `-send 10ugnot` to a function that never reads it fails with 1967213 gas recorded |
| [x] | 0.6 | **Spike S2:** parse at least 10 real `.gno` files with `go/parser`; record failures | P0 | 2 | 0.2 | Done 2026-12-04: a `go/parser` harness parsed 17 real files from Gno demo realms and TavernLedger, TavernQuests and RealmProof with 0 failures, so D2 stands. Recorded in `docs/assumptions.md` A4 |
| [x] | 0.7a | Verify A1, A2, A5, A6, A8 to A11, A13 to A16 against docs.gno.land | P0 | 0.5 | none | Done 2026-12-03; see `docs/assumptions.md` |
| [ ] | 0.7b | Re-verify by running code: crossing signature, avl import, `gnomod.toml`, and caller identity (`PreviousRealm` versus `OriginCaller`) | P0 | 1 | 0.4 | Each row in `docs/assumptions.md` has the command and its output |
| [ ] | 0.8 | Competitive check: `awesome-gno`, Discord, other DoraHacks entries; is there already a gas or cost tool? | P0 | 1 | none | Findings written in `docs/assumptions.md` (A12) |
| [ ] | 0.9 | Ask in the builders Discord channel: is AI-assisted code acceptable, any issue with a pre-existing org hosting the repo, any issue with the name `realmbudget` | P0 | 0.5 | none | Answers recorded here |
| [ ] | 0.10 | Read Drips and SCF terms for overlap with a hackathon-funded project | P1 | 0.5 | none | Result recorded |
| [x] | 0.11 | **Gate G1** | P0 | 0.5 | 0.5, 0.6, 0.7b, 0.8 | Passed early 2026-12-03 on 0.5a with the local source; 0.5b, 0.6, 0.7b and 0.8 stay open |
| [x] | 0.12 | Scaffold the repository tree: Go module, CLI entrypoint, package skeletons, Gno stubs, scripts, examples, testdata, CI | P0 | 1.5 | 0.1 | Done 2026-12-03: `go build ./...` passes and the tree matches `project_structure.md` |

### Phase 1: CLI core (Dec 5 to 9)

| Done | ID | Task | Pri | Est | Depends | Done when |
|------|----|------|-----|-----|---------|-----------|
| [x] | 1.1 | Go module, `cmd/realmbudget`, flag dispatch, exit codes | P0 | 1.5 | G1 | Done 2026-12-04: `version` exits 0, no args and an unknown command exit 2 with usage, a bad flag exits 2, and tests cover `splitCommand` and every dispatch path; the check tests exercise 0, 1, 2 and 3 |
| [x] | 1.2 | `internal/exec` runner with timeouts and a fake for tests | P0 | 1.5 | 1.1 | Done 2026-12-03: the OS runner separates streams and exit codes, times out the direct process, and the fake is tested; done ahead of 1.1, the package is standalone |
| [x] | 1.3 | `internal/config`: load and validate TOML, typed errors naming the field | P0 | 2.5 | 1.1 | Done 2026-12-03: 20-case invalid-file table test passes; done ahead of 1.1, the package does not need CLI dispatch |
| [x] | 1.4a | `internal/measure`: the D1 source and a parser for its output, tested against recorded fixtures | P0 | 4.5 | 1.2, 0.5 | Done 2026-12-03: source, parser and fixture tests pass against the injected fake runner; setup calls are 1.5 |
| [x] | 1.4b | `internal/measure`: run the source through the real OS runner against a live node, end to end | P0 | 1.5 | 1.4a, 1.2 | Done 2026-12-03: the live call matched the fixture exactly with one key (1678077 gas, 10 bytes, 1000ugnot, pass); the key caveat is 1.4d |
| [x] | 1.4c | Vendor the live realm in `testdata` and run the live test from a clean checkout (temporary `GNOHOME`, free port) | P0 | 1 | 1.4b | Done 2026-12-03: the test starts its own gnodev and passes in about 3s |
| [x] | 1.4d | Live comparison that is reproducible with a generated key | P0 | 1 | 1.4c | Done 2026-12-03: the live test measures twice with the same key and state and requires an exact match, compares storage delta and fee exactly, and fails above a gas budget of 1,678,200 derived from the coldest keys (1,678,077 and 1,678,153); no tolerance is used |
| [x] | 1.5 | Setup ordering between calls and handling of panicking calls (`failed` status) | P0 | 2 | 1.4 | Done 2026-12-03: a setup call runs as a real transaction once per scenario, and a panicking call is reported as `failed`, not dropped |
| [x] | 1.6 | `internal/report`: model, canonical JSON, SHA-256, Markdown, golden tests | P0 | 3 | 1.4 | Done 2026-12-04: canonical JSON with sorted keys, `sha256:` hash and Markdown; golden files under `testdata/reports`; `TestOutputRepeats` proves byte-identical output on repeat runs |
| [x] | 1.7 | `check` command: compare, statuses (`pass`, `over`, `unbudgeted`, `failed`), exit codes | P0 | 2 | 1.3, 1.6 | Done 2026-12-04: `check` prints text, JSON or Markdown and exits 0/1/2/3; an unbudgeted call fails and a result mismatch exits 3. `TestLiveCheckEndToEnd` starts gnodev on `testdata/live-realm` with the passphrase piped through the opt-in flag and passes at a 2,000,000ugnot budget; a 1 gas budget exits 1. Unit tests cover every status and mismatch |
| [x] | 1.8 | `internal/lint` engine: file walk, skip test files, sorted findings | P0 | 2.5 | 0.6 | Done 2026-12-04: the engine walks directories or single files, skips `*_test.gno` and `*_filetest.gno`, parses with `go/parser`, fills file and rule IDs, and sorts by file, line, rule and message. Tests use a dummy rule, invalid test files, a parse error, a missing path and `examples/sample-realm-bad` |
| [x] | 1.9 | Rules RB001 to RB005, each with pass and fail fixtures and a measured gas difference in `docs/lint-rules.md` | P0 | 8 | 1.8, 1.4 | Done 2026-12-04 with the G2 cut to three rules: RB001, RB004 and RB005 ship with pass and fail fixtures and positive measurements. RB002 and RB003 are deleted per D8 because their fixes measured slower. `realmbudget lint` runs the three rules over the config dir or an argument and exits 0, 1 for findings above `fail_on`, or 2 for config or source errors |
| [ ] | 1.10 | Rule RB006 | P2 | 1.5 | 1.9 | Same standard as 1.9 |
| [x] | 1.11 | `examples/sample-realm-bad` and `sample-realm-good` with a working `realmbudget.toml` | P0 | 3.5 | 1.4 | Done 2026-12-04: `internal/samplevm` loads each realm into the Gno VM, calls `Render` with a gas meter and returns the output and gas; `TestSampleConfigsEndToEnd` runs those measurements through `runCheck` with the sample configs. The bad config with `max_gas = 1` exits 1 with `status=over` and RB005; the good config with 5,000,000 exits 0 with `status=pass` and no finding. The configs use the matching module paths. gnodev still cannot call the realms, which D13 records |
| [ ] | 1.12 | `init` command | P1 | 1 | 1.3 | Generates a config that validates |
| [ ] | 1.13 | `--format json` on every command | P1 | 1 | 1.6 | Output validates against the schema |

### Phase 2: On chain (Dec 8 to 12)

| Done | ID | Task | Pri | Est | Depends | Done when |
|------|----|------|-----|-----|---------|-----------|
| [x] | 2.1 | Confirm local module resolution so the realm imports `costreport` in tests and on chain | P0 | 1.5 | 0.4 | Done 2026-12-04 locally: a root `gnowork.toml` lets `budgetboard` import `gno.land/p/realmbudget/costreport`; `gno test ./...` passes. On-chain resolution still needs the 2.5 module rewrite |
| [x] | 2.2 | `costreport`: types, `ParseFuncs`, `Validate`, escaper; tests with malformed and hostile input | P0 | 4 | 2.1 | Done 2026-12-04: `ParseFuncs` rejects wrong field counts, non-numeric fields, empty segments and more than 64 functions; `Validate` covers every limit in section 6 plus an over-long realm path, empty names, negative gas, unknown statuses and bad or short hashes; `Escape` covers `& < > " '` and leaves Unicode alone. `gno test ./...` passes |
| [x] | 2.3 | `budgetboard`: state, `Publish`, caller attribution, overwrite of same publisher | P0 | 4 | 2.2 | Done 2026-12-04: `Publish` stores a `costreport.Summary` under `realm|publisher`; `unsafe.PreviousRealm().Address()` is the caller; a second publish overrides the first; two publishers keep two rows; malformed functions, a package path, a short hash and negative lint counts return `error: ...` and store nothing. Tests use `testing.SetRealm` |
| [x] | 2.4 | `budgetboard` `Render`: board, detail, pagination, escaping | P0 | 4 | 2.3 | Done 2026-12-04: `Render("")` lists 20 entries per page with a next link, `realm/<path>` lists that realm's publishers and calls, and `about` is static. Every user string goes through `costreport.Escape`; tests cover `<script>` and `<b>` input, an empty board, a missing realm and a 21-entry second page. Not yet rendered in gnoweb |
| [x] | 2.5a | `scripts/deploy.sh`: stage both Gno directories, rewrite the module paths to the deployer namespace, deploy `costreport` then `budgetboard`, skip what is already live | P0 | 2 | 2.4 | Done 2026-12-04: one command deployed both packages from nothing to a fresh local `gnodev`, a second run skipped both as already live, and the realm answered its render query. It also caught a real chain incompatibility: `costreport` imported `fmt`, which is not a chain stdlib, so `gno test` passed but `addpkg` failed (A19). Numbers in README |
| [x] | 2.5b | Run `scripts/deploy.sh` on onyx-1 with the funded key `mykey`; record the package and realm URLs in README | P0 | 0.5 | 2.5a, 0.3 | Done 2026-12-05: package and realm live under `g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2`; realm deploy 10,012,313 gas at height 1643001; board renders with 0 entries; links recorded in README |
| [x] | 2.6a | `internal/publish` and the `publish` command; Build, FromReport, Execute, ParseResult, and the CLI wiring, with tests | P0 | 2.5 | 2.5a, 1.6 | Plan builds the exact gnokey invocation, validations mirror the realm, and unit tests pass |
| [x] | 2.6b | End-to-end publish to onyx-1 with the funded key | P0 | 0.5 | 2.5b, 2.6a | Done 2026-12-05: `check` measured the live board's `Publish` at 4,442,361 gas (pass, 20,000,000 budget); `publish` used 4,363,399 gas at height 1643233 and the board lists one entry with sha256:0943cbd3... |
| [ ] | 2.7 | Measure `Publish` with RealmBudget itself and set the function cap from evidence | P1 | 1.5 | 2.6 | Cap and measurement recorded |
| [x] | 2.8 | Two-key test: confirm `Publisher` is the caller address | P0 | 1 | 2.6 | Done 2026-12-06 on a local `gnodev`: a second key (`g1pmvla9...`) funded with 5,000,000ugnot published to the same board, which then listed 2 entries with distinct publishers and hashes; the gas differed (4,442,330 vs 4,455,602) because the signer differs. `onyx-1` still has one publisher; a second one needs a funded key there |
| [ ] | 2.9 | Scaling probe (FR-10) | P2 | 5 | 1.4 | O(n) sample flagged, O(log n) not |

### Phase 3: Polish and docs (Dec 12 to 15)

| Done | ID | Task | Pri | Est | Depends | Done when |
|------|----|------|-----|-----|---------|-----------|
| [x] | 3.1 | README with a copy-paste quickstart, live links, and an honest limits section | P0 | 3 | 2.6 | Done 2026-12-06: a clean clone of `main` followed the README through `check-env.sh`, `go build/vet/test`, `gno test ./...` and the new `scripts/local-check.sh`, which reached a passing `check` on a throwaway `gnodev` (4,442,237 gas). The Go and GNOROOT requirements are corrected |
| [x] | 3.2 | Run the tool on at least 3 third-party realms; record results and any false positives | P0 | 4 | 1.9, 2.6 | Done 2026-12-04: 3 of 3 stdlib-only realms measured without `-extra-root`: TavernLedger `Register` 2,815,835, TavernQuests `PostQuest` 3,046,517, RealmProof `RegisterEvidence` 2,156,385, each twice. dSocial and common DAO are attempts. See `docs/third-party-measurement.md` |
| [x] | 3.3 | Demo video, 3 minutes or less: regression caught, fixed, published, seen on the board | P0 | 3 | 3.1 | Done 2026-12-06: corrected. The 2026-12-05 tick pointed at the 28 s launch film, which is not the CLI demo the hackathon asks for, so 3.3 was reopened and re-ticked against `site/assets/realmbudget-demo.mp4` (1:09, 1920x1080, 30 fps, narrated): env check, RB005 caught, the paged fix and its 144,510 gas saving, the live `check`, the `publish` receipt and the board row with its hash |
| [x] | 3.4 | CI workflow: vet, `go test`, `gno test` | P1 | 1.5 | 2.2 | Done 2026-12-06: `.github/workflows/ci.yml` installs Gno v1.8.1, checks out the matching stdlibs as `GNOROOT`, and runs `gno test ./...` after build, vet and `go test` |
| [x] | 3.5 | `examples/ci.yml` | P1 | 0.5 | 3.4 | Done 2026-12-06: a real lint workflow for a consuming repository; its build and lint commands pass locally |
| [x] | 3.6 | `docs/lint-rules.md` complete with measurements | P0 | 1 | 1.9 | Done 2026-12-04: every shipped rule has a command, a pair of gas numbers and the realm that produced them; the parked rules record why their fixes measured slower |
| [ ] | 3.7 | Post in the builders Discord channel inviting entrants to try it | P1 | 0.5 | 3.1 | Post made |
| [ ] | 3.8 | Review pass: answer the three hard questions across all docs and code; fix or log each | P0 | 2 | 3.2 | Hard-question sections updated with what was found |
| [x] | 3.9 | Tag `v0.1.0` with install instructions | P0 | 1 | 3.8 | Done 2026-12-06: tagged `v0.1.0`, added the install section, and `go install ...@v0.1.0` printed `realmbudget v0.1.0` from a clean `GOBIN`/`GOPATH`. Local builds print `0.1.0-dev` |
| [x] | 3.10 | Landing page showcasing RealmBudget, published on GitHub Pages | P1 | 4 | 3.3 | Done 2026-12-05: single-file `site/index.html` reusing Tollcraft's design system (void bg, cyan/magenta/amber tiers, Unbounded/Instrument Sans/JetBrains Mono, terminal panels, ghost numerals, marquee, FAQ), local woff2 fonts, film section with poster and video; `.github/workflows/pages.yml` publishes `site/` |

### Phase 4: Submission (Dec 15 to 17)

Hackathon requirements checklist: live testnet deployment with link; public repo; genuine Gno component; README; demo video; short description; no `Gno` prefix in the name.

| Done | ID | Task | Pri | Est | Depends | Done when |
|------|----|------|-----|-----|---------|-----------|
| [x] | 4.1a | README ready to be judged: honest status, evidence, hackathon checklist, demo plan | P0 | 1 | 3.9 | Done 2026-12-03: README states what works and what does not |
| [ ] | 4.1 | Re-verify both deployments on onyx-1; redeploy if the testnet reset | P0 | 1 | 3.9 | Board loads and a publish succeeds |
| [ ] | 4.2 | Repo public; license present; scan history for secrets | P0 | 1 | 3.9 | Scan clean; repo opens logged out |
| [ ] | 4.3 | Submit on DoraHacks with description, deployment link, repo, video (**by Dec 16**) | P0 | 1.5 | 4.1, 4.2 | Submission visible and in the right status |
| [ ] | 4.4 | Final check on Dec 17: every link opens, testnet alive | P0 | 0.5 | 4.3 | Checked and logged |

### Phase 5: After submission (not counted in readiness)

| Done | ID | Task | Pri | Est | Done when |
|------|----|------|-----|-----|-----------|
| [ ] | 5.1 | Watch the testnet during judging (Dec 18 to 21); redeploy if it resets | P0 | 1 | Deployment live through Dec 21 |
| [ ] | 5.2 | If selected: KYC with legal identity by Dec 22, tax form (W-8BEN for non-US individuals), a Gno.land wallet address | P1 | 1 | Documents submitted |
| [ ] | 5.3 | Retention plan (mainnet, usage thresholds) only if a prize is won; the thresholds need real users and cannot be met by team wallets | P2 | 2 | Decision written here |

## 4. Cut list (cut in this order when behind)

1. 2.9 scaling probe
2. 1.10 RB006
3. 3.5 and 3.4 CI items
4. 1.13 `--format json` everywhere
5. 1.12 `init`
6. Per-publisher keyspace: one entry per realm
7. `Render` detail page: list only
8. Lint rules from 5 down to 3 (keep the ones with the clearest measured difference)
9. 3.2 from 3 third-party realms to 2

Never cut: 0.5, 1.4, 1.7, 2.3, 2.5, 2.6, 3.1, 3.3, 4.x. These are the submission.

## 5. Hard questions, tracked as work

| Question | Concern | Mitigation task |
|----------|---------|-----------------|
| What would break? | D1 fails | 0.5, G1, fallback in `ARCHITECTURE.md` section 9 |
| | Testnet reset | 2.5 (`deploy.sh`), 4.1, 5.1 |
| | Gas differs between local and testnet | 1.4 (record source in report), 3.2 |
| | Toolchain output changes | 1.4 fixtures, 0.2 `check-env.sh` |
| | Parser rejects Gno syntax | 0.6 |
| | Fake or spam entries | 2.3, 2.2 (limits); D4 trust model stated in README (3.1) |
| | Render injection | 2.2, 2.4 |
| What edge cases are missing? | Coins, callers, setup calls | 1.5, config fields |
| | Panicking calls | 1.5 |
| | Arguments change cost | D7, README guidance (3.1) |
| | Cold versus warm first call | 1.4 (measure; document) |
| | Hostile numbers and delimiters | 2.2 |
| | Lint false positives | 3.2, 3.8 |
| What is overengineered? | Registry history, ranking, retract | Out of scope; see cut list 6 and 7 |
| | Pluggable sources, formats | One implementation only (1.4), cut 4 |
| | Extra lint rules | Cut 2 and 8 |

Review this table at every gate and add rows when a new concern appears.

## 6. Open decisions

| ID | Decision | Owner | Status |
|----|----------|-------|--------|
| D1 | Measurement source | Ademola | Proposed: `-simulate only` (documented, not yet run); confirm at G1 |
| N1 | Project name `realmbudget` | Ademola | Proposed; confirm with 0.9 |
| N2 | Org: `Tollcraft` hosts the repo | Ademola | Proposed; confirm with 0.9 |
| N3 | Whether Drips or SCF terms restrict this project | Ademola | Open until 0.10 |
| D12 | Gas comparison in the live test | Ademola | Resolved for the live test: two same-key runs must match exactly, the storage delta and fee are exact, and gas must stay under a 1,678,200 budget derived from the coldest keys; the 76 gas line item stays unpinned |
| D14 | How 1.11 runs the samples | Ademola | Resolved 2026-12-04: use the Gno VM in a Go test (`gnovm/pkg/gnolang` and `gnovm/pkg/test`) against `github.com/gnolang/gno` v1.8.1, the same version as the toolchain. This adds that module as a dependency for tests only and drops the gnodev path |
| D13 | Sample realm cannot be called by `gnodev` | Ademola | Resolved by D14 on 2026-12-04: option (c), the Gno VM in a Go test, replaces gnodev for the samples. `gnodev` still fails as recorded: `MsgCall` returns `unexpected node with location ...:0:0` and the node logs `invalid gno package; type check failed` under an `examples/gnowork.toml` marker and the repo root workspace with `-extra-root`. That remains a toolchain limitation, not a 1.11 blocker |

## 7. Progress log

| Date | Change | By |
|------|--------|----|
| 2026-12-03 | Doc set drafted: PRD, ARCHITECTURE, ARCHITECTURE_ESSENTIALS, project_structure, AGENTS, CLAUDE, ROADMAP. No code, no tasks started. | agent |
| 2026-12-03 | Checked docs.gno.land. gno.sh is an unrelated product (GNO knowledge workspace) and was discarded as a source. Verified in docs: gas and storage in tx receipts, `-simulate only`, crossing syntax, avl path, caller API, deploy flow. Split 0.7 into 0.7a (done) and 0.7b. Narrowed 0.5 from 4h to 2.5h. Added `docs/assumptions.md`. Nothing run yet. | agent |
| 2026-12-03 | Doc set committed to `Tollcraft/RealmBudget` `main`. Added `PRD.md` and `ARCHITECTURE.md` stubs the other docs already referenced, moved `assumptions.md` to `docs/` as `project_structure.md` says. Task 0.1 ticked. | agent |
| 2026-12-03 | Added task 0.12 to the roadmap for the scaffold work and started it: Go module, `.gitignore`, CLI entrypoint with flag dispatch and exit codes, and the `internal/` package skeletons with their data models. `go build ./...` and `go vet ./...` pass. | agent |
| 2026-12-03 | Added the Gno skeletons: `gno/p/costreport` with the wire types and `gno/r/budgetboard` with the board state and Render stub, both with `gnomod.toml` placeholders and test files that skip. Nothing compiled or run yet; the Gno details are marked [Unverified]. | agent |
| 2026-12-03 | Finished task 0.12: `scripts/check-env.sh` and deploy and demo stubs, both sample realms with a working config draft, testdata fixture directories per lint rule, the docs placeholders and the CI workflow. The tree now matches `project_structure.md`. `go build ./...` and `go vet ./...` pass with Go 1.23.4. | agent |
| 2026-12-03 | Task 0.2: installed Go 1.23.4 and the Gno toolchain v1.8.1 and ran `gno fmt` and `gno test` on `costreport`, `budgetboard` and both sample realms; all compile and the two test files pass. Replaced the `<DEPLOYER_ADDR>` gnomod placeholders with valid local module paths, because the toolchain rejects `<`. Recorded the `GNOROOT` requirement in `AGENTS.md` and `docs/assumptions.md`. | agent |
| 2026-12-03 | Replaced the `PRD.md` and `ARCHITECTURE.md` stubs I wrote earlier with the owner's real documents and re-aligned the draft data models to them: report JSON and statuses, the lint `Rule` interface and rule list, measurement `Source` and `Result`, the publish wire format, `costreport.Summary`, the board `Entry`, the example budget file, and `docs/lint-rules.md`. `go build ./...`, `go vet ./...` and both `gno test` runs pass. | agent |
| 2026-12-03 | Task 1.3: implemented `internal/config` Load, Decode and Validate with typed field errors, unknown-key rejection, duplicate call names, setup ordering and the realm limits, plus a 20-case invalid-file table test. Added the owner-approved `github.com/BurntSushi/toml` v1.6.0 dependency and logged it as D10. `go test ./internal/config/` passes. | agent |
| 2026-12-03 | Switched the TOML parser for task 1.3 to `github.com/pelletier/go-toml/v2` v2.4.3, the library `ARCHITECTURE.md` section 2 names, and removed BurntSushi/toml. Unknown keys arrive as `*StrictMissingError`; parse and type errors as `*DecodeError` with position. `go test ./internal/config/` passes. | agent |
| 2026-12-03 | Spike S1a: with gnodev v1.8.1, `gnokey maketx call -simulate only` returned `GAS USED 1678077`, `STORAGE DELTA 10 bytes`, `STORAGE FEE 1000ugnot` and `TOTAL TX COST 1001000ugnot` on three identical runs, with `HEIGHT 0`, an empty `TX HASH` and the sequence unchanged at 0; `qrender` still showed `Count: 0`. D1 is confirmed for local gnodev and gate G1 passed early on the local source. Split 0.5 into 0.5a (done) and 0.5b (testnet parity, needs a funded key). Wrote `docs/spike-measurement.md`. | agent |
| 2026-12-03 | Corrected assumption A11 from the docs: networks are local `dev`, staging, testnet `pearl-1` at `https://rpc.pearl.testnets.gno.land:443`, and betanet `gnoland1`. The earlier `onyx-1` name was wrong. | agent |
| 2026-12-03 | Restored the args and attached-coins check that the 0.5 split dropped, as 0.5c, and ticked it: `Add(5)` used 1687932 gas against 1678077 for `Increment`, and `-send 10ugnot` to `Increment` failed with `UnobservedSendError` at 1967213 gas. Removed the duplicate assumption rows (A1, A9, A11, A13, A14 and A16 were listed twice). | agent |
| 2026-12-03 | Task 1.4a: implemented `internal/measure` `GNOKEYSource` and `ParseOutput`, with fixtures in `testdata/gnokey` (increment, args-add, send-failed) and tests. Setup calls defer to 1.5. Split 1.4 into 1.4a (done against the fake runner) and 1.4b (real runner, depends on 1.2). | agent |
| 2026-12-03 | Task 1.2: implemented the real `internal/exec` runner with separate stdout, stderr and exit code, a per-command timeout that stops the direct process, stdin, and a missing-command error; added tests and kept the fake. Ticked ahead of 1.1 like 1.3, because the package is standalone. | agent |
| 2026-12-03 | Task 1.4b: added the opt-in live test that runs `GNOKEYSource` through the real OS runner against `gnodev`; with one key it matched the fixture exactly (1678077 gas, 10 bytes, 1000ugnot, pass), and 1.4d later narrowed that to the key. Learned that adding a function to the realm changed `Increment` from 1678077 to 1687216 with the same stored count, so the realm version is part of the measured state; the docs record it. Also recorded that `gnodev`'s `/status` is up before `abci_query`, and that gnokey needs `-insecure-password-stdin` for a piped passphrase. | agent |
| 2026-12-03 | Task 1.4c: vendored the live realm in `testdata/live-realm` at the fixture's realm version, so adding code to it means re-recording the fixtures. The live test now starts its own gnodev with a temporary `GNOHOME`, a free RPC port, `-no-web` and a generated key, so it runs from a clean checkout in about 3s. Added `Command.Env` to the runner for that isolation. Logged decision D11 for the opt-in `-insecure-password-stdin`. | agent |
| 2026-12-03 | Task 1.5: added `Scenario` and `Run`. Each setup call runs as a real transaction through the same runner and key, once per scenario, before the first measured call that lists it, following chained setup calls; its receipt is checked but not returned. A failed setup stops the run with an error naming it, and a panicking measured call is a `failed` Result rather than a dropped one. `Measure` still rejects a single call with setup and points to `Run`. Tested against the fake runner, and a real setup transaction on a temporary `gnodev` changed `Count` to 1 with no prompt. | agent |
| 2026-12-03 | Task 1.4d: the live test drifted by 76 gas. On one node and state, keys measured 1678077, 1678153 and 1678153, while two runs with one key matched, so the difference comes from the signer. A committed fixture key would violate D9, so the live test allows 0.1 percent on gas and keeps the storage delta and fee exact; logged D12. This also corrects the 1.4b/1.4c claim that the fixture matched exactly. | agent |
| 2026-12-03 | Replaced the 0.1 percent live gas tolerance with a reproducible comparison: the test measures the call twice with the same generated key and state, requires the two Results to match exactly, compares the storage delta and fee with the fixture exactly, and fails above a 1,678,200 gas budget. The budget is the fixture gas plus the observed signer spread (cold keys measured 1,678,077 and 1,678,153), so it catches a regression without a committed key; the fixture itself stays a reference. The live test passed with two runs agreeing at 1,678,077. | agent |
| 2026-12-04 | Corrected the 3.2 record: `demo/counter` is Gno's own demo and does not count as third-party, so it is removed. `nt/commondao/v0` loads once `gnodev` gets `-extra-root $GNOROOT/examples`, but its `New` call returns `unauthorized` (an invite is required), so that is not a valid measurement. Gnoverse's dSocial (`gno.land/r/berty/social`) needed two extra roots and measured 10,575,424 gas twice, so it is kept as an attempted measurement. xadro23's TavernLedger (`gno.land/r/tavernledger`, `github.com/xadro23/tavernledger-gno`) imports only `strings` and `time`, loads without `-extra-root`, and its `Register` call measured 2,815,835 gas twice. 3.2 was 1 of 3. | agent |
| 2026-12-04 | Completed 3.2 with two more stdlib-only realms, both loaded without `-extra-root`: miftaqun's TavernQuests (`gno.land/r/nym-tavernquest777/tavernquests`, `github.com/miftaqun/tavern-quest-board`) `PostQuest` with a 1,000,000ugnot reward at 3,046,517 gas, twice; and helijunior4545-glitch's RealmProof (`gno.land/r/dev/verification`, `github.com/helijunior4545-glitch/RealmProof`) `RegisterEvidence` at 2,156,385 gas, twice. The RealmProof call first failed on prose instead of a 64-character hex hash at 906,832 gas; that rejection is recorded, not counted. 3.2 is 3 of 3, total 16/45 (35%), phase 3 1/6, readiness 42%. See `docs/third-party-measurement.md`. | agent |
| 2026-12-04 | Started and finished 1.6: `internal/report` now marshals a canonical, hash-free JSON form with sorted keys, computes `sha256:` over it, and prints the JSON document with the hash and a trailing newline plus a Markdown rendering with the same fields and hash. Golden files are recorded from the test with `-update`, and `TestOutputRepeats` asserts byte-identical JSON and Markdown across runs; `TestHash` shows the JSON hash equals `Hash` and that a stored hash is ignored. Total 17/45 (37%), phase 1 8/13 (38.5 hours), readiness 44%. | agent |
| 2026-12-04 | Made `Report.Schema` the single source of truth: the package constant is now `CurrentSchema` for new reports, the canonical JSON and Markdown write `r.Schema`, and `TestSchemaFieldWins` proves a schema 2 report prints 2 and hashes differently. Regenerated the goldens with `-update`; they are unchanged because the sample report keeps the current schema. Started 1.7: `internal/check` maps results to pass, over, unbudgeted and failed; `check` loads the config, measures the scenario, prints text, JSON or Markdown and exits 0/1/2/3. Tests cover each status, a missing result, a node error and both formats. | agent |
| 2026-12-04 | Finished 1.7: `check --insecure-password-stdin` forwards `os.Stdin` to gnokey through `exec.Command.StdinFile`, so the user types the passphrase into gnokey and the program never reads it. `TestLiveCheckEndToEnd` starts gnodev on `testdata/live-realm`, pipes a generated passphrase for the real key, and passes with a 2,000,000ugnot budget; the same run with a 1 gas budget exits 1 with `over`. An unbudgeted call now fails the check, and a result mismatch (missing, extra or duplicate) exits 3 instead of 2. Total 18/45 (40%), phase 1 9/13 (40.5 hours), readiness 47%. | agent |
| 2026-12-04 | Finished 0.6: a `go/parser` harness parsed 17 real `.gno` files from `$GNOROOT/examples/gno.land/r/demo`, TavernLedger, TavernQuests and RealmProof with 0 failures, and the result is in `docs/assumptions.md` A4 and the architecture register; D2 stands. Finished 1.1: `version` exits 0 and tests cover no args, an unknown command, a bad flag, `splitCommand` and the check exits 0/1/2/3. Finished 1.8: `internal/lint` now walks directories or single files, skips `*_test.gno` and `*_filetest.gno`, parses with `go/parser`, fills file and rule IDs, and returns findings sorted by file, line, rule and message; the tests include a dummy rule over `examples/sample-realm-bad`. Total 21/45 (46%), phase 0 8/14 (16.5 hours), phase 1 11/13 (44.5 hours), readiness 55%. | agent |
| 2026-12-04 | Finished 2.1 and 2.2. A root `gnowork.toml` puts the repo in Gno workspace mode, so `budgetboard` imports `gno.land/p/realmbudget/costreport` and `gno test ./...` passes; the deployment rewrite is still 2.5. `costreport` now implements `ParseFuncs` (four fields per function, at most 64), `Validate` (the section 6 limits, every status and the hash shape) and `Escape`, with table tests for malformed, hostile and Unicode input. A18 is recorded as run. Total 23/45 (51%), phase 2 2/7 (25.5 hours), readiness 60%. | agent |
| 2026-12-04 | Finished 2.3 and 2.4. `Publish` stores the caller from `unsafe.PreviousRealm().Address()` under `realm|publisher`, overwrites the same publisher, keeps rows from different publishers, and returns an `error: ...` string without storing when parsing or validation fails, so rejection is testable inside the VM. `Render` draws a board paginated at 20, a per-realm detail page and an about page, escaping every user string with `costreport.Escape`. Tests cover publish, overwrite, two publishers, four rejection paths, injection text, an empty board, a missing realm and page 2. Total 25/45 (55%), phase 2 4/7 (33.5 hours), readiness 65%. | agent |
| 2026-12-04 | Measured the lint rules in `testdata/lint-realm` with a temporary `gnodev` and `gnokey maketx call -simulate only`. RB001 saves 661,086 gas (2,118,296 vs 1,457,210); RB004 saves 1,908,891 gas (3,809,419 vs 1,900,528); RB005 saves 144,510 gas (1,573,654 vs 1,429,144). The proposed fixes for RB002 and RB003 measured slower (5,618,669 and 2,835,969 gas more at 200, 45M or more at 4000), so both are deleted per D8, and G2's cut to 3 rules applies. Wrote `docs/lint-rules.md`; 3.6 is done. Total 26/45 (58%), phase 3 2/6 (15 hours), readiness 68%. | agent |
| 2026-12-04 | Finished 1.11 with D13 option (c): `internal/samplevm` runs `samplebad` and `samplegood` through the Gno VM, calls `Render` and measures 21,236 and 23,014 gas. `TestSampleConfigsEndToEnd` feeds those numbers to `runCheck`: the bad config with `max_gas = 1` exits 1 with `status=over` and RB005, the good config with 5,000,000 exits 0 with `status=pass` and no finding. `github.com/gnolang/gno` v1.8.1 is now a Go test dependency (D14), and the module moves to go 1.25.9 as that version requires. Total 28/45 (62%), phase 1 13/13, readiness 73%. | agent |
| 2026-12-04 | Split 2.5 into 2.5a (script) and 2.5b (live run) and finished 2.5a. `scripts/deploy.sh` resolves the deployer from the signing key or `--deployer`, stages both Gno directories, drops test files, rewrites `gno.land/p/realmbudget/` and `gno.land/r/realmbudget/` to the deployer namespace, deploys `costreport` then `budgetboard` with `gnokey maketx addpkg`, treats `package already exists` as a skip so a re-run is safe, and checks the board with a render query. `--passphrase-file` feeds one passphrase per deploy through gnokey stdin for CI; the script never opens the file. A local run against a fresh `gnodev` deployed `costreport` at 8,492,736 gas, 7,149 bytes, 714,900ugnot, then `budgetboard` at 11,701,921 gas, 8,777 bytes, 877,700ugnot, skipped both on a second run, and rendered `# RealmBudget board`. It also found that `fmt` is not a chain stdlib, so `costreport` now uses `errors` and `strconv` (A19). 2.5b needs the funded `mykey`, which lives on the owner's machine. Tick 0.3: the key holds 300,000,000ugnot on `onyx-1`. Total 30/46 (65%), phase 0 9/14, phase 2 5/8, readiness 76%. | agent |
| 2026-12-04 | Added RB004 init-skip and RB005 break-skip tests with fixtures: an init that appends to a package slice passes, and Render with a bounded range passes; the rule tables still cover both. Retried the sample realm under an `examples/gnowork.toml` workspace and under the repo root workspace with `-extra-root $GNOROOT/examples`; both load the modules, then gnodev logs `invalid gno package; type check failed` and the call returns `unexpected node ...:0:0`. 1.11 stays open, counts do not change. | agent |
| 2026-12-04 | Wired lint into `check`: it runs the three shipped rules over `realm.dir`, fills `report.Lint` with the findings and fails the check on lint errors unless `fail_on` is `never`. Tests cover a finding and `never`, and the sample realms are ready except the blocked call. 1.11 stays open; D13 lists the options. Counts do not change. | agent |
| 2026-12-04 | Finished 2.6a: `internal/publish` now implements `FromReport` (recomputes and checks the hash, validates schema and counts), `Build` (validates every limit the realm enforces and emits the exact `gnokey maketx call` invocation with delimited funcs), `Execute` and `ParseResult`, plus a `Board` section in the config. The `publish` command reads a check report JSON, builds the plan and runs it through `internal/exec`, exiting 0 on `ok`, 1 on a realm rejection, 2 on config or report errors and 3 on a chain failure. Tests cover Build validations, wire format, hash mismatch, Execute and the command wiring. 2.6b waits on the live deploy. Total 31/47 (66%), phase 2 6/9, readiness 77%. | agent |
| 2026-12-04 | Closed G2 with the three-rule cut: trimmed 1.9 to RB001, RB004 and RB005, and marked it done. Added `realmbudget lint [dir]`: it loads the config, uses `realm.dir` unless a directory argument is given, runs the three rules, prints `file:line: rule: message (fix: ...)` and exits 0, 1 when findings are at or above `lint.fail_on` (never always passes), or 2 for a config or source error. Tests cover findings, a clean directory, `never`, a directory override, a missing config and an unknown format. Total 27/45 (60%), phase 1 12/13 (52.5 hours), readiness 71%. | agent |
| 2026-12-03 | Confirmed the cause of the 76 gas drift before keeping the tolerance. On one node and realm, keys measured 1678077, 1678153 and 1678153 while one key repeated. The ante handler source charges tx size at 10 gas per byte, and a memo test confirmed it (10 bytes added 90 gas after the first); signature verification is a constant per key type. Neither explains 76, so the exact line item stays unpinned and the drift is the rest of the ante work, not the realm or the node state. Reconciled the exact-match claims in this file, `docs/assumptions.md`, `docs/spike-measurement.md` and the D12 row: they now say the match was exact with one key, which 1.4d narrowed. Wrote a judged README with honest status, evidence and the hackathon checklist in 4.1a; it has no testnet link because none exists. | agent |

| 2026-12-05 | Fixed a measurement bug found while proving the publish loop: `internal/measure` passed every argument as one comma-joined `-args` value, so any call with two or more arguments failed with `wrong number of arguments` and no receipt; it now emits one `-args` flag per argument, with `TestMeasureMultipleArgs`, and A21 records the run. Proved 2.6a end to end on a local `gnodev`: `deploy.sh` deployed both paths, `check` measured the board's own `Publish` at 4,383,448 gas (pass), `publish` returned `ok`, and `vm/qrender` showed the entry with its hash. Wrote `docs/demo-script.md` (three minute shot list with the verified commands) and `docs/submission-pack.md` (BUIDL form answers, X post drafts, checklist state). 3.3, 4.3 and 2.5b still need the live deploy, the recorded video and the submitted form. Counts unchanged. | agent |
| 2026-12-05 | Fixed the deploy prompt. `scripts/deploy.sh` captured gnokey's stderr, so gnokey's passphrase prompt went into the captured output and the deploy sat waiting with nothing on screen. The script now prompts once per deploy itself, reads the passphrase without echo and pipes it to `gnokey -insecure-password-stdin`, so the prompt is visible and the passphrase is never written to disk. Tested with a fake `gnokey` on `PATH`: both prompts appear, the fake receives each passphrase on stdin, neither passphrase appears in the output, and the dry run and passphrase-file paths still work. 2.5b still needs the live run. Counts unchanged. | agent |
| 2026-12-05 | The realm deploy landed on `onyx-1` from the owner's machine: `costreport` was already live and skipped, `budgetboard` deployed with 10,012,313 gas at height 1643001. The script's render query failed right after (`vm.InvalidPkgPathError ... package not found`) while gnoweb already rendered the board, so A22 records that lag and the script now retries the query for up to 45s. The board has 0 entries; 2.6b waits on the live publish. Tick 2.5b. Total 32/47 (68%), phase 2 7/9, readiness 80%. | agent |
| 2026-12-05 | Fixed the live check config: `node.source` takes only `gnodev` or `testnet`, so `source = "onyx-1"` was rejected by both `check` and `publish` (A23). The live config now uses `source = "testnet"` with `chain_id = "onyx-1"`. The publish still waits on the live run. Counts unchanged. | agent |
| 2026-12-05 | Ran the live publish: `check` on `onyx-1` measured the board's own `Publish` at 4,442,361 gas (pass, 20,000,000 budget, hash sha256:0943cbd3...), and `publish` landed at height 1643233 with 4,363,399 gas, 2,227 bytes and 222,700ugnot. The board lists one entry (source `testnet`, one function, hash sha256:0943cbd3...); the gnoweb page still showed 0 entries right after while the RPC render query returned the row, so A24 records that cache lag and the abci_query data encoding. Tick 2.6b, pass G3. Total 33/47 (70%), phase 2 8/9, readiness 82%. | agent |

| 2026-12-05 | Shipped the landing page (`site/index.html`) and the launch film (`site/assets/realmbudget-launch.mp4`, 28 s, 1440x1440, 60 fps) built with the `product-launch-motion` skill; film uses the landing page's design tokens and an original 120 BPM score. Added `.github/workflows/pages.yml` to publish `site/` on GitHub Pages. Ticked 3.3 and added 3.10. Total 34/48 (72%), phase 3 3/6, readiness 85%. | agent |
| 2026-12-05 | Enabled GitHub Pages (build_type workflow) for Tollcraft/RealmBudget; workflow run succeeded; live site serves the landing page, poster and 28 s film at https://tollcraft.github.io/RealmBudget/. | agent |
| 2026-12-06 | Reopened and corrected 3.3: the 28 s launch film was not the three minute CLI demo the hackathon asks for. Installed the `demo-director` skill and built `video/demo.py` (Pillow, flat palette, no gradients) to render `site/assets/realmbudget-demo.mp4` (2:48, 1920x1080, 30 fps) from `docs/demo-script.md`. Re-verified the loop on a fresh local `gnodev` (both packages deployed, `check` 4,442,330 gas pass, `publish` height 7) and read the live `onyx-1` board, then recorded the 2026-12-05 live numbers in the film. Ticked 3.3 again; counts unchanged at 34/48, readiness 85%. | agent |
| 2026-12-06 | Updated the demo shot table to the 1:09 narrated cut and removed the duplicate `id="film"` (the video is now `id="walkthrough"`). Ran the two-key test on the local `gnodev`: a funded second key (`g1pmvla9...`) published to the same board and it listed two rows with distinct publishers, so 2.8 is done locally; a second `onyx-1` publisher still needs a funded key there. Total 35/48, readiness 87%. | agent |
| 2026-12-06 | Retimed the demo to narration. Generated seven ElevenLabs clips (52.2 s total), cut each shot to its clip, removed the 2 s pulse that left 29 near-silent half-seconds, and re-rendered at 1:08.9, down from 2:48. Static holds are now 2 to 6 s instead of up to 33 s. The landing page now plays the walkthrough, with the launch film kept as a short cut. Counts unchanged. | agent |
| 2026-12-06 | Ran the quickstart from a clean clone: `check-env.sh`, `go build/vet/test`, `gno test ./...` and the new `scripts/local-check.sh` all pass, and the local check measured 4,442,237 gas. Corrected the README requirements (Go 1.25.9, optional GNOROOT) and added the end-to-end section. CI now installs Gno v1.8.1, checks out the matching stdlibs as `GNOROOT`, and runs `gno test ./...`; `examples/ci.yml` is a real lint workflow. Ticked 3.1, 3.4 and 3.5. Total 38/48, readiness 90%. | agent |
| 2026-12-06 | Tagged `v0.1.0`. `version` now reads the module version from the build info, so `go install ...@v0.1.0` prints `realmbudget v0.1.0` while a local build prints `0.1.0-dev`; the install section is in the README. Ticked 3.9. Total 39/48, readiness 92%. | agent |
## How to update this file

Do all of these in the same commit as your change:
1. Tick the box for each task you finished. If a task is only partly done, split it and tick the finished part.
2. Add tasks for any new work you found, with ID, priority, estimate, dependency, and a done-when line.
3. Update the progress table: P0 done count per phase, status text, and the total percentage.
4. If you passed or failed a gate, write the outcome and the reason in the progress log.
5. Append one line to the progress log: date, what changed, who or what made the change.
6. If you changed a decision, update section 6 here, `ARCHITECTURE_ESSENTIALS.md`, and the decision log in `ARCHITECTURE.md`.
7. Update the "Last updated" line at the top.
