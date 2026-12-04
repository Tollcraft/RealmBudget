# Third-party realm measurements

Roadmap 3.2 asks for at least three third-party realms. The realm that
counts here must load without `-extra-root`, so it imports only standard
library packages; that makes the measurement reproducible on a plain
`gnodev`. Three attempts are recorded.

Gno's `demo/counter` is not counted: it is Gno's own demo realm, so it does
not meet the third-party requirement.

## Attempt 1: `gno.land/r/nt/commondao/v0` (unauthorized, not counted)

This common DAO realm comes from the Gno source checkout at
`examples/gno.land/r/nt/commondao/v0`. It has public calls such as `New`,
`Invite`, `Vote` and `SetListed`.

Started without extra roots, it failed to load:

```
Node  E unable to deliver tx err="invalid gno package; type check failed"
```

`gnodev local -extra-root "$GNOROOT/examples"` fixed the load, and the
query then answered with `# Common DAO`. Its `New` call ran and reported
11,823,575 gas, but returned:

```
Data: unauthorized
```

`New` requires an invite held by a user caller, and the test key has none.
That gas number is not a successful measurement, so this attempt does not
count.

## Attempt 2: `gno.land/r/berty/social` (needs extra roots, not counted)

This is Gnoverse's dSocial realm, cloned from
`https://github.com/gnoverse/dsocial`, with module path
`gno.land/r/berty/social` and public write calls such as `PostMessage`,
`PostReply`, `Follow` and `RefreshHomePosts`.

It imports `p/moul/txlink/v0`, `p/nt/bptree/v0`, `p/nt/markdown/sanitize/v0`,
`p/nt/ufmt/v0` and `r/sys/users`, so it does not load on its own. With both
roots it worked:

```sh
git clone --depth 1 https://github.com/gnoverse/dsocial /tmp/dsocial
gnodev local -home /tmp/ds/home -no-web \
  -node-rpc-listener 127.0.0.1:26780 \
  -extra-root "$GNOROOT/examples" -extra-root /tmp/dsocial \
  /tmp/dsocial/realm
gnokey maketx call -pkgpath gno.land/r/berty/social -func PostMessage \
  -args "realmbudget gas measurement" \
  -gas-fee 1000000ugnot -gas-wanted 1000000000 -chainid dev \
  -remote http://127.0.0.1:26780 -simulate only dskey
```

The realm loaded, `vm/qrender` answered `Welcome to dSocial!`, and two
simulated calls both reported `GAS USED: 10575424`. That number is kept as
an attempted measurement, not a counted one, because the load depends on
the extra roots.

## Attempt 3: `gno.land/r/tavernledger` (measured, 2,815,835 gas)

This is xadro23's TavernLedger, a small tavern ledger realm by another
builder, cloned from `https://github.com/xadro23/tavernledger-gno`. Its
module is `gno.land/r/tavernledger`, and it imports only `strings` and
`time` from the standard library, with no `gno.land` imports.

```sh
git clone --depth 1 https://github.com/xadro23/tavernledger-gno /tmp/tavernledger
gnodev local -home /tmp/tavern/home -no-web \
  -node-rpc-listener 127.0.0.1:26781 /tmp/tavernledger
gnokey maketx call -pkgpath gno.land/r/tavernledger -func Register \
  -args "RealmBudget" \
  -gas-fee 1000000ugnot -gas-wanted 1000000000 -chainid dev \
  -remote http://127.0.0.1:26781 -simulate only tavernkey
```

It loaded with no extra roots, `vm/qrender` answered `# 🍺 TavernLedger`,
and two simulated `Register` calls both reported:

```
GAS USED:   2815835
GAS USED:   2815835
```

`Register` is a crossing write call: it stores the caller as a patron and
records the name, so it is a real state change. The number is below both our
own call and dSocial, which is what a small stdlib-only realm should cost.

## Status

1 of 3 measured with a valid call that loads without `-extra-root`
(TavernLedger), 2 attempts kept as attempts (common DAO unauthorized,
dSocial needs extra roots). The next attempts should use two more
stdlib-only realms by other builders.
