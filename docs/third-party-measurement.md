# Third-party realm measurement

Roadmap 3.2 asks for at least three third-party realms. This is the first
attempt, recorded as it happened.

## Realm

`gno.land/r/nt/commondao/v0`, the common DAO realm by `nt`, taken from the Gno
source checkout at `examples/gno.land/r/nt/commondao/v0`. It is a real realm
with public calls such as `New`, `Vote`, `SetListed` and `Execute`.

## Command

```sh
gnodev local -home /tmp/third-party/home -no-web \
  -node-rpc-listener 127.0.0.1:26772 \
  "$GNOROOT/examples/gno.land/r/nt/commondao/v0"
gnokey query vm/qrender -data "gno.land/r/nt/commondao/v0:" \
  -remote http://127.0.0.1:26772
```

## What happened

The node started and answered bank queries. The realm did not load:

```
Data: vm.InvalidPkgPathError{...} package not found: gno.land/r/nt/commondao/v0
Node  E unable to deliver tx err="invalid gno package; type check failed"
```

The node log shows the package failing its type check while gnodev tries to
deliver it. The realm imports packages outside its own directory, and they are
not present in the temporary workspace, so the load stops before any call can
be measured. No gas number was produced.

## What this means

A third-party realm is not always a directory that loads on its own. Before a
realm can be measured, the tool needs its dependencies available locally, or a
gnodev flag that fetches them from the chain. That is roadmap 2.x work, and it
is now the blocker for 3.2. The next attempt should either use a self-contained
third-party realm or add dependency fetching, then record the same three
sections with real numbers.
