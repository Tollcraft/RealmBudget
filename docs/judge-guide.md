# Judge guide

What to look at first, and where each claim can be checked. Two minutes without
installing anything, then five minutes with the toolchain.

## Links

| What | Where |
|------|-------|
| Live board on testnet `onyx-1` | https://onyx.testnets.gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard |
| Package on chain | https://onyx.testnets.gno.land/p/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/costreport |
| Code | https://github.com/Tollcraft/RealmBudget |
| Demo, 1:09, narrated | https://tollcraft.github.io/RealmBudget/assets/realmbudget-demo.mp4 |
| Landing page | https://tollcraft.github.io/RealmBudget/ |
| Mainnet | deployment pending, see `docs/mainnet-runbook.md` |

The submission needs a mainnet deployment and a mainnet link at the top of the
Details field. That row is open in `ROADMAP.md` as 4.5 to 4.7, and the runbook
and `scripts/mainnet-preflight.sh` are ready for the moment the key is funded.

## Two minutes, no install

1. Open the board. It lists one row: the board's own `Publish`, measured on
   `onyx-1`, with `sha256:0943cbd3...`. The full report stays off chain.
2. Open the package. It holds `ParseFuncs`, `Validate` and `Escape`, the wire
   format the CLI writes and the realm checks.
3. Open the demo. It shows the loop: lint catches a costly `Render`, the fix is
   measured, `check` runs against the deployed board, `publish` lands a row.
4. Open `ROADMAP.md`. Every task has evidence and a date, and the open rows are
   named as open.

## Five minutes, with Go and the Gno toolchain

```sh
git clone https://github.com/Tollcraft/RealmBudget
cd RealmBudget
./scripts/check-env.sh
go build ./... && go vet ./... && go test ./...
./scripts/demo.sh
```

`demo.sh` starts a throwaway `gnodev`, deploys both packages, measures the
board's own `Publish` and runs `check`. It exits 0 and needs no public network.

To see the tool read the live chain, with no funds:

```sh
./scripts/mainnet-preflight.sh --address g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2 --min-gnot 0
```

It prints the chain id, the running release from `UPGRADES.md`, the balance and
whether each deploy path is absent, parked or live.

## Evidence

| Claim | Number | Where it was checked |
|-------|--------|----------------------|
| Package deploy | 9,026,529 gas, 7,149 bytes | local `gnodev`, 2026-12-12, `scripts/demo.sh` |
| Realm deploy | 11,696,421 gas, 8,777 bytes | local `gnodev`, 2026-12-12 |
| Board `Publish`, simulated | 4,442,361 gas | `onyx-1`, 2026-12-05 |
| Board `Publish`, transaction | 4,363,399 gas, height 1643233 | `onyx-1`, 2026-12-05 |
| Board `Publish`, 64 functions | 52,696,422 gas, 1.8% of a block | local `gnodev`, 2026-12-06 |
| Lint RB001, fix | saves 661,086 gas | `docs/lint-rules.md` |
| Lint RB004, fix | saves 1,908,891 gas | `docs/lint-rules.md` |
| Lint RB005, fix | saves 144,510 gas | `docs/lint-rules.md` |
| TavernLedger `Register` | 2,815,835 gas | local `gnodev`, reproduced 2026-12-12 |
| TavernQuests `PostQuest` | 3,046,517 gas | local `gnodev`, reproduced 2026-12-12 |
| RealmProof `RegisterEvidence` | 2,093,605 gas | local `gnodev`, reproduced 2026-12-12 |
| Go tests | all pass | `go test ./...` on 2026-12-12 |
| CI | green | GitHub Actions on `47a52b4` |

## What is real, and what is not

Real: the CLI, the package and realm on `onyx-1`, a publish transaction, three
lint rules with measured savings, a canonical report with a hash, tests, CI,
and a reproducible local demo.

Not done yet: the mainnet deployment, and the scaling probe, which is a P2 stub
that no claim here depends on.

The lint rules ship only when their fix measures faster. Two proposed rules,
RB002 and RB003, were deleted because their fixes measured slower. That
decision is in `ARCHITECTURE.md` as D8.

## Where the score comes from

| Criterion | Weight | What to look at |
|-----------|--------|-----------------|
| Technical quality | 40% | the two Gno packages, `internal/`, the tests, `docs/assumptions.md` with every Gno fact checked by running it |
| User appeal | 20% | the board, the `check` exit codes for CI, `examples/ci.yml` |
| Creativity | 20% | gas budgets per call plus a hash on chain, a cost tool rather than another app |
| Docs and demo | 20% | `README.md`, this page, the 1:09 demo, the landing page |

## Honest limits

- The board is the latest row per realm and publisher. It keeps no history and
  has no admin.
- Simulated gas depends on the signing key, so the live test repeats a call
  with one key and requires an exact match. The 76 gas line item is not
  identified.
- Measurement covers crossing calls. A call that does not cross cannot be
  measured with `gnokey`.
- The tool needs `gnokey`, so it never handles a passphrase or a key itself.
