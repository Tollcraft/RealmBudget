# Project Structure: RealmBudget

> **ROADMAP RULE (mandatory):** every contribution updates `ROADMAP.md` in the same commit or PR (tick tasks, add discovered work, update progress numbers, add a log line). If you add, move, or delete a directory, update this file too.

## Layout

```
realmbudget/
├── README.md                    Quickstart, install, demo link (written in Phase 3)
├── PRD.md                       What and for whom
├── ARCHITECTURE.md              Full design, data models, decision log
├── ARCHITECTURE_ESSENTIALS.md   Outline of critical decisions (read first)
├── AGENTS.md                    Instructions for coding agents
├── CLAUDE.md                    Claude-specific additions, imports AGENTS.md
├── ROADMAP.md                   All remaining work; updated on every contribution
├── project_structure.md         This file
├── LICENSE                      MIT
├── go.mod / go.sum
├── gnowork.toml                 Workspace marker so local Gno modules resolve imports
├── mainnet.toml                 Config for measuring and publishing the mainnet board
│
├── cmd/
│   └── realmbudget/
│       └── main.go              Flag parsing and dispatch only
│
├── internal/
│   ├── config/                  TOML load, validation, typed errors
│   ├── exec/                    External command runner (injectable, timeouts)
│   ├── measure/                 Source interface and the one real implementation
│   ├── check/                   Compares measurements with budgets and assigns statuses
│   ├── lint/
│   │   ├── engine.go            Walks files, runs rules, sorts findings
│   │   └── rules/               One file per rule: rb001.go ... rb006.go
│   ├── report/                  Model, canonical JSON, hash, Markdown
│   └── publish/                 Builds and runs the gnokey call for Publish
│
├── gno/
│   ├── p/
│   │   └── costreport/          gnomod.toml, costreport.gno, costreport_test.gno
│   └── r/
│       └── budgetboard/         gnomod.toml, budgetboard.gno, render.gno, *_test.gno
│
├── examples/
│   ├── sample-realm-bad/        Realm with deliberate cost problems
│   ├── sample-realm-good/       Same realm, fixed
│   ├── realmbudget.toml         Working config for the sample
│   ├── ci.yml                   Sample GitHub Actions workflow
│   ├── third-party/             Configs for TavernLedger, TavernQuests, RealmProof
│   └── mainnet/                 Configs for the live mainnet showcase rows
│
├── testdata/
│   ├── lint/                    pass/ and fail/ fixtures per rule, plus golden output
│   ├── gnokey/                  Recorded tool output used by measure tests
│   ├── live-realm/              Realm the opt-in live test starts gnodev on
│   └── reports/                 Golden reports
│
├── scripts/
│   ├── deploy.sh                From empty chain to deployed package and realm
│   ├── mainnet-showcase.sh      Measures and publishes the seven showcase rows
│   ├── demo.sh                  End-to-end run used for the demo video
│   ├── measure-cap.sh           Measures Publish at 1 to 64 functions (2.7)
│   └── check-env.sh             Prints toolchain versions, fails if missing
│
├── docs/
│   ├── assumptions.md           Every assumption: command run, output, status
│   ├── spike-measurement.md     Result of spike S1 and decision D1
│   ├── lint-rules.md            Each rule with measured gas difference
│   └── demo-script.md           Shot list and narration for the video
│
└── .github/
    └── workflows/ci.yml         vet, go test, gno test
```

## Placement rules

- New CLI behaviour goes in `internal/<area>`; `cmd/` stays thin.
- `internal/samplevm` loads the sample realms into the Gno VM for Go tests; it is the only place that imports `gnovm` packages, and the Gno module is a test dependency (D14).
- Anything that spawns a process goes through `internal/exec`, nowhere else.
- One lint rule per file in `internal/lint/rules/`, with fixtures in `testdata/lint/<rule>/pass` and `fail`.
- Gno code lives only under `gno/`. Gno module paths use the local namespace `gno.land/p/realmbudget/...` and `gno.land/r/realmbudget/...`. The root `gnowork.toml` makes `gno test ./...` resolve the realm's import of `costreport` locally; `scripts/deploy.sh` rewrites both paths to the deployer namespace at deploy time. A literal `<DEPLOYER_ADDR>` placeholder is rejected by the toolchain.
- Test fixtures are recorded from real tool output, not typed by hand. Note the tool version in the fixture header.
- `testdata/live-realm` must stay at the realm version the fixtures were recorded from. Adding a function to it changes measured gas, so re-record `testdata/gnokey` in the same change.
- Docs about what we learned go in `docs/`, not in code comments.
- Do not create new top-level directories without updating this file and the roadmap.

## Hard questions for this layout

- **What would break?** Recorded fixtures go stale when the toolchain updates; `check-env.sh` prints versions so a mismatch is visible. The 2026-12-06 review found the worse case: the quickstart and CI could pass without running `check` or `gno test`. `scripts/local-check.sh` now runs the whole path from a clean clone.
- **What edge cases are missing?** Windows path separators in `scripts/` (still untested, the scripts are bash-only); a busy default port (`local-check.sh` and `measure-cap.sh` refuse it and take `REALMBUDGET_PORT`). The Gno workspace resolution is settled: `gno test ./...` from the root passes (ROADMAP 2.1).
- **What is overengineered?** Six rule files and two sample realms are a lot for 14 days. Cut order: `rb006.go`, `examples/ci.yml`, `docs/demo-script.md` (keep the video, drop the written script). The review added no file beyond `scripts/local-check.sh`, which replaced the manual quickstart commands.
