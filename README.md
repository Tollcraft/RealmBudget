# RealmBudget

RealmBudget is a cost-regression toolkit for Gno realms. It measures what each
call costs in gas and storage, compares the numbers with a budget, lints the
source, and publishes a per-function summary to an on-chain board.

Built for the [Gnome Tavern hackathon](https://dorahacks.io/hackathon/gnome-tavern/detail)
on Gno.land. The project name has no official connection to Gno.land.

Judging this entry? `docs/judge-guide.md` is the two-minute path: the links, the
numbers, and what is real today.

## What it does

A Gno realm's gas depends on its stored state and its arguments, so a change
that looks harmless can raise costs for every caller. RealmBudget makes that
change visible before it ships. A scenario file names realm calls with arguments,
setup steps and a gas budget. The tool records the cost of each call, fails when
a call goes over its budget, and keeps a reference number for a pull request.
Lint rules add a second layer for common mistakes that are cheap to detect.

The published summary is per function, plus a hash of the full report. The full
report stays in the author's repository; the hash lets anyone check the numbers
without paying chain storage for them.

## Live

- Testnet `onyx-1`, deployed 2026-12-05: board https://onyx.testnets.gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard and package https://onyx.testnets.gno.land/p/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/costreport
- Mainnet `gnoland-1`: not deployed yet. The steps and the cost estimate are in `docs/mainnet-runbook.md`, and the link belongs at the top of the submission Details field.
- Demo video, 1:09, narrated: https://tollcraft.github.io/RealmBudget/assets/realmbudget-demo.mp4
- Landing page: https://tollcraft.github.io/RealmBudget/
- Code: https://github.com/Tollcraft/RealmBudget

## Status

This is a work in progress, and the README says exactly where it stands.

Working today:

- `internal/config`: strict TOML loading with typed field errors, duplicate
  detection, setup ordering and realm limits.
- `init`: writes a starter `realmbudget.toml` that loads and validates
  unchanged, and refuses to overwrite a file that already exists.
- `--format json` on every command, for CI consumers; `check` also prints
  Markdown.
- `internal/exec`: a real OS runner with timeouts, separate stdout, stderr and
  exit code, stdin, environment, and a fake runner for tests.
- `internal/measure`: `gnokey maketx call -simulate only` measurement, receipt
  parsing, a recorded fixture set, setup calls as real transactions, and a
  `failed` result for a panicking call.
- An opt-in live test that starts its own `gnodev` on the vendored realm in a
  temporary key home and passes from a clean checkout.
- `scripts/deploy.sh`: one idempotent command deploys `costreport` then
  `budgetboard` to a chain. It has been run end to end against a local
  `gnodev` and on the `onyx-1` testnet on 2026-12-05.
- `internal/publish` and the `publish` command: a check report becomes one
  `gnokey maketx call` to `budgetboard`, validated locally with the same
  limits the realm enforces.
- The live board has one entry, published on 2026-12-05 from the same key:
  the board's own `Publish` simulated at 4,442,361 gas and the publish
  transaction used 4,363,399 gas at height 1643233.
- `scripts/measure-cap.sh`: starts a throwaway `gnodev`, deploys both
  packages and measures the board's own `Publish` at 1, 8, 16, 32, 48 and
  64 functions. A full entry costs 52,696,422 gas, 1.8% of the 3,000,000,000
  a block allows, so the 64 function entry cap stands and `publish` sends an
  80,000,000 gas limit instead of 5,000,000. Publishing a 64 call report
  through the command used 58,153,386 gas at height 7 and the board rendered
  all 64 rows.
- `measure` runs the configured calls and prints the report as text, JSON or
  Markdown. `--output` writes the same JSON that `publish` reads. It records,
  it does not gate; `check` is the gate.
- `examples/third-party/` and `scripts/third-party-bench.sh`: three other
  builders' realms measured from source on a throwaway `gnodev`, each with a
  budget from the recorded gas and a printout of the publish command.
- `scripts/demo.sh` runs the story behind the video with no public network: the
  env check, the test suite, a lint finding on the bad sample, then a local
  deploy and a passing `check`. It exits 0 on a clean machine.
- `measure` records a call the realm refused as `failed` with the returned
  text, so `check` exits 1 instead of passing it.

Measured on 2026-12-12 with `scripts/demo.sh` on a local `gnodev`: the package
`costreport` deployed at 9,026,529 gas and the realm `budgetboard` at
11,696,421 gas, `measure` read the board's own `Publish` at 4,442,330 gas under
a 20,000,000 budget, and `check` passed with the same number.

Not working yet:

- The scaling probe (O(n) against O(log n) detection) is a stub. It is a P2
  item and it does not affect the numbers above.
- No mainnet deployment yet.

Live on `onyx-1` since 2026-12-05, deployed from the owner's machine:

- package: https://onyx.testnets.gno.land/p/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/costreport
- realm: https://onyx.testnets.gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard

The realm deploy used 10,012,313 gas at height 1643001; the package was
already live and skipped. Later that day the board took its first entry:
`check` measured the board's own `Publish` at 4,442,361 gas under a
20,000,000 gas budget, and `publish` used 4,363,399 gas at height 1643233.
A render query over RPC lists one row (source `testnet`, one function,
`sha256:0943cbd3...`); the gnoweb page still showed 0 entries right after the
publish and showed the row when re-checked on 2026-12-06 (A24).

## Install

```sh
go install github.com/Tollcraft/RealmBudget/cmd/realmbudget@v0.1.0
realmbudget version
```

Go 1.25.9 or newer. The binary never handles keys; `gnokey` signs.

## Quick start

Requirements: Go 1.25.9 (the `go` directive in `go.mod`), Gno v1.8.1
(`gno`, `gnokey`, `gnodev`), and `curl`. If `gno test` reports a missing
standard library, point `GNOROOT` at a source checkout of the same version:

```sh
git clone --depth 1 --branch v1.8.1 https://github.com/gnolang/gno "$HOME/.gno/src"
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

`local-check.sh` is the end-to-end path. It starts a throwaway `gnodev` on a
temporary key home, creates a temporary key, deploys both packages, and runs
`check` against the board's own `Publish`. It prints one passing call and
exits 0, without touching a public network. Set `REALMBUDGET_PORT` if 26790
is busy.

A local chain and gnoweb:

```sh
gnodev .                                  # local chain, gnoweb on :8888
```

`realmbudget init` writes a starter `realmbudget.toml` in a project that has
none; edit its placeholder realm path, node and first call, then run `measure`
to record the numbers or `check` to record them and fail on a budget or lint
finding. `measure` also writes the report that `publish` reads:

```sh
realmbudget measure --config realmbudget.toml --format json --output report.json
realmbudget publish --config realmbudget.toml --report report.json
```

Three worked examples under `examples/third-party/` measure another builder's
realm from source, with a budget taken from the recorded number:
`./scripts/third-party-bench.sh tavernledger` clones, starts a throwaway
`gnodev`, measures and writes the report plus a publish config. The same works
for `tavernquests` and `realmproof`.

`scripts/demo.sh` runs the whole local story in one command: the env check, the
test suite, a lint finding on the bad sample, and the local deploy plus
`measure` and `check` through `scripts/local-check.sh`.

The opt-in live check used while building the tool:

```sh
REALMBUDGET_LIVE=1 go test ./internal/measure/ -run TestLiveMeasureMatchesFixture -v
```

It starts a temporary `gnodev`, a free RPC port, a temporary key home, a
generated key, and stops the node afterwards. It takes about 3 seconds. When
`gnodev` or `gnokey` is missing, it skips.

## Deploy

`scripts/deploy.sh` is the only deploy step. One command deploys
`costreport` first, then `budgetboard`:

```sh
./scripts/deploy.sh --chain-id onyx-1 \
  --remote https://rpc.onyx.testnets.gno.land:443 --key mykey
```

It resolves the deployer address from the signing key (`--deployer` overrides
the lookup), stages both Gno directories in a temporary tree, drops the test
files, rewrites `gno.land/p/realmbudget/` and `gno.land/r/realmbudget/` to
`gno.land/p/<deployer>/` and `gno.land/r/<deployer>/`, and sends one
`addpkg` per directory. The repository keeps its local paths so `gno test`
still resolves the import. On success it prints the package path, the realm
path and the board link, and checks the board with a render query.

For mainnet, `scripts/mainnet-preflight.sh --key mykey --deploy` is the one
command: it checks the GNOT balance, the chain version from `UPGRADES.md` and
whether the deploy paths are absent, parked or live, then deploys and waits for
the approvals oracle to enable the package. Run it without `--deploy` to see the
checks only.

Running it again is safe: a path that is already live is reported and skipped
("package already exists"), so a run that stopped halfway can be finished.
Public packages are immutable on chain, so a changed package needs a new path;
the script never pretends to update one.

On 2026-12-05 the realm deploy landed on `onyx-1` with 10,012,313 gas at
height 1643001; the package was already live and skipped. The render check
in that run raced the node and failed right after the deploy, while gnoweb
already served the board (A22), so the script now retries the query for up to
45 seconds.

The whole publish loop has been proven on a local `gnodev`, not only the
deploy: `check` measured the board's own `Publish` at 4,383,448 gas,
`publish` returned `ok`, and the board listed the entry with the report hash.

The passphrase never touches the disk: the script prompts for it once per
deploy and pipes the answer to `gnokey`, which is why the prompt is visible
even though the deploy output is captured. For a script or CI run,
`--passphrase-file <path>` gives `gnokey` one passphrase per deploy on stdin,
and the script never opens the file.

## How it works

1. **Measure.** Each scenario call runs with `gnokey maketx call -simulate only`
   against a local `gnodev` or the testnet. The tool parses `GAS USED`,
   `STORAGE DELTA` and `STORAGE FEE` from the printed receipt. A call that
   panics is recorded as `failed` with the gas it still used.
2. **Compare.** Each call has an optional gas budget. A call over it is `over`; a
   call with no budget is `unbudgeted` and fails the check. The report is
   canonical JSON with a `sha256` hash over its content.
3. **Lint and publish.** Lint rules run on the source, and the summary goes to
   `budgetboard` with a short wire format. The board keeps the latest entry per
   realm and publisher, with no history and no admin.

The measurement contract and its limits are in `ARCHITECTURE.md` and
`ARCHITECTURE_ESSENTIALS.md`. Decisions made with evidence are in the decision
log there; every Gno fact that was run is in `docs/assumptions.md`.

## What the numbers look like

Recorded on a local `gnodev` with the counter realm in `testdata/live-realm`:

| Call | Gas | Storage | Status |
|------|-----|---------|--------|
| `Increment`, no arguments | 1,678,077 or 1,678,153 | 10 bytes, 1000ugnot | pass |
| `Add(5)` | 1,687,932 | 10 bytes, 1000ugnot | pass |
| `Increment` with `-send 10ugnot` | 1,967,213 | 0 bytes | failed |
| `costreport` deploy | about 8.49M | 7,149 bytes, 714,900ugnot | pass |
| `budgetboard` deploy | about 11.7M | 8,777 bytes, 877,700ugnot | pass |
| board `Publish`, simulated on `onyx-1` | 4,442,361 | not returned | pass under a 20,000,000 budget |
| board `Publish`, publish tx on `onyx-1` | 4,363,399 | 2,227 bytes, 222,700ugnot | pass, height 1643233 |
| board `Publish`, 16 functions, local `gnodev` | 15,644,829 | not returned | pass under a 20,000,000 budget |
| board `Publish`, 32 functions, local `gnodev` | 27,994,158 | not returned | over a 20,000,000 budget |
| board `Publish`, 64 functions, local `gnodev` | 52,696,422 | not returned | published as a raw transaction (52,696,232 gas) |
| board `Publish`, 64 call report through `publish`, local `gnodev` | 58,153,386 | not returned | pass, height 7, 64 rows rendered |

The two deploy rows are from the same local `gnodev`; the gas depends on the
signing key (D12), while the storage bytes and fee did not.

The testnet numbers so far are the realm deploy on `onyx-1` (10,012,313 gas
at height 1643001; the package was skipped) and the board's own `Publish`
(4,442,361 gas simulated, 4,363,399 gas as a transaction at height 1643233).
Everything else above is a local reference.

Two findings matter for anyone comparing gas:

- The realm version is part of the measured state. Adding a function to the
  realm raised `Increment` from 1678077 to 1687216, with the same stored count
  and unchanged code for `Increment`. Record the realm version with any number.
- The receipt includes ante-handler overhead, and part of it depends on the
  signing key. On one node and state, three keys measured 1678077, 1678153 and
  1678153, while repeats with one key matched. The tx-size charge is 10 gas
  per byte (calibrated with a memo: +10 per byte after the first), signature
  verification is a constant per key type in the source, and the exact 76 gas
  line item is not identified. A real transaction also moved a later
  measurement to about 1345k. The live check therefore repeats the call with
  the same key and state and requires an exact match, compares the storage
  delta and fee exactly, and fails above a 1,678,200 gas budget (the fixture
  gas plus the observed signer spread). The fixture gas is a reference, not a
  target, and there is no percentage tolerance (D12).

## Repository map

```
cmd/realmbudget/       CLI entrypoint (init, lint, measure, check, publish)
internal/config/       TOML config, validation
internal/exec/         process runner, fake runner for tests
internal/measure/      gnokey measurement, receipt parser, live test
internal/report/       canonical report, hash and output formats
internal/lint/         rule engine and three measured rules
internal/publish/      board publishing to the chain
gno/p/costreport/      on-chain wire format and validation
gno/r/budgetboard/     on-chain board
testdata/              recorded tool output, live realm, sample configs
examples/              sample scenarios and CI
docs/                  assumptions, spike results, lint rules
```

## Hackathon checklist

| Requirement | State |
|-------------|-------|
| Public repository | yes, Apache 2.0 |
| README | this file |
| Genuine Gno component | `gno/p/costreport` and `gno/r/budgetboard`, both live on `onyx-1` |
| Live testnet deployment with link | https://onyx.testnets.gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard |
| Live mainnet deployment with link | not yet: `docs/mainnet-runbook.md`; the link goes at the top of the Details field |
| Demo video | `site/assets/realmbudget-demo.mp4` (1:09, 1920x1080, 30 fps, narrated), the CLI walkthrough from `docs/demo-script.md`; played on the landing page and served at https://tollcraft.github.io/RealmBudget/assets/realmbudget-demo.mp4. A 28 s launch film is kept as a short cut |
| Short description | "A cost-regression tool for Gno realms: budget gas per call, catch regressions, publish the numbers to an on-chain board." |
| Submission text | BUIDL form answers and X post drafts in `docs/submission-pack.md` |
| Name without the "Gno" prefix | yes |

The testnet deployment, the first live publish and the demo video are done and
linked above. The remaining steps are: the mainnet deployment in
`docs/mainnet-runbook.md` with its link at the top of the Details field, the
video uploaded to YouTube or Loom if the form needs a player link, the X draft
posted, and the BUIDL form sent with `docs/submission-pack.md`. Until the form
is submitted, this README does not claim the checklist is complete.

## Demo plan

`docs/demo-script.md` has the shot list and the exact commands for the
three minute CLI walkthrough. That walkthrough is shipped as
`site/assets/realmbudget-demo.mp4` (1:09, 1920x1080, 30 fps, narrated): the
env check, the RB005 finding, the paged fix and its measured saving, the
`check` on the deployed board, the `publish` receipt, and the board row with
its hash. It replays the 2026-12-05 `onyx-1` session and shows those numbers.
The landing page plays this walkthrough, with the 28 second launch film
(`site/assets/realmbudget-launch.mp4`) kept as a short cut below it. The page
is `site/index.html`, published by `.github/workflows/pages.yml`.

## Docs

- `PRD.md`: problem, users, scope, the minimum winning slice.
- `ARCHITECTURE.md`: contracts, decisions, error handling, the fallback plan.
- `ARCHITECTURE_ESSENTIALS.md`: what a reviewer needs in five minutes.
- `ROADMAP.md`: tasks, evidence and progress; the source of truth for status.
- `docs/assumptions.md`: every Gno fact checked by running it.
- `docs/spike-measurement.md`: the spike that confirmed the measurement source.
- `docs/lint-rules.md`: lint rules and their evidence.
- `docs/third-party-measurement.md`: the first third-party realm attempt, and
  the load failure it hit.
- `docs/demo-script.md`: the three minute demo shot list with its commands.
- `docs/submission-pack.md`: BUIDL form answers, X post drafts and the
  submission checklist.
- `docs/judge-guide.md`: the two-minute path for a reviewer, the evidence table
  and the honest limits.
- `docs/mainnet-runbook.md`: chain facts, cost, funding routes and the deploy,
  publish and checklist steps for `gnoland-1`.

## Credits

Go standard library, `github.com/pelletier/go-toml/v2`, the Gno toolchain, and
the Gno documentation. No other code was copied. The work is the author's own,
written task by task with the evidence recorded in `ROADMAP.md`.

## License

Apache License 2.0. See `LICENSE`.
