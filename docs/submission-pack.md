# Submission pack

Everything the Gnome Tavern submission needs, in the order the form asks for
it, plus what is still missing. The hackathon page (checked 2026-12-05) asks
for a public code repository link, a demo video, a live deployment on the
testnet, a README and a short description. Judging: technical quality 40%,
user appeal 20%, creativity 20%, documentation and demo 20%. Submissions
close 2026-12-18 01:00 UTC.

## State, verified 2026-12-05

| Item | State |
|------|-------|
| Public repository | yes, `https://github.com/Tollcraft/RealmBudget`, public, Apache 2.0 |
| README | yes, honest status, quickstart, checklist |
| Genuine Gno component | `gno/p/costreport` and `gno/r/budgetboard` |
| Live testnet deployment | **missing**, the only blocker |
| Demo video | script ready in `docs/demo-script.md`, recording needs the live deploy |
| Short description | in the README checklist |
| X post | drafts below, post after the deploy |

The repository scan on 2026-12-05 found no key material in history; the only
`mnemonic` hit is the docs commit that discusses keys. The funded key lives
on the owner's machine and is never in this repo.

The whole publish loop was proven on a local `gnodev`: `deploy.sh` deployed
both paths, `check` measured the board's own `Publish` at 4,383,448 gas,
`publish` returned `ok`, and the board listed the entry with its hash. The
live run is the same commands with `onyx-1` in the config.

## What the owner does

1. **Deploy on the testnet.** On the machine that holds `mykey`:

   ```sh
   ./scripts/deploy.sh --chain-id onyx-1 \
     --remote https://rpc.onyx.testnets.gno.land:443 --key mykey
   ```

   Send back the three printed lines (`package:`, `realm:`, `board:`). I will
   verify the board from the RPC endpoint, add the links to the README, tick
   ROADMAP 2.5b and 2.6b, and re-run the end-to-end publish against the
   live board.

2. **Record the video.** Follow `docs/demo-script.md`, upload it, and send
   the link. I need the link for the README, the form and the roadmap.

3. **Post on X.** Use a draft below after the deploy, with the live board
   link. Tag `@_gnoland`. Send the post URL; it is for visibility, not a
   form field.

4. **Submit the BUIDL.** Copy the text below into the form, with the repo,
   the video and the board link. Then send the submission URL so I can log
   it and tick ROADMAP 4.3.

## BUIDL form answers

Name: `RealmBudget`

Short description (one line, the README uses the same):

> A cost-regression tool for Gno realms: budget gas per call, catch
> regressions, publish the numbers to an on-chain board.

Full description:

```markdown
RealmBudget is a cost-regression toolkit for Gno realms. A realm's gas cost
depends on its stored state and its arguments, so a change that looks harmless
can charge every caller more. RealmBudget makes that cost visible before it
ships.

You write a scenario file: the realm path, a node, a key, and one call per
entry with optional arguments, attached coins, setup calls and a gas budget.
`realmbudget check` runs each call with `gnokey maketx call -simulate only`,
parses GAS USED, STORAGE DELTA and STORAGE FEE, and compares them with the
budget. A call over budget fails the check. The report is canonical JSON with
a SHA-256 hash, and the same content prints as text or Markdown. Lint rules
run alongside and catch costly patterns with measured evidence: a pattern
only ships if its fix measurably saves gas.

`realmbudget publish` sends the per-function numbers and the report hash to
the budgetboard realm on chain. One entry per realm and publisher, no
history, no admin. The full report stays in your repository; the hash lets a
reader tie the on-chain numbers to it without paying chain storage for the
whole report.

Built in Go plus Gno v1.8.1. The package and realm are deployed in the
deployer's namespace by `scripts/deploy.sh`, which stages copies, rewrites
module paths and skips what is already live. Every Gno fact in the
repository was checked by running it and is recorded in
`docs/assumptions.md`; the decision log is in `ARCHITECTURE.md`.

Repo: https://github.com/Tollcraft/RealmBudget
Board: <board URL>
Video: <video URL>

Known limits: the board is a latest-value board, not a history or a ranking;
the tool cannot measure non-crossing functions; simulated gas differs with the
signing key, so the live test compares same-key runs and keeps a budget
derived from the coldest keys.
```

Repository: `https://github.com/Tollcraft/RealmBudget`

Demo video: `<video URL>`

Live deployment: `<board URL>`, package
`gno.land/p/<deployer>/costreport`, realm
`gno.land/r/<deployer>/budgetboard`.

Tags: Gno, Go, Smart Contracts, Developer Tools, Testing, Gas.

## X post drafts

Use one, with the board link filled in, after the deploy. Attach a screenshot
of the board or a 30 second clip.

Draft A:

```
RealmBudget: a cost-regression toolkit for Gno realms.

Budget gas per call, catch a regression before it ships, publish the numbers to an on-chain board.

Live on Onyx: <board URL>
Code: https://github.com/Tollcraft/RealmBudget

Built for the Gnome Tavern hackathon @_gnoland
```

Draft B, shorter:

```
A change that looks harmless can raise gas for every caller.

RealmBudget measures each call, fails on a budget, and publishes the hash on chain.

Board: <board URL>
Code: https://github.com/Tollcraft/RealmBudget

Gnome Tavern @_gnoland
```

Do not write "Gno" as a prefix of the project name; the hackathon rules
forbid implying an official connection, and the repo already says so.

## Checklist mapping

| Requirement | Where it is | State |
|-------------|-------------|-------|
| Public repository link | GitHub, `Tollcraft/RealmBudget` | done |
| Demo video | `docs/demo-script.md` | script done, recording pending |
| Live testnet deployment with link | `scripts/deploy.sh` | **pending**, needs `mykey` |
| Genuine Gno component | `gno/p/costreport`, `gno/r/budgetboard` | code done, deploy pending |
| README | `README.md` | done, updated after the deploy |
| Short description | this file, README checklist | done |
| Name without a "Gno" prefix | `RealmBudget` | done |

## After the form is submitted

- Keep the board reachable until 2026-12-21; if the testnet resets, redeploy
  and update the form link (ROADMAP 5.1).
- If selected, KYC by 2026-12-22 and a wallet address for the GNOT payout.
- Then continue the roadmap: 2.8 two-key attribution, 3.1 quickstart on a
  fresh machine, 3.9 the `v0.1.0` tag.
