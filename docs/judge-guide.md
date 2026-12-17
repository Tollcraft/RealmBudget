# Judge guide

What to look at first, and where each claim can be checked. Two minutes without
installing anything, then five minutes with the toolchain.

## Links

| What | Where |
|------|-------|
| Live board on mainnet `gnoland-1` | https://gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard |
| Mainnet package `costreport` | https://gno.land/p/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/costreport |
| Testnet board `onyx-1` | https://onyx.testnets.gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard |
| Code | https://github.com/Tollcraft/RealmBudget |
| Demo, 1:09, narrated | https://tollcraft.github.io/RealmBudget/assets/realmbudget-demo.mp4 |
| Landing page | https://tollcraft.github.io/RealmBudget/ |

Mainnet is live since 2026-12-17. The package landed at height 2337998 and the
realm at 2338002. The board now holds six rows from the 2026-12-17 showcase
run, all published from the deployer key `mykey`: the board's own `Publish`
(height 2343959, `sha256:aa135a6e...`), `gov/dao` `Render` (2343962,
`sha256:262ae6f0...`), Six Bells `Render` (2343963, `sha256:a5d5f24c...`),
`demo/profile` `SetStringField` (2343966, `sha256:b153637d...`), TavernLedger
`Register` (2343969, `sha256:76a9a218...`) and RealmProof `RegisterEvidence`
(2343975, `sha256:a2c1e8f0...`). The two required mainnet lines sit at the top
of the DoraHacks Details field.

## Two minutes, no install

1. Open the mainnet board. It lists six rows: the board's own `Publish`
   (height 2343959, `sha256:aa135a6e...`), `gov/dao` `Render` (2343962,
   `sha256:262ae6f0...`), Six Bells `Render` (2343963, `sha256:a5d5f24c...`),
   `demo/profile` `SetStringField` (2343966, `sha256:b153637d...`),
   TavernLedger `Register` (2343969, `sha256:76a9a218...`) and RealmProof
   `RegisterEvidence` (2343975, `sha256:a2c1e8f0...`). The full report stays
   off chain. The testnet board still lists its own row, `sha256:0943cbd3...`
   from height 1643233.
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
| Mainnet package deploy | 8,291,997 gas, height 2337998 | `gnoland-1`, 2026-12-17 |
| Mainnet realm deploy | 10,012,396 gas, height 2338002 | `gnoland-1`, 2026-12-17 |
| Board `Publish`, simulated | 4,442,361 gas | `onyx-1`, 2026-12-05 |
| Board `Publish`, transaction | 4,363,399 gas, height 1643233 | `onyx-1`, 2026-12-05 |
| Board `Publish`, simulated | 4,442,991 gas | `gnoland-1`, 2026-12-17 |
| Board `Publish`, transaction | 4,367,484 gas, 2,227 bytes, 322,700ugnot, height 2341770 | `gnoland-1`, 2026-12-17 |
| Showcase `Publish`, transaction | 4,373,167 gas, height 2343959, `sha256:aa135a6e...` | `gnoland-1`, 2026-12-17 |
| Showcase `gov/dao` `Render`, transaction | 4,363,794 gas, height 2343962, `sha256:262ae6f0...` | `gnoland-1`, 2026-12-17 |
| Showcase Six Bells `Render`, transaction | 4,380,117 gas, height 2343963, `sha256:a5d5f24c...` | `gnoland-1`, 2026-12-17 |
| Showcase `demo/profile` `SetStringField`, transaction | 4,525,723 gas, height 2343966, `sha256:b153637d...` | `gnoland-1`, 2026-12-17 |
| Showcase TavernLedger `Register`, transaction | 4,395,169 gas, height 2343969, `sha256:76a9a218...` | `gnoland-1`, 2026-12-17 |
| Showcase RealmProof `RegisterEvidence`, transaction | 4,578,696 gas, height 2343975, `sha256:a2c1e8f0...` | `gnoland-1`, 2026-12-17 |
| Board `Publish`, 64 functions | 52,696,422 gas, 1.8% of a block | local `gnodev`, 2026-12-06 |
| Lint RB001, fix | saves 661,086 gas | `docs/lint-rules.md` |
| Lint RB004, fix | saves 1,908,891 gas | `docs/lint-rules.md` |
| Lint RB005, fix | saves 144,510 gas | `docs/lint-rules.md` |
| TavernLedger `Register` | 2,815,835 gas | local `gnodev`, reproduced 2026-12-12 |
| TavernQuests `PostQuest` | 3,046,517 gas | local `gnodev`, reproduced 2026-12-12 |
| RealmProof `RegisterEvidence` | 2,093,605 gas | local `gnodev`, reproduced 2026-12-12 |
| Go tests | all pass | `go test ./...` on 2026-12-12 |
| CI | green on Gno v1.9.0 | GitHub Actions on `6e98dde`, 2026-12-17 |

## What is real, and what is not

Real: the CLI, the package and realm on testnet `onyx-1` and mainnet
`gnoland-1`, publish transactions on both chains, three lint rules with measured
savings, a canonical report with a hash, tests, CI, and a reproducible local
demo.

Not done yet: the scaling probe, which is a P2 stub that no claim here depends
on. The deployed realm bytes predate the label cap and the per-realm index in
the repo; `README.md` Limits explains that gap.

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
