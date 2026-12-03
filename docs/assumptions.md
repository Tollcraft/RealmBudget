# Assumptions and evidence: RealmBudget

> **ROADMAP RULE (mandatory):** every contribution updates `ROADMAP.md` in the same commit or PR (tick tasks, add discovered work, update progress numbers, add a log line). When you verify or refute an assumption here, also update the register in `ARCHITECTURE.md` section 11.

Status key: **Documented** = confirmed in official docs, not yet run by us. **Run** = we executed it; command and output recorded below. **Unverified** = neither. The Gno toolchain was installed on 2026-12-03, so the entries under Run are executed.

## Source note

Checked 2026-12-03. `https://gno.sh` and its `/docs` and `/docs/cli` pages describe **GNO**, a local knowledge workspace by an unrelated author (search, indexing, MCP). It has nothing to do with Gno.land and was **not used** as a source. The authoritative source is `https://docs.gno.land` (listed in the hackathon resources). Fetched pages:

- Getting started: https://docs.gno.land/builders/getting-started
- Gas fees: https://docs.gno.land/resources/gas-fees
- Gno data structures: https://docs.gno.land/resources/gno-data-structures
- Standard libraries: https://docs.gno.land/resources/gno-stdlibs

Not yet fetched: Networks, gnodev, Running and testing Gno code, Storage deposits, Interrealm specification v2.

## Documented (re-run each one and record the output)

| ID | Claim | Where | How to run it |
|----|-------|-------|---------------|
| A1 | `gnokey maketx call` prints `GAS USED`, `STORAGE DELTA`, `STORAGE FEE`, `TOTAL TX COST`. | getting-started, gas-fees | Ran 2026-12-03 on `gnodev`: GAS USED 1678077, STORAGE DELTA 10 bytes, STORAGE FEE 1000ugnot, TOTAL TX COST 1001000ugnot. See `docs/spike-measurement.md`. |
| A5 | Crossing function: `func Increment(_ realm) int`; tests use `func TestX(cur realm, t *testing.T)` and call `Increment(cross(cur))`. | getting-started, stdlibs | `gno test ./...` on the counter. |
| A6 | `import "gno.land/p/nt/avl/v0"`; `seqid` at `gno.land/p/nt/seqid/v0`; `Tree.Set/Get/Has/Iterate`. | data-structures | Import both in a test package and run `gno test`. |
| A8 | `Render(path string) string`; read free with `gnokey query vm/qrender -data "<pkgpath>:" -remote <rpc>`. | getting-started | Run the query and confirm no gas is charged. |
| A9 | Top-level vars persist; deposit is 100ugnot per stored byte; receipt shows `STORAGE DELTA`/`STORAGE FEE`. | getting-started, gas-fees | Ran 2026-12-03: a 10 byte delta cost 1000ugnot, so 100ugnot per byte. Persistence itself is not re-checked. |
| A10 | `chain/runtime/unsafe`: `OriginCaller()`, `PreviousRealm()`, `CurrentRealm()`, `OriginSend()`. `chain/runtime`: `ChainID()`, `ChainHeight()`, `AssertOriginCall()`. Tests: `testing.SetOriginCaller`, `SetRealm`, `NewUserRealm`, `NewCodeRealm`, `SkipHeights`. | stdlibs | Write a test that publishes under two addresses and check the stored publisher. Decide between `PreviousRealm().Address()` and `OriginCaller()`. |
| A11 | Networks: local `dev` at `http://localhost:26657`, staging `staging` at `https://rpc.staging.gno.land:443`, testnet `pearl-1` at `https://rpc.pearl.testnets.gno.land:443`, betanet `gnoland1`. The chain ID changes per testnet. | getting-started | Checked 2026-12-03: `onyx-1` in the earlier note was wrong. Recheck the Networks page at deploy time. |
| A13 | `gno mod init gno.land/r/<name>/<realm>` writes `gnomod.toml` with `module` and `gno = "0.9"`. | getting-started | Run it. |
| A14 | Installer: `curl -fsSL https://raw.githubusercontent.com/gnolang/gno/master/misc/install.sh \| sh`; binaries in `$HOME/.gno/bin`; Linux and macOS; WSL on Windows. | getting-started | Run it; `gno version && gnokey version && gnodev --help`. |
| A15 | Deploy: `gnokey maketx addpkg -pkgpath -pkgdir -gas-fee -gas-wanted -chainid -remote <key>`; faucet `faucet.gno.land`; balance via `gnokey query bank/balances/<addr>`; own namespace `gno.land/r/<g1-address>/...`; `-max-deposit`. | getting-started | Deploy the hello realm (ROADMAP 0.4). |
| A16 | `gno fmt ./...`, `gno lint ./...`, `gno test ./...`, `gnodev .` (gnoweb on `http://localhost:8888`). | getting-started | Run each. |

