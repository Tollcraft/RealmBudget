# Lint rules

A rule ships only with pass and fail fixtures and a measured gas difference
(D8). No measurement, no rule.

Status: all rules are drafts (ROADMAP 1.9). Nothing measured yet.

| Rule | Flag | Fixtures | Measured difference | Status |
|------|------|----------|---------------------|--------|
| RB001 | `for range` over a package-level collection with no bound or pagination | `testdata/lint/rb001` | not measured | draft |
| RB002 | package-level `map` used as persistent state | `testdata/lint/rb002` | not measured | draft |
| RB003 | string concatenation with `+=` inside a loop | `testdata/lint/rb003` | not measured | draft |
| RB004 | `append` to a package-level slice with no length cap | `testdata/lint/rb004` | not measured | draft |
| RB005 | `Render` that iterates a whole collection with no paging | `testdata/lint/rb005` | not measured | draft |
| RB006 | nested loops that both range over state (P2) | `testdata/lint/rb006` | not measured | draft, cut first |
