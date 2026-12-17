# RealmBudget

A cost-regression tool for Gno realms: budget gas per call, catch regressions, publish the numbers to an on-chain board.

Built for the [Gnome Tavern hackathon](https://dorahacks.io/hackathon/gnome-tavern/detail). The name has no official connection to Gno.land.

**Mainnet board (deployed 2026-12-17):** https://gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard
**Demo video (1:09, narrated):** https://tollcraft.github.io/RealmBudget/assets/realmbudget-demo.mp4
**Landing page:** https://tollcraft.github.io/RealmBudget/
**Judge guide (two-minute path):** [`docs/judge-guide.md`](docs/judge-guide.md)

## The problem, in one example

A Gno realm's gas depends on its stored state and its arguments. A change that looks harmless can raise what every caller pays. RealmBudget measures each call against a budget, lints the source for patterns that quietly cost more, and puts the result on a board anyone can read.

Three lint rules ship, and each one exists only because its fix was measured to save gas: `RB001` saves 661,086 gas per call, `RB004` saves 1,908,891, `RB005` saves 144,510. Two more candidate rules were deleted because their fixes measured slower.

The board stores one row per realm and publisher: per-function gas, the status, and a SHA-256 hash of the full report. The full report stays in the repository, so nobody pays chain storage for it.

## Live deployments

| What | Where | Proof |
|------|-------|-------|
| Mainnet realm `gnoland-1` | https://gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard | live since 2026-12-17; six rows published 2026-12-17, heights 2343959 to 2343975 |
| Mainnet package `gnoland-1` | https://gno.land/p/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/costreport | live since 2026-12-17 |
| Testnet board `onyx-1` | https://onyx.testnets.gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard | live since 2026-12-05, first row published at height 1643233 |
| Testnet package `onyx-1` | https://onyx.testnets.gno.land/p/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/costreport | live since 2026-12-05 |

Mainnet runtime detail: `gnoland-1` parks new code until an approvals oracle enables it, about 920 blocks after submit (about 90 minutes). That was measured on five packages in the same window and recorded in `docs/assumptions.md` (A29). The deploy landed at heights 2337998 and 2338002, and both pages answer 200 since 2026-12-17. The mainnet board now holds six rows from the 2026-12-17 showcase run, all published from the deployer key `mykey`: the board's own `Publish` (height 2343959, hash `sha256:aa135a6e...`), `gov/dao` `Render` (2343962, `sha256:262ae6f0...`), Six Bells `Render` (2343963, `sha256:a5d5f24c...`), `demo/profile` `SetStringField` (2343966, `sha256:b153637d...`), TavernLedger `Register` (2343969, `sha256:76a9a218...`) and RealmProof `RegisterEvidence` (2343975, `sha256:a2c1e8f0...`). The first proof row at height 2341770 (`sha256:e8f2d286...`) was replaced by the new `Publish` row.

`scripts/mainnet-showcase.sh` measures and publishes all six with one passphrase prompt: the board itself with `Publish`, three live mainnet realms with crossing calls (`gov/dao` `Render`, Six Bells `Render`, `demo/profile` `SetStringField`) measured on `gnoland-1`, and two third-party realms (TavernLedger and RealmProof) measured from source on a throwaway `gnodev`. Each publish costs about 0.32 GNOT, about 1.9 GNOT for all six.

| Realm | Function | Simulated gas / budget | Transaction gas | Height | Hash |
|-------|----------|------------------------|-----------------|--------|------|
| `.../budgetboard` | `Publish` | 4,469,989 / 20,000,000 | 4,373,167 | 2343959 | `sha256:aa135a6e...` |
| `gno.land/r/gov/dao` | `Render` | 28,822,818 / 35,000,000 | 4,363,794 | 2343962 | `sha256:262ae6f0...` |
| `.../sixbells` | `Render` | 2,673,710 / 20,000,000 | 4,380,117 | 2343963 | `sha256:a5d5f24c...` |
| `gno.land/r/demo/profile` | `SetStringField` | 7,267,550 / 10,000,000 | 4,525,723 | 2343966 | `sha256:b153637d...` |
| `gno.land/r/tavernledger` | `Register` | 2,815,835 / 3,000,000 | 4,395,169 | 2343969 | `sha256:76a9a218...` |
| `gno.land/r/dev/verification` | `RegisterEvidence` | 2,093,605 / 2,300,000 | 4,578,696 | 2343975 | `sha256:a2c1e8f0...` |

## Why this entry fits the judging criteria

| Criterion | Evidence in this repo |
|-----------|-----------------------|
| Technical quality | A Go CLI (`cmd/realmbudget`), a Gno package `costreport` and a live Gno realm `budgetboard`; Go tests and `gno test` suites; strict TOML config with typed errors; the tool never touches keys, `gnokey` signs; every Gno fact checked by running it, logged in `docs/assumptions.md` |
| Creativity | Cost numbers on chain, not in a dashboard; a report hash ties the on-chain summary to a full local report; lint rules are admitted only with a measured gas saving, and two were cut after measuring; measured three other builders' realms as real workloads |
| Appeal | A landing page with a working theme and a narrated demo video showing the lint finding, the measured saving, the live `check`, the `publish` receipt and the board row |
| Docs and demo | This README, a two-minute `docs/judge-guide.md`, a 1:09 narrated video, a shot-by-shot `docs/demo-script.md`, a deploy runbook with costs and failure modes, and a dated evidence log in `ROADMAP.md` |

## Measured numbers

| What | Number | Where |
|------|--------|-------|
| Board `Publish`, simulated | 4,442,361 gas under a 20,000,000 budget | `onyx-1`, 2026-12-05 |
| Board `Publish`, real transaction | 4,363,399 gas, 2,227 bytes, 222,700ugnot deposit | `onyx-1`, height 1643233 |
| Board `Publish`, simulated on mainnet | 4,442,991 gas under a 20,000,000 budget | `gnoland-1`, 2026-12-17 |
| Board `Publish`, mainnet transaction | 4,367,484 gas, 2,227 bytes, 222,700ugnot deposit, 322,700ugnot total | `gnoland-1`, height 2341770 |
| 64-function entry, simulated | 52,696,422 gas (1.8% of the 3,000,000,000 block limit) | local `gnodev` |
| 64-call report through `publish` | 58,153,386 gas, 64 rows rendered | local `gnodev`, height 7 |
| Realm deploy | 10,012,313 gas on testnet, 10,012,396 on mainnet | heights 1643001, 2338002 |
| Package deploy | about 8.5M gas, 7,149 bytes | testnet and mainnet |
| Lint savings `RB001` / `RB004` / `RB005` | 661,086 / 1,908,891 / 144,510 gas | `docs/lint-rules.md` |

Third-party workloads, each measured from source on a throwaway `gnodev` and reproducible with `./scripts/third-party-bench.sh`: TavernLedger 2,815,835 gas, TavernQuests 3,046,517, RealmProof 2,093,605.

Two facts matter for anyone comparing gas. Gas moves with the signing key (three keys measured 1,678,077, 1,678,153 and 1,678,153 on the same state), so the tool compares same-key runs only and has no percentage tolerance. And the realm version is part of the measured state: adding a function raised `Increment` from 1,678,077 to 1,687,216 with identical code.

## Try it

Requirements: Go 1.25.9, Gno v1.9.0 (`gno`, `gnokey`, `gnodev`), `curl`. CI tests v1.9.0, which is the release mainnet runs; v1.8.1 also built and deployed the same code. If `gno test` reports a missing standard library, set `GNOROOT` to a source checkout of the same version:

```sh
git clone --depth 1 --branch v1.9.0 https://github.com/gnolang/gno "$HOME/.gno/src"
export GNOROOT=$HOME/.gno/src
```

Then, from a clean checkout:

```sh
git clone https://github.com/Tollcraft/RealmBudget
cd RealmBudget
./scripts/check-env.sh
go build ./... && go vet ./... && go test ./...
gno test ./...
./scripts/local-check.sh
```

`local-check.sh` starts a throwaway `gnodev`, creates a temporary key, deploys both packages, and runs `check` against the board's own `Publish`. It exits 0 without touching a public network.

Measure and publish on mainnet:

```sh
go build -o /tmp/realmbudget ./cmd/realmbudget
/tmp/realmbudget measure --config mainnet.toml --format json --output report.json --insecure-password-stdin
/tmp/realmbudget publish --config mainnet.toml --report report.json --insecure-password-stdin
```

`measure` is the read-only recorder: it refuses any config with a `send` amount or a `setup` call, so measuring never broadcasts a transaction or moves coins. `check` is the gate and runs setup calls.

## How it works

1. **Measure.** Each scenario call runs under `gnokey maketx call -simulate only`. The tool parses `GAS USED`, `STORAGE DELTA` and `STORAGE FEE`. A call the realm refuses is recorded as `failed` with the returned text; a panic keeps the gas it still used.
2. **Compare.** A call over its budget is `over`, a call with no budget is `unbudgeted` and fails, a call within budget is `pass`. The report is canonical JSON with a SHA-256 hash over its content.
3. **Publish.** `publish` sends the per-function numbers and that hash to `budgetboard`, validated locally with the same limits the realm enforces. The realm stores one row per `(realm, publisher)`: no history, no ranking, no admin. `Source` and `ToolVersion` are capped at 32 bytes of `[A-Za-z0-9._-]`.

The board is a public store of claims keyed by publisher address. Anyone can submit a row; the publisher column names who claimed it, and our row comes from the deployer key `g12z38247...zxa2`.

## Deploy

`scripts/deploy.sh` stages both Gno directories in a temporary tree, drops test files, rewrites module paths into the deployer namespace, and sends one `addpkg` per directory. Re-running skips paths that already exist, because public packages are immutable.

```sh
./scripts/deploy.sh --chain-id onyx-1 --remote https://rpc.onyx.testnets.gno.land:443 --key mykey
```

For mainnet, `scripts/mainnet-preflight.sh --key mykey --deploy` checks the chain id, the running release, the GNOT balance and whether each path is absent, parked or live before it spends anything. After the deploy it reports a parked realm as a wait, not a failure. Costs, funding routes and the full step list are in `docs/mainnet-runbook.md`.

The passphrase never touches disk: the script prompts once per deploy, pipes the answer to `gnokey`, and keeps it out of the command line.

## Limits

- The board keeps the latest row per realm and publisher. It is not a history and not a ranking.
- A row is a claim by its publisher; the realm cannot verify the hash against a report it never sees.
- `--simulate only` returns no storage fee for some calls, and gas moves with the signing key, so comparisons stay same-key.
- The scaling probe (O(n) against O(log n)) is a P2 stub and does not affect any number above.
- Not yet done: a second publish from a different machine, and a set of third-party teams using the board.
- The mainnet deployment (2026-12-17) and the testnet deployment (2026-12-05) were built before the 2026-12-17 label cap in `costreport.Validate` and before the per-realm detail index in `budgetboard`. Public Gno packages are immutable, so the repo, the tests and the package source carry the cap, while the deployed bytes still accept any `Source` and `ToolVersion`, and their detail page still scans every row. A redeploy at a new path would carry both changes.

## Repository map

```
cmd/realmbudget/       CLI: init, lint, measure, check, publish, version
internal/config/       strict TOML config and validation
internal/exec/         process runner and fake runner
internal/measure/      gnokey measurement and receipt parser
internal/report/       canonical report, hash, text/JSON/Markdown
internal/lint/         rule engine and three measured rules
internal/publish/      board publishing to the chain
gno/p/costreport/      on-chain wire format and validation
gno/r/budgetboard/     on-chain board
scripts/               deploy, preflight, demo, local-check, third-party-bench, mainnet-showcase
examples/mainnet/      configs for the live mainnet showcase rows
site/                  landing page, logo, demo video
docs/                  judge guide, runbook, assumptions, demo script, lint rules
```

## Docs

- `docs/judge-guide.md`: two-minute path, evidence table, honest limits.
- `docs/demo-script.md`: the 1:09 walkthrough shot by shot with the exact commands.
- `docs/lint-rules.md`: each rule and the gas it saves.
- `docs/assumptions.md`: every Gno fact checked by running it.
- `docs/mainnet-runbook.md`: mainnet facts, costs, deploy and publish steps.
- `docs/submission-pack.md`: form answers and submission checklist.
- `ARCHITECTURE.md` and `ARCHITECTURE_ESSENTIALS.md`: contracts, decisions, error handling.
- `ROADMAP.md`: every task, its evidence, and a dated progress log.

## Credits and license

Go standard library, `github.com/pelletier/go-toml/v2`, the Gno toolchain and the Gno documentation. No other code was copied. Apache License 2.0, see `LICENSE`.
