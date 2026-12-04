# Third-party realm measurements

Roadmap 3.2 asks for at least three third-party realms. Two attempts are
recorded here. The measured realm is from another builder, not this project
and not Gno's own demos.

Gno's `demo/counter` is not counted: it is Gno's own demo realm, so it does
not meet the third-party requirement.

## Attempt 1: `gno.land/r/nt/commondao/v0` (loads, call unauthorized)

This common DAO realm comes from the Gno source checkout at
`examples/gno.land/r/nt/commondao/v0`. It has public calls such as `New`,
`Invite`, `Vote` and `SetListed`.

Started without extra roots, it failed to load:

```
Node  E unable to deliver tx err="invalid gno package; type check failed"
```

`gnodev local -extra-root "$GNOROOT/examples"` fixed the load: the flag
eager-loads the workspace root, so the realm's imports are present. The
query then answered with `# Common DAO` and the realm's home page text.
Its `New` call ran and reported 11,823,575 gas, but returned:

```
Data: unauthorized
```

`New` requires an invite held by a user caller, and the test key has none.
That gas number is not a successful measurement, so this attempt does not
count.

## Attempt 2: `gno.land/r/berty/social` (measured, 10,575,424 gas)

This is Gnoverse's dSocial realm, cloned from
`https://github.com/gnoverse/dsocial`. It is a social app by another
builder, not this project and not Gno's demo. Its module path is
`gno.land/r/berty/social` and it has public write calls such as
`PostMessage`, `PostReply`, `Follow` and `RefreshHomePosts`.

It imports `p/moul/txlink/v0`, `p/nt/bptree/v0`, `p/nt/markdown/sanitize/v0`,
`p/nt/ufmt/v0` and `r/sys/users`, all present in the Gno examples tree.
Starting with both roots made the load work:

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

The realm loaded and `vm/qrender` answered `Welcome to dSocial!`. Two
simulated calls both reported:

```
GAS USED:   10575424
GAS USED:   10575424
```

That is a 10.5M gas call against 1.7M for a count increment, which is what
a real realm with stored posts costs. The call writes state, so the two
runs repeat the same simulated bytes rather than a cached second call.

## What this settled

`gnodev local` does load packages from `$GNOROOT/examples` on demand, but a
realm whose imports cross workspace roots needs `-extra-root` for the
startup load. Without it, the realm fails its type check before any call
runs. That is the missing-imports fix roadmap 2.x should build on.

## Status

1 of 3 measured with a valid write call, 1 attempted but unauthorized. The
next attempt should use another third-party realm that needs no invite, or
settle the commondao invite path without a committed key.
