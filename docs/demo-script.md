# Demo script

Runtime: 1:09 (the hackathon allows up to three minutes). The video shows a
cost regression caught and fixed, a real measurement against the deployed
board, a publish, and the entry on the live board.

The shipped film is `site/assets/realmbudget-demo.mp4` (1:09, 1920x1080,
30 fps, narrated), rendered frame by frame with `video/demo.py` from this shot
list. The cut is timed to seven ElevenLabs narration clips, so no shot holds
on a frozen screen. It replays the 2026-12-05 `onyx-1` session, so the live
numbers below are the ones on screen; the terminal chrome marks the chain and
the date.

## Pacing

The cut is timed to the narration: each shot lasts its clip plus a 1.5 s tail.
The longest static hold is 6 s on the board, and every other hold is 2 to
4.5 s. The earlier 2:48 cut held up to 33 s on a frozen screen, which is why
it was re-cut.

The commands below were run on 2026-12-05. The lint, check and publish steps
ran end to end on a local `gnodev`, and the deploy ran on `onyx-1`; the live
publish is the step to prove while recording. Live gas will differ from the
local numbers below, so read the numbers off the screen instead of promising
a figure.

## Pre-flight, once, before recording

1. The deploy already ran from the machine that holds `mykey` on 2026-12-05:
   the realm landed at height 1643001 with 10,012,313 gas and the package was
   already live. The board is at
   https://onyx.testnets.gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard
   and holds one entry from the deployer. On a re-run both paths are reported
   as already live and skipped:

   ```sh
   ./scripts/deploy.sh --chain-id onyx-1 \
     --remote https://rpc.onyx.testnets.gno.land:443 --key mykey
   ```

2. Set up the shell. Use a clean terminal, a large font, and no keybase or
   passphrase on screen:

   ```sh
   export PATH=$HOME/.local/bin:$HOME/.local/go/bin:$HOME/.gno/bin:$PATH
   ADDR=$(gnokey list | sed -n 's/.*addr: \(g1[0-9a-z]*\).*/\1/p' | head -n1)
   go build -o /tmp/realmbudget ./cmd/realmbudget
   ```

3. Create the config the video uses. It measures the board's own `Publish`,
   which is the one crossing function that is live:

   ```sh
   cat > /tmp/live.toml <<EOF
   [realm]
   path = "gno.land/r/$ADDR/budgetboard"
   dir = "gno/r/budgetboard"

   [node]
   source = "testnet"
   remote = "https://rpc.onyx.testnets.gno.land:443"
   chain_id = "onyx-1"
   key = "mykey"

   [[call]]
   name = "Publish"
   func = "Publish"
   args = ["gno.land/r/demo/counter", "0.1.0", "onyx-1", "Increment:1678077:1700000:pass", "0", "0", "sha256:$(printf 'a%.0s' {1..64})"]
   max_gas = 20000000

   [lint]
   fail_on = "never"

   [board]
   path = "gno.land/r/$ADDR/budgetboard"
   EOF
   ```

   The seven `Publish` arguments are a well-formed payload for the call
   being measured; the numbers in it are labels, not the report you publish.

4. Do one warm run of every command below so the video has no surprises.

## Shots

| Shot | Time | On screen | Say |
|------|------|-----------|-----|
| 1 | 0:00 to 0:09 | Title card: wordmark, tagline, the three tiers, repo and board URLs | "A change that looks harmless can raise what every caller pays. RealmBudget catches it before it ships." |
| 2 | 0:09 to 0:22 | `cd`, `./scripts/check-env.sh`, then the bad lint with RB005 and `exit 1` | "First, the environment. Then a Render that pages nothing. RealmBudget measures gas per call, holds each function to a budget, and lints for the patterns that quietly cost more." |
| 3 | 0:22 to 0:34 | The `diff -u`, the bounded loop, then the clean lint `exit 0` | "The fix bounds the page at ten items. The same change saved one hundred forty-four thousand five hundred ten gas over two hundred items, and that measurement is in the repo." |
| 4 | 0:34 to 0:44 | `check --format json` against `onyx-1`, the full report hash, `pass` | "Now the deployed board measures its own Publish on the Onyx testnet. It passes a twenty million gas budget, and the report is hashed." |
| 5 | 0:44 to 0:53 | `publish`, the `ok`, gas used, height, storage and tx hash, then the published hash | "Publishing sends the per-function numbers and the hash, not the full report. The chain keeps one row per realm and publisher." |
| 6 | 0:53 to 1:03 | Browser at the live board URL, the row, and the detail strip with the full hash | "Here is the entry, from this publisher and this realm. Anyone can re-hash the report and check it without paying for the full report." |
| 7 | 1:03 to 1:09 | Wordmark, repo URL and board URL | "Code and board links are in the description." |

