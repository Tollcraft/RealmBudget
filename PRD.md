# PRD: RealmBudget

Version 0.1 | 2026-12-03 | Status: draft for hackathon build
Owner: Ademola (GitHub org: Tollcraft) | Repo: `Tollcraft/realmbudget`
Target event: Gnome Tavern hackathon (DoraHacks). Submissions close 2026-12-18 01:00 UTC, which is 02:00 WAT. Internal deadline: submit on 2026-12-16.

> **ROADMAP RULE (mandatory for everyone, human or agent):** every contribution must update `ROADMAP.md` in the same commit or pull request. Tick finished tasks, add any new work you discovered, adjust the progress numbers, and add a line to the progress log. A change without a matching roadmap update is not finished.

---

## 1. What we are building

RealmBudget is a cost-regression toolkit for Gno realms. It does four things:

1. Measures the gas each public function of a realm uses, under a repeatable scenario.
2. Compares that against budgets the author wrote down, and fails the build when a function goes over.
3. Lints `.gno` source for patterns that get expensive as state grows.
4. Publishes the result to an on-chain board (a Gno realm) so other people can see a realm's cost profile.

The name says what it is: budgets for realms. It deliberately has no "Gno" in it, because the hackathon bans names that use the Gno prefix or imply an official link.

## 2. Problem

Realm authors usually discover cost problems late: a transaction runs out of gas after state has grown, or a `Render` call becomes too slow to load. Nothing in the normal workflow catches a function that quietly doubled in cost between two commits.

This is the same gap Tollcraft identified for Soroban. Whether a Gno tool already covers it is not known: search `awesome-gno` and the Discord before building further (ROADMAP task 0.8). [Unverified] `gno lint` exists, but it checks common mistakes such as unused imports and misuse of `cross` and `realm`, not cost. [Documented]

## 3. Users

**Primary: realm authors.** Solo builders and small teams deploying to Gno.land. The first real audience is the other entrants in this hackathon, reachable in the `#gnome-tavern-hackathon` Discord channel. They have a deadline, their realms are small, and a gas surprise during judging would cost them.

**Secondary: reviewers.** Judges, auditors, and developers deciding whether to depend on a realm. They want a quick cost signal without reading the source.

**Not for:** end users of dApps, token holders, and anyone who needs a security audit. Security analysis is out of scope.

## 4. Goals and non-goals

Goals:
- A CLI that a realm author can install and run in under 10 minutes.
- Budgets that live in the repo next to the code and can gate CI.
- A small set of lint rules, each backed by a measured cost difference.
- A deployed registry realm and a shared package that other realms can import.
- A README and a demo video that show the full loop on a real realm.

Non-goals:
- Security auditing or vulnerability detection.
- A web frontend beyond what `gnoweb` renders from `Render()`.
- Mainnet deployment during the hackathon.
- Storage deposit budgeting (possible v2, see section 9).
- Supporting toolchains other than the current testnet-compatible one.

## 5. Requirements

Priority: P0 must ship for submission, P1 should ship, P2 only if time remains.

| ID | Requirement | Acceptance criteria | Pri |
|----|-------------|---------------------|-----|
| FR-1 | **Measure.** Run scenario calls against a node and record gas used per call. | `realmbudget measure` on the sample realm prints gas for each configured call; repeat runs on a fresh node give identical numbers. | P0 |
| FR-2 | **Budget file.** `realmbudget.toml` declares the realm, the node, the calls, and a max gas per call. | Invalid files fail with a message naming the field and line. | P0 |
| FR-3 | **Check.** Compare measurements to budgets. | Exit code 0 if all pass, 1 if any exceed or has no budget, 2 on config error, 3 on environment failure or a result mismatch. Output names the function, actual, limit, and overage. | P0 |
| FR-4 | **Lint.** Static rules over `.gno` source, excluding test files. | At least 5 rules, each with a passing and a failing fixture, each with a note on measured cost impact. Findings carry file, line, rule ID, and a fix hint. | P0 |
| FR-5 | **Report.** Deterministic JSON plus a Markdown rendering. | Same inputs produce a byte-identical JSON report. Report includes tool version, source node, and a content hash. | P0 |
| FR-6 | **Publish.** Send a report summary to the registry realm. | `realmbudget publish` results in a visible entry on the deployed board, attributed to the publisher address. | P0 |
| FR-7 | **Board.** The registry realm renders a list and a per-realm detail page through `Render()`. | Pages load in `gnoweb` on the testnet and escape all user-supplied text. | P0 |
| FR-8 | **Shared package.** `costreport` holds the report types, parsing, and validation. | The realm imports it; its tests run under `gno test`; another realm could import it without copying code. | P0 |
| FR-9 | **CI mode.** Machine-readable output and a sample GitHub Actions workflow. | `--format json` works on every command; workflow file in `examples/`. | P1 |
| FR-10 | **Scaling probe.** Run a call at several state sizes and flag super-linear growth. | Sample realm's O(n) function is flagged; the O(log n) version is not. | P2 |

