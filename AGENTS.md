# AGENTS.md: RealmBudget

Instructions for any coding agent working in this repository.

> **ROADMAP RULE (mandatory, no exceptions):** every contribution you make must update `ROADMAP.md` in the same commit or pull request. Tick the tasks you finished, add any new work you discovered, recompute the progress numbers, and append a line to the progress log. If you did not touch `ROADMAP.md`, your task is not done. This applies to code, docs, scripts, and tests alike.

## What this project is

RealmBudget measures gas per call for Gno realms, enforces budgets, lints `.gno` source, and publishes results to an on-chain board. It is an entry for the Gnome Tavern hackathon (closes 2026-12-18 01:00 UTC). The product is a Go CLI plus a Gno package and realm.

## Read in this order

1. `ARCHITECTURE_ESSENTIALS.md` (always)
2. `ROADMAP.md` (find the task you are doing, check its dependencies)
3. `PRD.md` (only if scope is unclear)
4. `ARCHITECTURE.md` (only the section you need)
5. `project_structure.md` (before creating files)

## Working rules

- Pick a task from `ROADMAP.md`. Do not start unlisted work; if you find some, add it to the roadmap first.
- Work in small commits, one logical change each. This repo is judged partly on authenticity, and "mass generated" entries are disqualified. Write code with purpose, credit any third-party code, never paste code from other entries.
- Do not invent Gno APIs, flags, or import paths. Check `https://docs.gno.land`, run the command, then record the result in `docs/assumptions.md`. If you cannot verify something, mark it `[Unverified]` in the code comment and the docs, and tell the human.
- Do not expand scope. The minimum winning slice in `PRD.md` section 8 comes first. P1 and P2 tasks wait.
- No new dependency without a row in the decision log (`ARCHITECTURE.md` section 12) and a roadmap note.
- Never commit keys, mnemonics, passphrases, or `.env` files. The CLI never handles secrets; `gnokey` does.
- Never name a package, repo, project, or branding with the `Gno` prefix or anything implying an official link.

## Commands

Go 1.23.4 and the Gno toolchain v1.8.1 are installed; roadmap task 0.2 confirms the commands below. Tests that use the Gno VM need Go 1.25.9, so `go.mod` carries that version and Go downloads the toolchain automatically. `scripts/check-env.sh` prints the versions.

The precompiled Gno binaries bake in the build machine's `GNOROOT`, so `gno fmt` and `gno test` fail with `unable to load .../gnovm/stdlibs` unless `GNOROOT` points at a source checkout of the same version:

```
git clone --depth 1 --branch v1.8.1 https://github.com/gnolang/gno.git ~/.gno/src
export GNOROOT=$HOME/.gno/src
```

Other findings: `gno fmt .` prints the formatted source and needs `-w` to write it, `gnodev` has no version flag, and a `gnomod.toml` module path cannot contain `<` or `>`. Details in `docs/assumptions.md`.

```
# toolchain (install: curl -fsSL https://raw.githubusercontent.com/gnolang/gno/master/misc/install.sh | sh)
gno version && gnokey version && gnodev --help
gno mod init gno.land/r/<name>/<realm>   # writes gnomod.toml
gno fmt ./... && gno lint ./... && gno test ./...
gnodev .                                  # local chain, gnoweb on http://localhost:8888

# measure a call without executing it
gnokey maketx call -pkgpath <path> -func <Func> -gas-fee 2000ugnot -gas-wanted 2000000 \
  -chainid dev -remote http://localhost:26657 -simulate only <key>

# project (Go)
go build ./... && go vet ./... && go test ./...

# project scripts (to be written)
./scripts/check-env.sh
./scripts/demo.sh
./scripts/deploy.sh
```

The installer supports Linux and macOS. On Windows, use WSL.

## Code conventions

**Go**
- Standard library first. Wrap errors with context. No panics outside `main`.
- No global mutable state. Inject exec runner and clock.
- Table-driven tests; golden files for lint and reports.
- Anything that spawns a process goes through `internal/exec`.
- Output: human messages to stderr, requested format to stdout.

**Gno**
- Every loop bounded by a validated limit. Validate all inputs in `costreport` before storing.
- Escape every user-supplied string in `Render`.
- Prefer `avl.Tree` for stored collections [import path Unverified].
- Test malformed and hostile inputs, not just happy paths.

**Lint rules**
- One file per rule. Pass and fail fixtures. A measured gas difference recorded in `docs/lint-rules.md`. No measurement, no rule.

## Definition of done

A task is done only when all of these hold:
1. Behaviour matches the acceptance criteria in `PRD.md` or the roadmap task.
2. Tests exist and pass (`go test ./...`, and `gno test` for Gno code).
3. `docs/assumptions.md` updated if you learned something about the toolchain.
4. `ARCHITECTURE_ESSENTIALS.md` and the decision log updated if a decision changed.
5. `project_structure.md` updated if the layout changed.
6. **`ROADMAP.md` updated** (tasks, progress numbers, log line).
7. The commit message or PR description answers the three hard questions below.

## Hard questions: answer them on every non-trivial change

1. **What would break?** Name the failure you think is most likely, and say how you checked it.
2. **What edge cases are we missing?** List at least two you considered, and which are covered by tests.
3. **What is overengineered?** Say what you could delete from your own change and still meet the acceptance criteria. If the answer is "something", delete it.

## Writing style for docs and messages

No em dashes. Avoid rule-of-three listing patterns; write naturally. State confidence plainly and say "I don't know" when you don't.

## When blocked

If a decision gate fails (see `ROADMAP.md` gates) or an assumption turns out wrong, stop, write it in `ROADMAP.md` under open decisions, and ask the human. Do not quietly work around it.
