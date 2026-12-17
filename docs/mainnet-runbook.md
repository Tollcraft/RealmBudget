# Mainnet runbook

The hackathon asks for two deployments: a testnet one and a mainnet one, with
the mainnet link at the top of the build's Details field. The testnet deployment
is live on `onyx-1`. This file is the mainnet path, and it is the one item that
can disqualify the entry if it is missing.

## Facts checked on 2026-12-12

| Fact | Value | How it was checked |
|------|-------|--------------------|
| Chain ID | `gnoland-1` (mainnet) | `https://docs.gno.land/resources/gnoland-networks` |
| RPC | `https://rpc.gno.land:443` | same page, and `curl https://rpc.gno.land:443/status` answered |
| Live since | 2026-09-12, a fresh chain, not a fork | GitHub release `chain/mainnet` |
| Faucet | none | the docs say balances come from the independence-day allocation |
| Transfers | open: GovDAO proposal #4, "Proposal to unlock the transfer of ugnot", is ACCEPTED and sets `bank:p:restricted_denoms` | read back from `gno.land/r/gov/dao:4` on 2026-12-12 |
| Code submission | `code_submission_policy = "inert"`: `addpkg` parks the package until the gpao oracle approves it, usually in seconds | `misc/deployments/mainnet.gno.land/README.md` and `gnolang/gno#6113` |
| Gas price | `1000` gas per `1ugnot` (0.001 ugnot per gas) | `abci_query` on `auth/gasprice` |
| Storage deposit | `100ugnot` per byte by default | `https://docs.gno.land/resources/storage-deposit` |
| Owner key balance | 0 GNOT | `abci_query` on `bank/balances/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2` returned an empty string |

## How to get GNOT

Transfers are open, so a normal exchange withdrawal to `g12z3824...` works.
Withdrawal fees are large next to the 10 GNOT needed, so buy 40 to 50 GNOT
(about 3 to 5 dollars at the sale floor of 0.0645 dollars) and keep the rest.

| Route | Network to pick | Withdrawal state, checked 2026-12-12 |
|-------|-----------------|--------------------------------------|
| Kraken | `GNO.LAND` | fee about 23 GNOT, minimum about 25 GNOT |
| KuCoin | `GNOT` | fee about 20 GNOT, minimum about 40 GNOT, active |
| MEXC | `GNOLAND` | withdrawal disabled |
| HTX | `GNOT` | withdrawal disabled |

Send the minimum first, confirm it with the balance query in step 1, then move
the rest. A wrong network loses the coins.

If buying is not possible in time, ask in the Gno.land Discord
(`discord.gg/S8nKUqwkPn`) or the hackathon channel for a small transfer. An
Ecosystem Treasury grant through GovDAO needs a proposal and a vote, which is
slower than the deadline.

## Code submission on mainnet

`gnoland-1` runs `code_submission_policy = "inert"`. `addpkg` returns success
but parks the bytes until an approver sends `MsgEnablePackage`. The gpao oracle
(`g1yaaa6r...`) approves after about 920 blocks, about 92 minutes: on 2026-12-17
five packages enabled in one window waited 921 to 1814 blocks from submit to
enable (A29). So a 404 right after the deploy is normal, not a failure. Check
`vm/qpkgmeta_json` for the path; `inert` with `waiting for a package approver to
enable it` means parked and fine. A refusal or a long wait is the case to raise
on Discord.

So a success receipt is not a live realm. `scripts/deploy.sh` retries the render
query for 45 seconds, then reads `vm/qpkgmeta_json`, and when the state is
`inert` it prints "parked and waits for the approvals oracle" and exits 0.
`scripts/mainnet-preflight.sh --deploy` polls the realm for 90 seconds after
the deploy and then reports the same parked state with exit 0. A parked realm
is a good deploy. On 2026-12-17 the deploy printed that parked message and the
on-chain state read `waiting for a package approver to enable it`. If the page
still says not found after about 90 minutes, check `vm/qinertpaths` and ask on
Discord before writing the link into the submission.

## Cost estimate

Sizes are the measured deploy sizes from the `onyx-1` run, because the same
bytes go on chain.

