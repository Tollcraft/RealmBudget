# CLAUDE.md: RealmBudget

@AGENTS.md

> **ROADMAP RULE (mandatory):** every contribution updates `ROADMAP.md` in the same commit or PR: tick finished tasks, add discovered work, update the progress numbers, append a progress log line. A change without a roadmap update is unfinished. This repeats `AGENTS.md` on purpose.

## Claude-specific notes

- Start every session by reading `ARCHITECTURE_ESSENTIALS.md` and the current phase in `ROADMAP.md`. Do not load `ARCHITECTURE.md` whole; open one section at a time.
- Use plan mode for anything that touches decision D1, the wire format, or realm limits. Write the plan, then wait for approval.
- For Gno work, run the code before claiming it works. If `gno test` or `gnokey` is unavailable in your environment, say so; do not report success from reading the code.
- When you learn a fact about the toolchain, append it to `docs/assumptions.md` immediately, with the command and output.
- Before finishing a task, re-read the roadmap entry and confirm every acceptance item. Then update `ROADMAP.md`.
- Keep commits small. Suggest the commit message; do not batch unrelated changes.
- If your answer relies on something unverified, put `[Unverified]` next to it. Say "I don't know" rather than guessing.
- Challenge the plan before agreeing to it: state the weakest part first, then proceed.
- No em dashes in any file you write.
