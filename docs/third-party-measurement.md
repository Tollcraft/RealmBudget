# Third-party realm measurements

Roadmap 3.2 asks for at least three third-party realms. A realm counts
only if it is from another builder, imports only standard library packages,
and loads on a plain `gnodev` without `-extra-root`. Three realms meet
that and are measured below; two more attempts are kept for the record.

Gno's `demo/counter` is not counted: it is Gno's own demo realm, so it
does not meet the third-party requirement.

## Counted 1: `gno.land/r/tavernledger` (2,815,835 gas)

xadro23's TavernLedger, from `https://github.com/xadro23/tavernledger-gno`.
It imports `strings` and `time` only.

```sh
git clone --depth 1 https://github.com/xadro23/tavernledger-gno /tmp/tavernledger
gnodev local -home /tmp/tavern/home -no-web \
  -node-rpc-listener 127.0.0.1:26781 /tmp/tavernledger
gnokey maketx call -pkgpath gno.land/r/tavernledger -func Register \
  -args "RealmBudget" -gas-fee 1000000ugnot -gas-wanted 1000000000 \
  -chainid dev -remote http://127.0.0.1:26781 -simulate only tavernkey
```

It loaded, `vm/qrender` answered `# 🍺 TavernLedger`, and two `Register`
calls both reported `GAS USED: 2815835`. `Register` is a crossing write
call that stores the caller as a patron.

## Counted 2: `gno.land/r/nym-tavernquest777/tavernquests` (3,046,517 gas)

miftaqun's TavernQuests, from
`https://github.com/miftaqun/tavern-quest-board`. It imports `chain`,
`chain/banker`, `chain/runtime`, `chain/runtime/unsafe`, `strconv` and
`strings`, all standard library packages.

```sh
git clone --depth 1 https://github.com/miftaqun/tavern-quest-board /tmp/tavernquests
gnodev local -home /tmp/quest/home -no-web \
  -node-rpc-listener 127.0.0.1:26783 /tmp/tavernquests/tavernquests
gnokey maketx call -pkgpath gno.land/r/nym-tavernquest777/tavernquests \
  -func PostQuest -args "Gas measurement" -args "Measure a realm call" \
  -args "10" -send 1000000ugnot -gas-fee 1000000ugnot \
  -gas-wanted 1000000000 -chainid dev -remote http://127.0.0.1:26783 \
  -simulate only questkey
```

It loaded, `vm/qrender` answered `# The Tavern Quest Board`, and two
`PostQuest` calls with a 1,000,000ugnot reward both reported
`GAS USED: 3046517`. `PostQuest` is a crossing write call that creates a
quest and escrows the attached reward in the realm.

## Counted 3: `gno.land/r/dev/verification` (2,156,385 gas)

helijunior4545-glitch's RealmProof, from
`https://github.com/helijunior4545-glitch/RealmProof`. It imports
`strconv` only.

```sh
git clone --depth 1 https://github.com/helijunior4545-glitch/RealmProof /tmp/realproof
gnodev local -home /tmp/proof/home -no-web \
  -node-rpc-listener 127.0.0.1:26782 /tmp/realproof/realms/verification
gnokey maketx call -pkgpath gno.land/r/dev/verification \
  -func RegisterEvidence -args "abababab..." \
  -gas-fee 1000000ugnot -gas-wanted 1000000000 -chainid dev \
  -remote http://127.0.0.1:26782 -simulate only proofkey
```

It loaded, `vm/qrender` answered `# RealmProof Evidence Registry`, and two
`RegisterEvidence` calls both reported `GAS USED: 2156385`. The argument
must be a 64-character lowercase hexadecimal hash; my first call used
prose and failed with `Data: internal error` at 906,832 gas, which is
recorded here as a rejected input, not a measurement.

## Attempt A: `gno.land/r/nt/commondao/v0` (unauthorized)

From the Gno source checkout at `examples/gno.land/r/nt/commondao/v0`.
Without extra roots it failed to load with a type check. With
`-extra-root "$GNOROOT/examples"` it loaded and `New` reported 11,823,575
gas but returned `Data: unauthorized` because it requires an invite. Not a
valid measurement.

## Attempt B: `gno.land/r/berty/social` (needs extra roots)

Gnoverse's dSocial, from `https://github.com/gnoverse/dsocial`. It imports
`p/moul/txlink/v0`, `p/nt/bptree/v0`, `p/nt/markdown/sanitize/v0`,
`p/nt/ufmt/v0` and `r/sys/users`, so it needs
`-extra-root "$GNOROOT/examples" -extra-root /tmp/dsocial`. It loaded and
`PostMessage` reported `GAS USED: 10575424` twice, but it does not meet
the stdlib-only and no-extra-root requirement, so it is kept as an
attempt.

## Status

3 of 3 counted, each a crossing write call that reported the same gas
twice. The three numbers span 2.16M to 3.05M gas, against 1.68M for a
count increment. The next step is roadmap 3.6, the lint rules, which reuse
these measurements as evidence.

## Reproduced 2026-12-12

All three configs now live in `examples/third-party/` and run with
`./scripts/third-party-bench.sh <name>`, which clones the source, starts a
throwaway `gnodev`, measures and writes the report. Each ran clean today:

| Realm | Call | Gas | Report hash |
|-------|------|-----|-------------|
| `gno.land/r/tavernledger` | `Register` | 2,815,835 (unchanged) | sha256:38a6557e... |
| `gno.land/r/nym-tavernquest777/tavernquests` | `PostQuest` | 3,046,517 (unchanged) | sha256:92ba317d... |
| `gno.land/r/dev/verification` | `RegisterEvidence` | 2,093,605, down from 2,156,385 | sha256:a2c1e8f0... |

The RealmProof number moved because its source changed upstream; the budget in
its config sits above the new number so a further regression still fails.

None of the three is deployed on `onyx-1` or `gnoland-1` today, so a row
published from these configs records a `gnodev` measurement of the source.
The board stores the source name with every row for exactly this reason.