| Item | Size or gas | Cost on mainnet |
|------|-------------|-----------------|
| `costreport` package deposit | 7,149 bytes | 714,900ugnot (0.71 GNOT) |
| `budgetboard` realm deposit | 8,777 bytes | 877,700ugnot (0.88 GNOT) |
| Both deploy transactions | 20,722,950 gas measured on 2026-12-12 | 0.02 GNOT at the floor price |
| One publish row | 2,227 bytes, plus the gas | 0.22 GNOT deposit, plus the fee |
| **To be live with one row** | | **about 2 GNOT** |

Two fee defaults matter here. At the mainnet gas price of 1000 gas per 1ugnot,
a 20,000,000 gas deploy needs 20,000ugnot and an 80,000,000 gas publish needs
80,000ugnot. Since 2026-12-17 both `scripts/deploy.sh` and `internal/publish`
default to 100,000ugnot, which is 25% headroom over the publish floor. Earlier
defaults were 1,000,000ugnot, which cost 1 GNOT per transaction on top of the
deposit. The mainnet deploy on 2026-12-17 passed the smaller fee explicitly:

```sh
./scripts/deploy.sh --chain-id gnoland-1 --remote https://rpc.gno.land:443 \
  --key mykey --gas-wanted 20000000 --gas-fee 100000ugnot
```

That is five times the floor price, which is enough headroom without paying one
GNOT per deploy.

Buy or receive 10 GNOT. That covers the deploys, three publishes, and a second
attempt if a transaction fails.

## Steps

1. Fund the key. There is no faucet, so the GNOT has to be bought on an
   exchange and withdrawn to `g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2`, or
   transferred from a wallet that already holds GNOT. Confirm it arrived:

   ```sh
   curl -s 'https://rpc.gno.land:443/abci_query?path=%22bank/balances/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2%22'
   ```

   The `Data` field is base64. A funded account decodes to a balance such as
   `"10000000ugnot"`. An empty string means zero.

2. Run the preflight and the deploy in one command. It checks the balance, the
   chain version and the deploy paths, then deploys and waits for the oracle to
   enable the package:

   ```sh
   ./scripts/mainnet-preflight.sh --key mykey --deploy
   ```

   Run it without `--deploy` first to see the checks only. It exits 1 when a
   check fails, so it cannot deploy an unfunded key by accident. The raw deploy
   is still `scripts/deploy.sh --chain-id gnoland-1 --remote
   https://rpc.gno.land:443 --key mykey --gas-wanted 20000000 --gas-fee
   100000ugnot`, which the preflight prints when it passes.

   The script reads the deployer address from the key, deploys `costreport`
   first, then `budgetboard`, and finishes with a render query.

3. Check the two pages open:

   - `https://gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard`
   - `https://gno.land/p/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/costreport`

   They were 404 before the deploy; a 200 with the board heading means the
   realm is live. If `addpkg` fails on an unknown stdlib, the mainnet binaries
   are newer than the local `gno` v1.8.1 build. Install the latest release
   binaries and retry; the realm code itself has no version-specific features.

