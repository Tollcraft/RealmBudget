# Third-party realm measurements

Roadmap 3.2 asks for at least three third-party realms. Two attempts are
recorded here, one failed and one that ran. Both are realms outside this
project; neither is written or maintained by us.

## Attempt 1: `gno.land/r/nt/commondao/v0` (failed to load)

This common DAO realm comes from the Gno source checkout at
`examples/gno.land/r/nt/commondao/v0`. It has public calls such as `New`,
`Vote`, `SetListed` and `Execute`.

```sh
gnodev local -home /tmp/third-party/home -no-web \
  -node-rpc-listener 127.0.0.1:26772 \
  "$GNOROOT/examples/gno.land/r/nt/commondao/v0"
gnokey query vm/qrender -data "gno.land/r/nt/commondao/v0:" \
  -remote http://127.0.0.1:26772
```

The node started and answered bank queries, but the realm did not load:

```
Data: vm.InvalidPkgPathError{...} package not found: gno.land/r/nt/commondao/v0
Node  E unable to deliver tx err="invalid gno package; type check failed"
```

The realm imports packages outside its own directory, and they are not in the
temporary workspace, so it fails its type check before any call can run. No
gas number exists for it. Dependency fetching (roadmap 2.x) is the blocker.

## Attempt 2: `gno.land/r/demo/counter` (ran, 1,677,823 gas)

The counter is a small public realm from the Gno sources at
`examples/gno.land/r/demo/counter`. It imports only `strconv`, so it is
self-contained. It is not part of this project.

```sh
gnodev local -home /tmp/third/home -no-web \
  -node-rpc-listener 127.0.0.1:26774 \
  "$GNOROOT/examples/gno.land/r/demo/counter"
gnokey maketx call -pkgpath gno.land/r/demo/counter -func Increment \
  -gas-fee 1000000ugnot -gas-wanted 1000000000 -chainid dev \
  -remote http://127.0.0.1:26774 -simulate only thirdkey
```

The node loaded the realm (`vm/qrender` answered `height: 0`, `data: 0`) and
two simulated calls both reported:

```
GAS USED:   1677823
GAS USED:   1677823
```

Storage delta and fee were not read from this call; the point was to get a
real third-party gas number. The 1,677,823 is close to our own 1,678,077
figure, which suggests most of the cost is the transaction and ante path, not
the realm body. That also explains why our live check compares two runs and
uses a budget rather than a fixture number: a different realm and a different
key move the total without moving the realm's share much.

## Status

1 of 3 third-party realms measured, 1 failed to load. The next attempt
should use another self-contained realm, or add dependency fetching and retry
the common DAO.