Useful extra facts from the docs, also to be confirmed by running:
- Gas is deterministic: the same transaction on the same state uses the same gas. Cost depends on state, so scenarios need a fixed setup.
- `-simulate only` "does not execute on chain or increment the account sequence number"; its receipt shows `HEIGHT: 0`, an empty `TX HASH`, and an `INFO:` line with a suggested gas figure that includes a 5% margin.
- Default `-simulate test` simulates first and refuses to send a failing transaction. `-simulate skip` sends without checking.
- A transaction that exceeds `-gas-wanted` fails with "gas used (N) exceeds tx's gas wanted (M)". Pass a generous `-gas-wanted` when measuring so the call is not cut short.
- The docs' own gas tips include "bound iteration" and "each iterator step over stored data costs gas". This supports RB001.
- In Gno, map iteration order is insertion order. Docs advise `avl.Tree` for large or growing data. This informs RB002, which is a cost flag and not a correctness flag.

## Run (command and output recorded)

Toolchain: Go 1.23.4, and gno, gnokey, gnodev v1.8.1 installed from the precompiled release into `$HOME/.gno/bin`.

| ID | Command | Output | Date |
|----|---------|--------|------|
| A13 | `gno mod init gno.land/r/foo/bar` | Wrote `module = "gno.land/r/foo/bar"` and `gno = "0.9"`. A module path containing `<` is rejected: `invalid gnomod.toml: malformed import path ... invalid char '<'`. | 2026-12-03 |
| A14 | `curl ... install.sh \| sh` | `installed gno v1.8.1 (linux/amd64)`, sha256 verified; `gno version: v1.8.1`, `gnokey version: v1.8.1`. | 2026-12-03 |
| A16 | `gno fmt .`, `gno test .` in `gno/p/costreport`, `gno/r/budgetboard`, and both sample realms | `costreport` and `budgetboard` report `ok`; the sample realms report `[no test files]`. `gno fmt .` prints formatted source; it does not rewrite without `-w`. | 2026-12-03 |
| A2 | `gnokey maketx call ... -simulate only` | `HEIGHT: 0`, empty `TX HASH`, sequence stayed 0, and `qrender` still showed `Count: 0` after three runs. | 2026-12-03 |
| A17 | `gnokey add` and `gnokey maketx call` with `-insecure-password-stdin` | Both accept a piped passphrase, so key creation and signing work non-interactively. | 2026-12-03 |

Facts learned while running, all to be relied on only for this version:

- The precompiled binaries bake in the build machine's `GNOROOT` (`/__w/gno/gno`). Without a fix, `gno fmt` fails with `unable to load ".../gnovm/stdlibs": lstat ...: no such file or directory`. Setting `GNOROOT` to a source checkout of the same version fixes it. Our checkouts live outside the repo; a fresh machine needs `git clone --depth 1 --branch v1.8.1 https://github.com/gnolang/gno.git` and `export GNOROOT=<path>`.
- `gnodev` has no version flag (`flag provided but not defined: -version`). `scripts/check-env.sh` reports presence only.
- `gno test` passes on a stub file that only calls `t.Skip`. A green test run does not mean the drafts do anything yet.
- `gnodev` auto-funds every key in the local keybase and needs no faucet, and its key creation works non-interactively with a piped password.
- A `-simulate only` receipt prints `Enter password.` on stdout, so the parser must ignore that line.
- `go build` and `go test` pass with Go 1.23.4. ARCHITECTURE section 2 states 1.24+ as an [Unverified] minimum; it was not needed for any code so far.
- The config loader was tested against `github.com/pelletier/go-toml/v2` v2.4.3. Unknown keys come back as `*toml.StrictMissingError`, and parse and type errors as `*toml.DecodeError` with `Key()` and `Position()`. A short attempt with BurntSushi/toml was reverted because the stack table names pelletier.
- A top-level `var entries = map[string]Entry{}` and a `Publish(cur realm, ...)` signature compile in v1.8.1. That does not prove persistence or caller identity on chain; A9 and A10 are still unverified.

## Unverified (must be run or searched)

| ID | Claim | How to settle it |
|----|-------|------------------|
| A3 | `gnodev` gas is close enough to the testnet's. | Measure the same call on both; record the difference. |
| A4 | `.gno` files parse with `go/parser`. | ROADMAP 0.6. |
| A7 | `gno test` prints gas metrics. | Low priority; `-simulate only` makes it unnecessary. |
| A12 | No equivalent cost-regression tool exists. | ROADMAP 0.8: `awesome-gno`, Discord, other DoraHacks entries. Note `gno lint` exists but is not a cost tool. |
| A18 | How a realm imports `costreport` locally (workspace or module resolution) and on chain. | ROADMAP 2.1. |

## Log

| Date | Entry |
|------|-------|
| 2026-12-03 | Created. Docs checked; gno.sh discarded as unrelated. No commands run. |
| 2026-12-03 | Installed the toolchain and ran fmt and test on the Gno drafts. Added the Run section above, the `GNOROOT` requirement, the gnodev flag finding, and the gnomod `<` rejection. |
| 2026-12-03 | Ran spike S1a and confirmed D1 and gate G1 for local `gnodev`; A1, A2, A9 and A17 moved to Run. Corrected A11 to the current networks: staging, testnet `pearl-1`, betanet `gnoland1`. Testnet parity (A3) is still unverified. |