## 6. Core flows

1. **Add a budget.** Author runs `realmbudget init`, edits the generated config to point at their realm and list calls, runs `realmbudget measure`, then copies numbers into `max_gas` with headroom.
2. **Catch a regression.** A commit makes `Post` more expensive. CI runs `realmbudget check`, fails, and prints the function and the overage.
3. **Publish and inspect.** Author runs `realmbudget publish`. Anyone opens the board page in `gnoweb`, finds the realm, and sees per-function gas, budget status, and lint counts.

## 7. Hackathon fit

| Criterion | Weight | How this project answers it |
|-----------|--------|-----------------------------|
| Technical quality | 40% | Deterministic measurement, tested lint rules, a registry realm with bounded loops and input limits, tests under `gno test`. |
| User appeal | 20% | A tool the other entrants can run on their own realm today. |
| Creativity | 20% | Cost-regression gating is a different category from the escrow, bounty, and game entries. |
| Docs and demo | 20% | README with a copy-paste quickstart; a demo video showing a regression being caught and then published. |

Disqualification traps handled: live testnet deployment, public repo, genuine Gno component (realm and package), no "Gno" in the name, no copied or mass-generated code.

## 8. Minimum winning slice

If time runs short, ship only this:
1. `measure` and `check` working on one sample realm.
2. Five lint rules.
3. `costreport` package and `budgetboard` realm deployed on the testnet, with `Publish` and `Render`.
4. README and a 3 minute demo video.

Everything else is cut first (order in ROADMAP section "Cut list").

## 9. Later (not in the hackathon build)

- Storage deposit budgets. Transaction output already reports `STORAGE DELTA` and `STORAGE FEE`, so this is a cheap P1 add once gas measurement works. [Documented]
- Scaling probe (FR-10) if not finished.
- Mainnet registry and retention-prize work, only if the project wins.

## 10. Assumptions and dependencies

Every technical assumption is tracked in `docs/assumptions.md` and in ARCHITECTURE.md section 11. The riskiest one is that gas per call can be read from outside the node (assumption A1). Phase 0 of the roadmap exists to settle that before any other code is written, with a go or fallback decision on 2026-12-05.

## 11. Hard questions

### What would break?
- **The measurement spike fails.** If gas cannot be read per call, FR-1 and FR-3 collapse and the product becomes a linter plus a registry, which is thin. Decision gate G1 on 12-05 exists for this.
- **Toolchain drift.** `gnokey` and `gnodev` flags or output formats change between versions, and our wrapper parses text. Pin the version, store recorded outputs as fixtures.
- **Testnet resets.** The registry and every demo deployment vanish. `scripts/deploy.sh` must redeploy everything from scratch with one command, and the submission must be re-verified after any reset.
- **Gas differs between environments.** Local `gnodev` and the public testnet may have different parameters. Reports record where they were measured and never compare across sources.
- **Parser gaps.** Go's `go/parser` may reject Gno-specific syntax in some files.
- **Fake or spam reports.** Anyone can publish any numbers for any realm path.
- **Board rendering.** User-supplied strings can inject Markdown, links, or forms.
- **Docs that pass without the product.** The 2026-12-06 review found the quickstart and CI both green without ever running `check` or `gno test`. Fixed: `scripts/local-check.sh` runs the whole path from a clean clone, and CI runs `gno test`.

### What edge cases are we missing?
- Calls that need coins attached, a specific caller, or prior setup calls.
- Calls that panic: gas is still consumed, and the result must be recorded as a failure rather than dropped.
- Cost that depends on arguments: a budget per function is wrong, a budget per scenario is right.
- `Render` is read-only and may not consume gas the same way; it may need separate treatment.
- Realms that import other realms, multi-file realms, versioned import paths.
- Publisher is not the realm owner; same realm published by several people; republishing; retracting.
- Realm paths containing characters we use as separators.
- A missing budget for a measured function; a budget for a function that no longer exists.
- Windows path handling, very large files, empty directories. The 2026-12-06 review left Windows untested; the scripts are bash-only.
- A busy default port: `local-check.sh` refuses it and takes `REALMBUDGET_PORT`.

### What is overengineered?
- **The on-chain registry is the most suspect piece.** It exists mainly to give the project a genuine Gno component and a shareable surface. Keep it minimal: latest entry per realm and publisher, no history, no ranking, no retract.
- The 2026-12-06 quickstart review added nothing to delete: `scripts/local-check.sh` replaced the manual commands instead of sitting beside them.
- A leaderboard or scoring formula: cut. Show raw numbers and pass or fail.
- A pluggable measurement framework: keep one interface, implement one source.
- The scaling probe and CI workflow polish: P1 and P2 for a reason.
- More than 5 to 6 lint rules: each extra rule needs a measured fixture, which costs hours.
