# Spike S1: measurement output

Status: S1a (local `gnodev`) is done as of 2026-12-03, so D1 is confirmed for
the local source. S1b (testnet parity) has not run: it needs a funded key on the
current testnet, which is roadmap task 0.3 and 0.5b.

Toolchain: Go 1.23.4, and gno, gnokey, gnodev v1.8.1 on Linux.

## Setup

- Realm `gno.land/r/myname/myrealm` is the getting-started counter, copied into
  a temp directory outside the repo:
  ```
  package myrealm

  import "strconv"

  var count int

  func Increment(_ realm) int {
  	count++
  	return count
  }

  func Render(path string) string {
  	return "Count: " + strconv.Itoa(count)
  }
  ```
- Key `alice` was created with `gnokey add -insecure-password-stdin -nobackup`.
- `gnodev .` auto-funds every key in the local keybase, no faucet needed.
  Balance was `10000000000000ugnot`.
- `gnodev .` reported `node is ready` with gnoweb on `http://127.0.0.1:8888`
  and RPC on `http://127.0.0.1:26657`.
- `GNOROOT` points at a v1.8.1 source checkout, as `AGENTS.md` requires for
  the precompiled binaries.

## Command

```
gnokey maketx call \
  -pkgpath gno.land/r/myname/myrealm -func Increment \
  -gas-fee 1000000ugnot -gas-wanted 1000000000 \
  -chainid dev -remote http://localhost:26657 \
  -simulate only -insecure-password-stdin alice
```

## Runs

All three runs printed the same receipt:

```
(1 int)

OK!
GAS WANTED: 1000000000
GAS USED:   1678077
HEIGHT:     0
STORAGE DELTA:  10 bytes
STORAGE FEE:    1000ugnot
TOTAL TX COST:  1001000ugnot
INFO:       estimated gas usage: 1678077 (suggested, with 5% margin: 1761981), gas fee: 1762ugnot, current gas price: 1ugnot/1000gas
TX HASH:
```

| Run | GAS USED | STORAGE DELTA | STORAGE FEE | TOTAL TX COST |
|-----|----------|---------------|-------------|---------------|
| 1 | 1678077 | 10 bytes | 1000ugnot | 1001000ugnot |
| 2 | 1678077 | 10 bytes | 1000ugnot | 1001000ugnot |
| 3 | 1678077 | 10 bytes | 1000ugnot | 1001000ugnot |

## Checks

- State did not change. `gnokey query vm/qrender -data "gno.land/r/myname/myrealm:"`
  still returns `Count: 0` after all three runs.
- The account did not change either. `auth/accounts` still shows
  `account_number 0` and `sequence 0`, with the same balance.
- `HEIGHT: 0` and the empty `TX HASH` match what the docs say about simulate
  only: no execution on chain and no sequence increment.
- `Enter password.` is printed to stdout, so the parser must ignore it.
- The storage fee confirms the documented 100ugnot per stored byte: 1000ugnot
  for 10 bytes.
- A failing call was not tried in this spike; that is roadmap 1.5.

## Args and attached coins

`Add(5)` used 1687932 gas on three identical runs, distinct from the 1678077
of `Increment` with no args. A budget per function cannot work; the named
scenario is the unit (D7).

`Increment` with `-send 10ugnot` failed with `coins were sent but the called
function never read them` (`UnobservedSendError`). Simulate only still printed
`GAS USED 1967213` and `HEIGHT: 0`, and the exit code was 1. A failed call is
recorded as `failed` with its gas, never dropped.

## Fixtures

Recorded from the runs above, with the tool version in the first line:

| File | Scenario | Gas | Status |
|------|----------|-----|--------|
| `testdata/gnokey/increment.txt` | `Increment`, no args, realm without `Add` | 1678077 | pass |
| `testdata/gnokey/args-add.txt` | `Add(5)`, realm with `Add` | 1687932 | pass |
| `testdata/gnokey/send-failed.txt` | `Increment` with `-send 10ugnot`, realm without `Add` | 1967213 | failed |

The parser and its tests read these files, so a change in gnokey output shows
up as a failing test after a re-record.

## Realm version sensitivity

The same `Increment`, with the same stored count, cost 1678077 in a realm with
only `Increment` and `Render`, and 1687216 in a realm that also had `Add`.
`Increment`'s source did not change. The realm code is part of the measured
state, so a fixture and any comparison must record the realm version, and two
numbers from different realm versions are not comparable.

The fixtures split across two realm versions: `increment.txt` and
`send-failed.txt` came from the realm with only `Increment` and `Render`;
`args-add.txt` came from the realm that also has `Add`.

## Live run through the tool

The opt-in test `TestLiveMeasureMatchesFixture` is self-contained from a clean
checkout: it starts its own `gnodev` on `testdata/live-realm` (the fixture's
realm version), in a temporary `GNOHOME`, on a free RPC port with `-no-web`,
creates a key with a random passphrase, waits for a bank query, then runs the
call through the real OS runner. It matched the fixture within 0.1 percent on
gas: 1678077 gas with one key and 1678153 with two others, 10 bytes and
1000ugnot, pass, in about 3 seconds. The ante handler charges tx size at 10
gas per byte (a memo of 10 bytes added 90 gas after the first) and signature
verification at a constant, and neither explains 76, so the exact line item is
not pinned. Committing a key would make the match exact but breaks D9, so the
live test now compares two same-key runs exactly, checks the storage delta
and fee exactly, and fails above a 1,678,200 gas budget (the fixture gas plus
the observed signer spread); the fixture gas is a reference, not a target.

The test is skipped unless `REALMBUDGET_LIVE=1`, and when gnodev or gnokey is
not installed. The passphrase is generated in the test and fed to gnokey through
a test-only stdin wrapper, never through config (D9, D11).

## Decision D1

Confirmed for local `gnodev`: gas, storage delta and storage fee per call can be
read from a script, and three runs are byte-identical.

Not confirmed: testnet parity (assumption A3). The docs list staging, testnet
`pearl-1` (`https://rpc.pearl.testnets.gno.land:443`) and betanet. The `onyx-1`
name in the earlier assumption notes was wrong. A parity run needs a funded key,
which needs the faucet, so it is roadmap 0.3 and 0.5b.

## Gate G1

Passed early on the local source on 2026-12-03. The testnet part stays open as
0.5b. It does not block starting measure work (1.4), because every report
records its source and reports are never compared across sources.