4. Measure and publish the board's own `Publish` on mainnet. Wait for the
   realm to answer 200 first. The repo carries `mainnet.toml` for this step.
   The runbook's first snippet had only `[realm]` and `[node]`; that failed
   twice: `publish` needs `board.path`, and both commands need a `[[call]]`
   entry. The file has all five sections:

   ```toml
   [realm]
   path = "gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard"
   dir = "gno/r/budgetboard"

   [node]
   source = "mainnet"
   remote = "https://rpc.gno.land:443"
   chain_id = "gnoland-1"
   key = "mykey"

   [[call]]
   name = "Publish"
   func = "Publish"
   args = ["gno.land/r/demo/counter", "0.1.0", "mainnet", "Increment:1678077:1700000:pass", "0", "0", "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"]
   max_gas = 20000000

   [lint]
   fail_on = "never"

   [board]
   path = "gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard"
   ```

   `source = "mainnet"` is accepted since 2026-12-12 (A27). Then:

   ```sh
   realmbudget measure --config mainnet.toml --format json --output report.json \
     --insecure-password-stdin
   realmbudget publish --config mainnet.toml --report report.json \
     --insecure-password-stdin
   ```

   `--insecure-password-stdin` lets `gnokey` read the passphrase as a line
   from stdin, which is how the demo run on 2026-12-05 worked. The passphrase
   shows on screen as you type it. Keep the flag on both commands.

   Costs: the measure is a simulation, so it spends nothing. The publish uses
   `publish.DefaultGasFee`, 100,000ugnot (0.1 GNOT) since 2026-12-17, plus the
   storage deposit of about 0.22 GNOT for the row. `measure` also refuses a
   config with `send` or `setup`, so it can never broadcast or spend. The
   wallet holds enough for this.

   A row labelled `mainnet` should appear on the board. That row is the proof
   the tool works against mainnet, and it is the row a judge sees first.

   Done 2026-12-17. `measure` reported 4,442,991 gas and hash
   `sha256:e8f2d286...`. `publish` landed at height 2341770: 4,367,484 gas,
   storage 2,227 bytes, storage fee 222,700ugnot, gas fee 100,000ugnot, total
   322,700ugnot. The board page shows the row with source `mainnet` (A34).

   For more than the proof row, run the showcase script from the repo root:

   ```sh
   ./scripts/mainnet-showcase.sh
   ```

   It asks for the `mykey` passphrase once, then measures and publishes six
   rows: the board's own realm with `Publish`, three live mainnet realms with
   crossing calls (`gov/dao` `Render`, Six Bells `Render`, `demo/profile`
   `SetStringField`), and two third-party realms (TavernLedger and RealmProof)
   measured from source on a throwaway `gnodev`. The configs are `mainnet.toml`
   and `examples/mainnet/*.toml`. Each publish costs about 0.32 GNOT (storage
   deposit plus fee), so all six cost about 1.9 GNOT.    A failed measurement is
   skipped and does not stop the other rows.

   The 2026-12-17 run published all six rows: `Publish` at height 2343959
   (`sha256:aa135a6e...`), `gov/dao` `Render` at 2343962
   (`sha256:262ae6f0...`), Six Bells `Render` at 2343963 (`sha256:a5d5f24c...`),
   `demo/profile` `SetStringField` at 2343966 (`sha256:b153637d...`),
   TavernLedger `Register` at 2343969 (`sha256:76a9a218...`) and RealmProof
   `RegisterEvidence` at 2343975 (`sha256:a2c1e8f0...`).

   Only a crossing function can be called by a transaction, so `measure` can
   read only functions that declare `cur realm`. `gnoland/blog`,
   `gnops/valopers` and `sys/params` expose `Render(path string)` without
   `cur realm`; the node refuses that call, and the showcase leaves those
   realms out. `gov/dao` and Six Bells declare `Render(cur realm, ...)` and
   can be measured.

5. Add these two lines at the top of the Details field, in this exact form
   (organizer update, 2026-12-11):

   ```
   Mainnet deployment link: https://gno.land/r/<deployer>/budgetboard
   Mainnet realm or package path: gno.land/r/<deployer>/budgetboard
   ```

   Save before 2026-12-18 01:00 UTC. Then add the same link to `README.md`
   under `## Live`, and replace the pending row in the checklist.

   Deploy with the same key that deployed on testnet. The organizer payment went
   to the testnet deployer address, one payment per address, and judges read the
   mainnet deployment as the final version.

## What can go wrong

- **No funds.** The only hard blocker. Nothing in the repository can fix it.
- **Chain version drift.** Mainnet upgrades on a schedule. A deploy failure
  with an unknown stdlib means the local toolchain is older than the chain.
- **A failed transaction still costs its fee.** Gas is not refunded.
- **The deposit is per package, not per transaction.** Redeploying under a new
  path pays the deposit again. Deploy once, then publish.
- **The deployed bytes predate the 2026-12-17 label cap.** The mainnet and
  testnet deployments were built before `costreport.Validate` capped `Source`
  and `ToolVersion`. Public packages are immutable, so those paths keep the old
  validation, and their detail page scans every row instead of using the
  repo's per-realm index. The repo and its tests carry both changes for any
  new deploy.
- **A second publish from the same key overwrites the row.** That is intended;
  the board keeps the latest entry per realm and publisher.

## After the deploy

- Keep the links working until 2026-12-21 (ROADMAP 5.1). Mainnet does not
  reset, so this is less urgent than on the testnet.
- If a prize is won, the retention plan in ROADMAP 5.3 needs real users, not
  team wallets. The mainnet board is the natural place to point them.
