# Lint rules and measured cost

Measured 2026-12-04 on Gno v1.8.1 with a temporary `gnodev`, one generated
key, and `gnokey maketx call -simulate only`. The realm is
`testdata/lint-realm`; every pair does the same work with one difference. Gas
includes the transaction base cost, so compare the two numbers in a row, not
across rows. The numbers are a snapshot: changing the realm re-record them.

Three rules ship. D8 says a rule without a measured difference is deleted, so
RB002 and RB003 are parked: their documented fixes measured **slower** in this
VM. They are not in `internal/lint/rules` and they do not count as shipped.

## RB001: range over package state is unbounded

Flags `for ... range` over a package-level map or slice outside `Render`, with
no bound or pagination. Each iterator step over stored data costs gas.

| Case | Work | Gas |
|------|------|-----|
| Fail: `RangeAll` | range over 200 stored items | 2,118,296 |
| Pass: `RangeFirst` | range the first 10, then break | 1,457,210 |

Difference: 661,086 gas, 200 versus 10 items. Fixtures:
`testdata/lint/rb001/{pass,fail}.gno`.

## RB002: package-level map state (parked)

Flags a package-level map used as persistent state, because the docs advise a
tree-backed index. Measured with 200 string keys:

| Case | Work | Gas |
|------|------|-----|
| Fail: `MapLookup` | 200 map lookups | 2,187,041 |
| Proposed fix: `SortedLookup` | 200 binary searches over a sorted slice | 7,805,710 |

The proposed fix costs 5,618,669 gas more. A real `avl.Tree` import failed to
type check under the temporary `gnodev` root, and the sorted index is the
closest local substitute. The rule stays parked until a real tree measurement
shows a saving, or G2 cuts the rule set to three (this file is the evidence for
that cut). No shipped rule depends on it.

## RB003: string concatenation in a loop (parked)

Flags `+=` on a string inside a loop, on the claim that each pass copies the
accumulator. Measured at two sizes:

| Case | Work | Gas |
|------|------|-----|
| Fail: `Concat` | 200 `+=` | 1,190,700 |
| Proposed fix: `Builder` | 200 `strings.Builder` writes | 4,026,669 |
| Fail: `BigConcat` | 4000 `+=` | 5,987,470 |
| Proposed fix: `BigBuilder` | 4000 `strings.Builder` writes | 90,229,141 |
| Proposed fix: `BigBuffer` | 4000 `[]byte` appends, one conversion | 51,197,335 |

Both proposed fixes cost more, by 2.8M at 200 and 45M or more at 4000. The
rule stays parked for the same reason as RB002. Note that `+=` measured close
to linear here, not quadratic, so the claim in the rule text is wrong for this
VM and should not be repeated.

## RB004: uncapped append to package state

Flags `append` to a package-level slice with no length cap. The slice grows
without bound and every later render pays for it.

| Case | Work | Gas |
|------|------|-----|
| Fail: `AppendAll` | 200 appends, no cap | 3,809,419 |
| Pass: `AppendBounded` | stop at 10, then break | 1,900,528 |

Difference: 1,908,891 gas. Fixtures: `testdata/lint/rb004/{pass,fail}.gno`.

## RB005: Render iterates all package state

Flags a `Render` that ranges over a package-level collection without paging.
Render cost grows with the collection until the page fails to load.

| Case | Work | Gas |
|------|------|-----|
| Fail: `Render` | append all 200 items | 1,573,654 |
| Pass: `RenderPage` | append the first 10 | 1,429,144 |

Difference: 144,510 gas. The gap is smaller than RB001 because the string
concatenation dominates, but it is positive and repeatable. Fixtures:
`testdata/lint/rb005/{pass,fail}.gno`.

## Gate G2

The gate asks for five lint rules with passing fixtures. Three ship, so G2 fails
as written. The G2 fallback is to drop to three lint rules; that is the current
state. The remaining search is for a measured fix for RB002 and RB003, or a
deliberate decision to keep three rules and cut the 1.9 scope. That decision is
still open in `ROADMAP.md`.
