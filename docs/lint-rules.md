# Lint rules

A rule ships only with pass and fail fixtures and a measured gas difference
(D8). No measurement, no rule.

Status: all rules are drafts (ROADMAP 1.9). Nothing measured yet.

| Rule | Flag | Fixtures | Measured difference | Status |
|------|------|----------|---------------------|--------|
| RB001 | Unbounded loop over stored data | `testdata/lint/rb001` | not measured | draft |
| RB002 | Large or growing map where avl.Tree is cheaper | `testdata/lint/rb002` | not measured | draft |
| RB003 | String concatenation inside a loop | `testdata/lint/rb003` | not measured | draft |
| RB004 | Whole stored collection scanned before filtering | `testdata/lint/rb004` | not measured | draft |
| RB005 | State written before validation | `testdata/lint/rb005` | not measured | draft |
| RB006 | Repeated reads of the same stored value (P2) | `testdata/lint/rb006` | not measured | draft, cut first |