Commands for shots 2 to 5:

```sh
# Shot 2: the regression is caught. Exit 1 with one RB005 finding.
/tmp/realmbudget lint --config examples/realmbudget.toml

# Shot 3: the fix, then a clean lint. Exit 0.
diff -u examples/sample-realm-bad/realm.gno examples/sample-realm-good/realm.gno
/tmp/realmbudget lint --config examples/realmbudget.toml examples/sample-realm-good

# Shot 4: measure Publish on the live board. Exit 0 with one pass line.
/tmp/realmbudget check --config /tmp/live.toml --format json \
  --insecure-password-stdin > /tmp/report.json
cat /tmp/report.json

# Shot 5: publish that report. Prints "ok" and the published hash.
/tmp/realmbudget publish --config /tmp/live.toml --report /tmp/report.json \
  --insecure-password-stdin
```

Local reference output, recorded 2026-12-05 on a local `gnodev`:

```
examples/sample-realm-bad/realm.gno:9: RB005: Render ranges over all package state without paging (fix: limit Render output to a page of the collection)
lint bad exit=1
lint good exit=0
{"calls":[{"func":"Publish","gas":4383448,"max_gas":6000000,"name":"Publish","status":"pass"}],"hash":"sha256:d7c4...","realm":"gno.land/r/<deployer>/budgetboard","schema":1,"source":"gnodev","tool_version":"0.1.0"}
published gno.land/r/<deployer>/budgetboard to gno.land/r/<deployer>/budgetboard (sha256:d7c4...)
```

Live run, 2026-12-05, against `onyx-1`:

```
check: {"calls":[{"func":"Publish","gas":4442361,"max_gas":20000000,"name":"Publish","status":"pass"}],"hash":"sha256:0943cbd3...","source":"testnet","tool_version":"0.1.0"}
publish: ("ok" string)
         GAS USED 4,363,399, HEIGHT 1643233
         STORAGE DELTA 2,227 bytes, STORAGE FEE 222,700ugnot
         TX HASH n0LISI0kPkgK/zyXsVVIRNbLHN1llW+F3qhY79crOg8=
published ... (sha256:0943cbd35ba71c921ccc5356887cad1e12a5ede3a572f6bf8c9fac0115b72725)
```

The RPC render query listed one row. The gnoweb page still showed 0 entries
when it was fetched right after the publish (A24). Re-running `publish` from
the same key overwrites that row, because the board keeps the latest entry
per realm and publisher, so a second take does not add a second row.

If the live call comes out `over` because the testnet base cost is higher
than the local one, raise `max_gas` in `/tmp/live.toml`, re-run shot 4, and say
on camera that the budget was set too low for this chain.

The live board row then reads:

```
| Realm | Publisher | Source | Functions | Hash |
|-------|-----------|--------|-----------|------|
| gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard | g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2 | testnet | 1 | sha256:0943cbd3... |
```

## If the testnet is down or the live run misbehaves

Record the same loop against a local chain instead, and say in the video that
it is a local chain:

```sh
export GNOHOME=/tmp/demo-home
gnokey add -insecure-password-stdin -nobackup demo
gnodev local -home "$GNOHOME" -no-web -node-rpc-listener 127.0.0.1:26790 testdata/live-realm &
./scripts/deploy.sh --chain-id dev --remote http://127.0.0.1:26790 --key demo
```

Use the same `/tmp/live.toml` with `source = "gnodev"`,
`remote = "http://127.0.0.1:26790"`, `chain_id = "dev"` and `key = "demo"`.

The local deploy printed, on 2026-12-05: `costreport` at 8,492,736 gas and
7,149 bytes, `budgetboard` at 11,688,061 gas and 8,777 bytes.

## Recording notes

- 1920x1080, terminal font 16 or larger, prompt visible, no secrets.
- Type the passphrase, do not paste it, and keep it off screen.
- Upload as an unlisted YouTube video (or Loom), then put the link in the
  README checklist, `docs/submission-pack.md` and the BUIDL form.
- Keep the video under three minutes; the hackathon asks for a demo video, not
  a long walkthrough.
