# Assumptions and evidence: RealmBudget

> **ROADMAP RULE (mandatory):** every contribution updates `ROADMAP.md` in the same commit or PR (tick tasks, add discovered work, update progress numbers, add a log line). When you verify or refute an assumption here, also update the register in `ARCHITECTURE.md` section 11.

Status key: **Documented** = confirmed in official docs, not yet run by us. **Run** = we executed it; command and output recorded below. **Unverified** = neither. The Gno toolchain was installed on 2026-12-03, so the entries under Run are executed.

## Source note

Checked 2026-12-03. `https://gno.sh` and its `/docs` and `/docs/cli` pages describe **GNO**, a local knowledge workspace by an unrelated author (search, indexing, MCP). It has nothing to do with Gno.land and was **not used** as a source. The authoritative source is `https://docs.gno.land` (listed in the hackathon resources). Fetched pages:

- Getting started: https://docs.gno.land/builders/getting-started
- Gas fees: https://docs.gno.land/resources/gas-fees
- Gno data structures: https://docs.gno.land/resources/gno-data-structures
- Standard libraries: https://docs.gno.land/resources/gno-stdlibs

Fetched 2026-12-04: Networks (https://docs.gno.land/resources/gnoland-networks) and Getting started again for the deploy flags. Not yet fetched: Running and testing Gno code, Storage deposits, Interrealm specification v2.

## Documented (re-run each one and record the output)

| ID | Claim | Where | How to run it |
|----|-------|-------|---------------|
| A5 | Crossing function: `func Increment(_ realm) int`; tests use `func TestX(cur realm, t *testing.T)` and call `Increment(cross(cur))`. | getting-started, stdlibs | `gno test ./...` on the counter. |
| A6 | `import "gno.land/p/nt/avl/v0"`; `seqid` at `gno.land/p/nt/seqid/v0`; `Tree.Set/Get/Has/Iterate`. | data-structures | Import both in a test package and run `gno test`. |
| A8 | `Render(path string) string`; read free with `gnokey query vm/qrender -data "<pkgpath>:" -remote <rpc>`. | getting-started | Run the query and confirm no gas is charged. |
| A10 | `chain/runtime/unsafe`: `OriginCaller()`, `PreviousRealm()`, `CurrentRealm()`, `OriginSend()`. `chain/runtime`: `ChainID()`, `ChainHeight()`, `AssertOriginCall()`. Tests: `testing.SetOriginCaller`, `SetRealm`, `NewUserRealm`, `NewCodeRealm`, `SkipHeights`. | stdlibs | Write a test that publishes under two addresses and check the stored publisher. Decide between `PreviousRealm().Address()` and `OriginCaller()`. |
| A15 | Deploy: `gnokey maketx addpkg -pkgpath -pkgdir -gas-fee -gas-wanted -chainid -remote <key>`; faucet `faucet.gno.land`; balance via `gnokey query bank/balances/<addr>`; own namespace `gno.land/r/<g1-address>/...`; `-max-deposit`. | getting-started | Deploy the hello realm (ROADMAP 0.4). |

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
| A4 | A small `go/parser` harness over 17 real `.gno` files under `$GNOROOT/examples/gno.land/r/demo`, TavernLedger, TavernQuests and RealmProof | `parsed 17 files, 0 failed`. D2 stands: `go/parser` handles real Gno source. | 2026-12-04 |
| A18 | A root `gnowork.toml` plus a realm import of `gno.land/p/realmbudget/costreport`; `gno test ./...` from the repo root | Workspace mode resolved the import and both `./gno/p/costreport` and `./gno/r/budgetboard` passed. Deployment still rewrites both module paths (2.5). | 2026-12-04 |
| A19 | `fmt` is not a Gno stdlib package, although `gno test` resolves Go's native `fmt`; `errors` is a chain stdlib at import path `errors`. | Run 2026-12-04: `addpkg` of `costreport` failed with `could not import fmt (unknown import path "fmt")`, while `gno test` had passed. After replacing `fmt.Errorf` with `errors.New` and `strconv`, the package deployed and `gno test` still passes. | 2026-12-04 |
| A20 | `gnokey maketx addpkg` deploys a `p/` package under the address namespace, one `addpkg` per package, storage at 100ugnot per byte, and a second `addpkg` of the same path fails with `package already exists` (public packages are immutable). | Run 2026-12-04 on a local `gnodev`: `costreport` 8,492,736 gas, 7,149 bytes, 714,900ugnot; `budgetboard` 11,701,921 gas, 8,777 bytes, 877,700ugnot. A second run of both failed with `package already exists`, and `scripts/deploy.sh` skipped both. A second key measured `budgetboard` at 11,688,061 gas with the same bytes and fee, so deploy gas follows D12 too. | 2026-12-04 |
| A21 | `gnokey maketx call` takes one value per `-args` flag. A comma-joined value is a single argument: `Publish` with seven comma-joined values failed with `wrong number of arguments in call to Publish: want 8 got 2` at 857,064 gas, with no `OK` line. | Run 2026-12-05 on a local `gnodev`: seven separate `-args` flags returned `("ok" string)` and `GAS USED 4402654` simulated. `internal/measure` joined arguments with a comma until this was fixed; `TestMeasureMultipleArgs` now covers it. | 2026-12-05 |
| A22 | `vm/qrender` can answer `package not found` for a moment right after an `addpkg` lands, while `gnoweb` already serves the realm; retrying the query resolves it. On `onyx-1` the realm deploy returned `OK!` at height 1643001 with 10,012,313 gas, then the immediate render query failed with `vm.InvalidPkgPathError ... package not found`, while the gnoweb page already rendered `# RealmBudget board`. `scripts/deploy.sh` now retries the query for up to 45s. | Run 2026-12-05 on `onyx-1`. | 2026-12-05 |
| A23 | `node.source` takes only `gnodev` or `testnet`; the network belongs in `node.chain_id` and the endpoint in `node.remote`. | Run 2026-12-05: the demo config with `source = "onyx-1"` failed in both `check` and `publish` with `config: /tmp/live.toml: config: node.source: must be "gnodev" or "testnet"`. `source = "testnet"` with `chain_id = "onyx-1"` is what the loader accepts, and the report then names the source `testnet`. | 2026-12-05 |
| A24 | `abci_query` takes `data` base64-encoded, not hex; the gnoweb page can lag a write that the RPC render query already returns. | Run 2026-12-05 on `onyx-1`: after the live publish, `vm/qrender` with base64 data returned `# RealmBudget board ... 1 entries` with the row and sha256:0943cbd3..., while gnoweb still showed 0 entries; the same query with hex data failed with `expected <pkgpath>:<path> syntax in query input data`. Re-checked 2026-12-06 at height 1,670,319: gnoweb showed `1 entries` with the same hash. | 2026-12-06 |
| A16 | `gno fmt .`, `gno test .` in `gno/p/costreport`, `gno/r/budgetboard`, and both sample realms | `costreport` and `budgetboard` report `ok`; the sample realms report `[no test files]`. `gno fmt .` prints formatted source; it does not rewrite without `-w`. | 2026-12-03 |
| A2 | `gnokey maketx call ... -simulate only` | `HEIGHT: 0`, empty `TX HASH`, sequence stayed 0, and `qrender` still showed `Count: 0` after three runs. | 2026-12-03 |
| A17 | `gnokey add` and `gnokey maketx call` with `-insecure-password-stdin` | Both accept a piped passphrase, so key creation and signing work non-interactively. | 2026-12-03 |
| A1 | `gnokey maketx call` prints `GAS USED`, `STORAGE DELTA`, `STORAGE FEE`, `TOTAL TX COST` | Ran 2026-12-03 on `gnodev`: GAS USED 1678077, STORAGE DELTA 10 bytes, STORAGE FEE 1000ugnot, TOTAL TX COST 1001000ugnot. | 2026-12-03 |
| A9 | Top-level vars persist; deposit is 100ugnot per stored byte; receipt shows `STORAGE DELTA`/`STORAGE FEE` | Ran 2026-12-03: a 10 byte delta cost 1000ugnot. Persistence itself is not re-checked. | 2026-12-03 |
| A11 | Networks: local `dev`, testnet `onyx-1` at `https://rpc.onyx.testnets.gno.land:443` (web `onyx.testnets.gno.land`), mainnet `gnoland-1` at `rpc.gno.land`, staging `staging` (down since 2026-07-10); `pearl-1` is retired and `rpc.latest.testnets.gno.land` follows the current testnet. The chain ID changes per testnet | Run 2026-12-04: the Networks page lists Onyx (Test17) at `rpc.onyx.testnets.gno.land:443`; that endpoint answered `/status` with `"network": "onyx-1"`, and the funded address's balance there is `300000000ugnot`. `rpc.pearl.testnets.gno.land` does not resolve. | 2026-12-04 |

Facts learned while running, all to be relied on only for this version:

- The precompiled binaries bake in the build machine's `GNOROOT` (`/__w/gno/gno`). Without a fix, `gno fmt` fails with `unable to load ".../gnovm/stdlibs": lstat ...: no such file or directory`. Setting `GNOROOT` to a source checkout of the same version fixes it. Our checkouts live outside the repo; a fresh machine needs `git clone --depth 1 --branch v1.8.1 https://github.com/gnolang/gno.git` and `export GNOROOT=<path>`.
- `gnodev` has no version flag (`flag provided but not defined: -version`). `scripts/check-env.sh` reports presence only.
- `gno test` passes on a stub file that only calls `t.Skip`. A green test run does not mean the drafts do anything yet.
- `gnodev` auto-funds every key in the local keybase and needs no faucet, and its key creation works non-interactively with a piped password.
- A `-simulate only` receipt prints `Enter password.` on stdout, so the parser must ignore that line.
- Args change the gas: `Add(5)` used 1687932 against 1678077 for `Increment`, on three identical runs. A budget per function cannot work; the scenario is the unit (D7).
- `-send 10ugnot` to a function that never reads the send envelope fails with `UnobservedSendError`, but simulate only still prints `GAS USED 1967213` and `HEIGHT: 0`, with exit code 1. A failed call must be recorded with its gas.
- The OS runner separates stdout, stderr and the exit code, and times out the direct process. A shell that spawns a child keeps the pipes open until the child exits, so the timeout test uses `sleep` directly.
- Without `-insecure-password-stdin`, gnokey exits 1 with only `Enter password.` A piped passphrase with the flag works. The live test supplies it through a test-only stdin wrapper; it never goes in config or the CLI.
- Adding `Add` to the realm changed `Increment` from 1678077 to 1687216 gas, with `Increment`'s source and the stored count unchanged. The realm code is part of the measured state, so a fixture and any comparison must record the realm version.
- `gnodev` answers `/status` before `abci_query`, which returns 502 for a few seconds. Wait for a query, not the status endpoint, before measuring.
- A live `Increment` through the real runner matched the fixture exactly with one key: 1678077 gas, 10 bytes, 1000ugnot, pass. Another key measured 1678153, see the signer fact below.
- The live test is self-contained: it starts its own `gnodev` on `testdata/live-realm` with a temporary `GNOHOME`, a free RPC port, `-no-web`, and a generated key with a random passphrase, then waits for a bank query before measuring. It takes about 3s and skips when gnodev or gnokey is missing. Decision D11 covers the opt-in `-insecure-password-stdin`.
- A setup call needs a real transaction, so it runs without `-simulate only`. gnokey broadcasts by default and does not prompt: a real `Increment` printed `OK!`, `HEIGHT: 3` and a `TX HASH`, and the next render showed `Count: 1`.
- Simulated gas is not reproducible across signers, and the exact 76 gas line item is not pinned. On one node and state, keys measured 1678077, 1678153 and 1678153, while repeats with one key matched. The ante handler source charges the transaction size at 10 gas per byte (a memo of 10 bytes added 90 gas after the first byte), and signature verification is a constant per key type; the drift is in the rest of the ante work. A real transaction also moved a later measurement to about 1345k, so the realm's cache state matters. The live test measures twice with the same key and state and requires an exact match, compares the storage delta and fee exactly, and fails above a 1,678,200 gas budget derived from the coldest keys; the fixture gas is a reference, with no percentage tolerance (D12).
- `Run` applies each setup call once per scenario, in order, before the first measured call that lists it, and follows chained setup calls. A setup receipt is checked but not returned. Results include every call in order, including calls used as setup. A failed or panicking setup call stops the run with an error naming it.
- `go build` and `go test` pass with Go 1.23.4. ARCHITECTURE section 2 states 1.24+ as an [Unverified] minimum; it was not needed for any code so far.
- The config loader was tested against `github.com/pelletier/go-toml/v2` v2.4.3. Unknown keys come back as `*toml.StrictMissingError`, and parse and type errors as `*toml.DecodeError` with `Key()` and `Position()`. A short attempt with BurntSushi/toml was reverted because the stack table names pelletier.
- A top-level `var entries = map[string]Entry{}` and a `Publish(cur realm, ...)` signature compile in v1.8.1. That does not prove persistence or caller identity on chain; A9 and A10 are still unverified.
- `gnodev local` resolves packages from `$GNOROOT/examples` on demand, but a realm whose imports cross workspace roots needs `-extra-root` for the startup load. `nt/commondao/v0` failed its type check without it and loaded with `-extra-root "$GNOROOT/examples"`.
- A function without `cur realm` in an old realm cannot be measured with `MsgCall`: the old Onbloc `hello` realm failed with `function Hello is non-crossing and cannot be called with MsgCall; query with vm/qeval or use MsgRun`. A measurable realm needs a crossing write function.
- `check --insecure-password-stdin` forwards the terminal to gnokey, so the user types the passphrase into gnokey and the program never reads it. The opt-in end-to-end test starts gnodev on `testdata/live-realm`, pipes a generated passphrase, passes with a 2,000,000ugnot budget and exits 1 with a budget of 1.
- Gnoverse's dSocial realm (`gno.land/r/berty/social`) needs two extra roots and `PostMessage` measured 10,575,424 gas twice. It is kept as an attempted measurement, not a counted one, because the load depends on `-extra-root`.
- xadro23's TavernLedger (`gno.land/r/tavernledger`) imports only `strings` and `time`, loads on a plain `gnodev` without `-extra-root`, and its `Register` call measured 2,815,835 gas twice. That is the first counted third-party measurement.
- miftaqun's TavernQuests (`gno.land/r/nym-tavernquest777/tavernquests`) imports only standard library packages (`chain`, `chain/banker`, `chain/runtime`, `chain/runtime/unsafe`, `strconv`, `strings`), loads without `-extra-root`, and `PostQuest` with a 1,000,000ugnot reward measured 3,046,517 gas twice. A call that attaches coins is measurable with `-send` and stores the escrow.
- helijunior4545-glitch's RealmProof (`gno.land/r/dev/verification`) imports only `strconv`, loads without `-extra-root`, and `RegisterEvidence` measured 2,156,385 gas twice with a valid 64-character lowercase hex hash. Prose instead of a hash failed with `Data: internal error` at 906,832 gas, so input validation ran before the write.
- Gno's own `demo/counter` is not a third-party realm, so it does not count for roadmap 3.2.
- `testing.SetRealm(testing.NewUserRealm(addr))` plus `unsafe.PreviousRealm().Address()` gives the test publisher inside a crossing `Publish`, and a VM panic from that crossing call escapes `recover` in the test, so `Publish` returns an `error: ...` string for invalid input instead of panicking.
- A temporary `gnodev local testdata/lint-realm` with `-extra-root "$GNOROOT/examples"` loaded the root package but not an `avl.Tree` import: the call returned `invalid gno package; type check failed`. The measurement realm therefore uses a sorted `[]int` index as the local tree substitute.
- In Gno v1.8.1, 200 `+=` string appends cost 1,190,700 gas and 200 `strings.Builder` writes cost 4,026,669; at 4000 they cost 5,987,470 and 90,229,141, and `[]byte` appends plus one conversion cost 51,197,335. The `+=` cost grew close to linearly, so RB003's quadratic claim did not hold here and its fix cost more. RB003 is parked.
- A package-level map lookup over 200 keys cost 2,187,041 gas and binary search over a sorted `[]int` cost 7,805,710, so RB002's proposed fix also cost more locally. RB002 is parked.
- The three shipped rules do have positive measurements: RB001 saves 661,086 gas, RB004 saves 1,908,891 and RB005 saves 144,510 in the same realm.
- `check` now runs the three lint rules over `realm.dir` and counts the findings in `report.Lint`; a finding exits 1 unless `lint.fail_on` is `never`. Tests cover both.
- A sample realm under `examples/` cannot be called with `MsgCall`: `gnodev local examples` loads `gno.land/r/realmbudget/samplegood`, then every call fails with `recovered: unexpected node with location gno.land/r/realmbudget/samplegood:0:0` before the function body runs. Removing the package state, using a setup call and using a literal slice all failed the same way. An `examples/gnowork.toml` marker and the repo root workspace with `-extra-root $GNOROOT/examples` also load the modules, then gnodev logs `invalid gno package; type check failed` and the call fails the same way. Matching package names to module paths did not change it.
- 1.11 runs the samples through the Gno VM in a Go test instead (D14). `internal/samplevm` loads each realm with `gnovm/pkg/test.Machine`, calls `Render` with `.cur` and reads the gas meter: `samplebad` uses 21,236 gas and `samplegood` uses 23,014. `cmd/realmbudget/sample_configs_test.go` passes those to `runCheck`: the bad config (`max_gas = 1`) exits 1 with `status=over` and RB005, and the good config (`max_gas = 5,000,000`) exits 0 with `status=pass` and no finding. The dependency is `github.com/gnolang/gno` v1.8.1, the toolchain version. That module requires Go 1.25.9, so `go.mod` moves there and Go 1.23.4 downloads the toolchain for `go test`; `gno test` still uses its own binary.
- `fmt` is not available on chain (A19). The package deployed only after switching to `errors` and `strconv`, so `gno test` alone does not catch a chain-incompatible stdlib import.
- `addpkg` storage costs 100ugnot per byte (A20): 7,149 bytes cost 714,900ugnot, and 8,777 bytes cost 877,700ugnot, matching A9 exactly.
- The live board's own `Publish` simulated at 4,442,361 gas and its real transaction used 4,363,399 gas with 2,227 bytes and 222,700ugnot, so the 100ugnot per byte rule (A9, A20) holds on `onyx-1` too. The board lists the entry with the report hash, while the gnoweb page still showed 0 entries right after the publish (A24).
- A public package cannot be updated: a second `addpkg` of the same path fails with `package already exists`, so `deploy.sh` treats that as a skip and a changed package needs a new path.
- `gnokey --insecure-password-stdin` reads stdin through a buffered reader, so one piped line serves one `gnokey` process: piping two lines to `deploy.sh` fails the second `addpkg` with `EOF`. `deploy.sh --passphrase-file` reopens the file for each deploy instead.
- `scripts/deploy.sh` proved the whole deploy on a local `gnodev` from nothing: package, realm, a second run that skipped both, and a render query returning `# RealmBudget board` with 0 entries.
- G2 closed on 2026-12-04 with its fallback: cut to three lint rules. 1.9 is trimmed to RB001, RB004 and RB005 and marked done. `realmbudget lint` runs those rules over `realm.dir` or a directory argument, prints text findings and exits 0, 1 or 2 by `fail_on`; JSON output for every command is still 1.13.
- Map iteration in Gno follows insertion order, which is what `budgetboard.Render` relies on for stable pagination; no sort package is needed.

## Unverified (must be run or searched)

| ID | Claim | How to settle it |
|----|-------|------------------|
| A3 | `gnodev` gas is close enough to the testnet's. | Measure the same call on both; record the difference. |

| A7 | `gno test` prints gas metrics. | Low priority; `-simulate only` makes it unnecessary. |
| A12 | No equivalent cost-regression tool exists. | ROADMAP 0.8: `awesome-gno`, Discord, other DoraHacks entries. Note `gno lint` exists but is not a cost tool. |


## Log

| Date | Entry |
|------|-------|
| 2026-12-03 | Created. Docs checked; gno.sh discarded as unrelated. No commands run. |
| 2026-12-03 | Installed the toolchain and ran fmt and test on the Gno drafts. Added the Run section above, the `GNOROOT` requirement, the gnodev flag finding, and the gnomod `<` rejection. |
| 2026-12-03 | Ran spike S1a and confirmed D1 and gate G1 for local `gnodev`; A1, A2, A9 and A17 moved to Run. Corrected A11 to the current networks: staging, testnet `pearl-1`, betanet `gnoland1`. Testnet parity (A3) is still unverified. |
| 2026-12-03 | Ran the args and coins checks and moved A1, A9 and A11 into the Run table, which also removed the duplicate rows (A1, A9, A11, A13, A14 and A16 were listed twice). Added the args and send facts above. |
| 2026-12-03 | Ran the real OS runner and a live call through measure. With one key it matched the fixture exactly (1.4d later narrowed that to the key). Added the timeout, passphrase, realm-version and gnodev readiness facts above. |
| 2026-12-03 | Vendored the live realm in `testdata/live-realm` and made the live test start its own gnodev with a temporary `GNOHOME` and free port; it passes from a clean checkout. Logged decision D11 for the opt-in `-insecure-password-stdin`. |
| 2026-12-03 | Ran a real setup transaction: without `-simulate only`, gnokey broadcast `Increment` with no prompt (`HEIGHT: 3`, `TX HASH` set) and the render showed `Count: 1`. |
| 2026-12-03 | Found that simulated gas varies with the signing key by 76 gas (1678077 vs 1678153) on one node and state, though one key repeats. The source charges tx size at 10 gas per byte and signature verification at a constant, and neither accounts for 76, so the exact line item stays unpinned. Replaced the 0.1 percent tolerance with two same-key runs compared exactly, exact storage delta and fee, and a 1,678,200 gas budget, and logged D12. A real transaction also moved a later measurement to about 1345k. Also found that Gno's own `demo/counter` does not count as third-party. |
| 2026-12-04 | Corrected the third-party record: TavernLedger (`gno.land/r/tavernledger`, xadro23) imports only stdlib and loads without `-extra-root`; `Register` measured 2,815,835 gas twice, so 3.2 was 1 of 3. dSocial needs extra roots and stays an attempt. |
| 2026-12-04 | Wired opt-in passphrase stdin into check: `--insecure-password-stdin` forwards `os.Stdin` to gnokey through `exec.Command.StdinFile`; the program never reads it. `TestLiveCheckEndToEnd` starts gnodev on `testdata/live-realm`, pipes a generated passphrase, and passes with a 2,000,000ugnot budget; a 1 gas budget exits 1. An unbudgeted call now fails the check, and a result mismatch exits 3. | agent |
| 2026-12-04 | Completed 3.2 with TavernQuests (`gno.land/r/nym-tavernquest777/tavernquests`, miftaqun) at 3,046,517 gas for `PostQuest` with a 1,000,000ugnot reward, and RealmProof (`gno.land/r/dev/verification`, helijunior4545-glitch) at 2,156,385 gas for `RegisterEvidence` with a 64-character hex hash; both stdlib-only, both twice, both without `-extra-root`. |
| 2026-12-04 | Deployed `costreport` and `budgetboard` from nothing to a temporary local `gnodev` with `scripts/deploy.sh`, twice. The first attempt caught A19 (`fmt` is not on chain); the second deployed the package at 8,492,736 gas and 7,149 bytes and the realm at 11,701,921 gas and 8,777 bytes, skipped both on the second run, and rendered the board. Also corrected A11 to Onyx `onyx-1`. |
| 2026-12-05 | Proved the whole publish loop on a local `gnodev`: deployed both paths with `scripts/deploy.sh`, `check` measured the board's own `Publish` at 4,383,448 gas and wrote a report, `publish` returned `ok` and `vm/qrender` listed the entry with the hash. The same run found that measured calls with more than one argument were broken (A21); fixed `internal/measure` to emit one `-args` flag per argument, with a test. |
| 2026-12-05 | The realm deploy landed on `onyx-1` (10,012,313 gas, height 1643001) and the package was already live. The immediate render query said `package not found` while gnoweb already served the board, so A22 records the lag and `scripts/deploy.sh` retries the query for up to 45s. |
| 2026-12-05 | Corrected the demo config: `node.source` takes `gnodev` or `testnet`, so `source = "onyx-1"` failed validation in both `check` and `publish` (A23). The live config now uses `source = "testnet"` with `chain_id = "onyx-1"`. |
| 2026-12-05 | Ran the live publish: `check` measured the board's own `Publish` at 4,442,361 gas (pass, 20,000,000 budget), `publish` landed at height 1643233 with 4,363,399 gas and 2,227 bytes, and the board lists the entry with sha256:0943cbd3... (A24 covers the gnoweb lag and the base64 query data). |
| 2026-12-06 | A funded send needs the chain's block gas price as a fee: 1ugnot per 1000 gas, so a 2,000,000 gas transaction needs 2000ugnot. A 1000ugnot fee was rejected with `insufficient fees`. With 5000ugnot paid, a second local key published to the board and it listed two rows with distinct publishers and hashes, which proves `Publisher` is the caller (2.8). The two runs measured 4,442,330 and 4,455,602 gas, another signer difference. | agent |
