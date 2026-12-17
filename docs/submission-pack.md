# Submission pack

Everything the Gnome Tavern submission needs, in the order the form asks for
it, plus what is still missing. The hackathon page (checked 2026-12-05) asks
for a public code repository link, a demo video, a live deployment on the
testnet, a README and a short description. Judging: technical quality 40%,
user appeal 20%, creativity 20%, documentation and demo 20%. Submissions
close 2026-12-18 01:00 UTC.

## State, verified 2026-12-06

| Item | State |
|------|-------|
| Public repository | yes, `https://github.com/Tollcraft/RealmBudget`, public, Apache 2.0 |
| README | yes, honest status, quickstart, checklist |
| Genuine Gno component | `gno/p/costreport` and `gno/r/budgetboard` |
| Live mainnet deployment | yes since 2026-12-17: `costreport` at height 2337998, `budgetboard` at 2338002, both return 200; the board holds six `mainnet` rows from heights 2343959 to 2343975 (hashes `sha256:aa135a6e...`, `sha256:262ae6f0...`, `sha256:a5d5f24c...`, `sha256:b153637d...`, `sha256:76a9a218...`, `sha256:a2c1e8f0...`) |
| Live testnet deployment | yes, the realm is live at https://onyx.testnets.gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard; the board has 1 entry with `sha256:0943cbd3...` |
| Demo video | `site/assets/realmbudget-demo.mp4` (1:09, 1920x1080, 30 fps, narrated), the CLI walkthrough from `docs/demo-script.md`; played on the landing page and at https://tollcraft.github.io/RealmBudget/assets/realmbudget-demo.mp4 |
| Short description | in the README checklist |
| X post | drafts below, ready to post with the live board link |

Also verified 2026-12-06: `go install ...@v0.1.0` prints `realmbudget v0.1.0`,
the quickstart passes from a clean clone (`scripts/local-check.sh` measured
4,442,237 gas), CI runs build, vet, `go test` and `gno test ./...` green, and
both `onyx-1` pages return 200 at height 1,670,319 with the row visible on
gnoweb.

The repository scan on 2026-12-06 found no key material in HEAD or history;
the only `realmbudget-demo` hits are the video filename. The funded key lives
on the owner's machine and is never in this repo.

The BUIDL form has not been submitted: it needs the owner's DoraHacks
session. Everything it asks for is in this file and in the checklist below.

The deploy landed on `onyx-1` on 2026-12-05: the realm at height 1643001
with 10,012,313 gas, and the package was already live. The whole publish
loop was proven on a local `gnodev`: `check` measured the board's own
`Publish` at 4,383,448 gas, `publish` returned `ok`, and the board listed
the entry with its hash. The live publish is the same commands with `onyx-1`
in the config.

## Organizer update, 2026-12-11

- All builds must be deployed on mainnet to be judged. The deadline did not
  move: 2026-12-18 01:00 UTC.
- A first GNOT batch went to the testnet deployer address, one payment per
  address. A second and final batch goes out by 2026-12-16 13:00 UTC to builds
  that pass GPAS and initial screening by 2026-12-16 01:00 UTC. After that,
  builds fund mainnet themselves.
- The Details field needs these two lines at the top:

  ```
  Mainnet deployment link: https://gno.land/r/<deployer>/budgetboard
  Mainnet realm or package path: gno.land/r/<deployer>/budgetboard
  ```
- A build that was not sent GNOT can be submitted again as a new build, and
  only the newest is judged.

The testnet deployer address is `g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2`. On
2026-12-12 its mainnet balance was still 0, so either the first batch did not
include this build, or the payment went to a different address than the one in
the BUIDL. Check the address on the BUIDL page and ask in the
#gnome-tavern-hackathon channel.

## What the owner does

0. **Deploy on mainnet `gnoland-1`.** This blocks the submission: the rules ask
   for a mainnet deployment, with its link at the top of the Details field, and
   the key holds 0 GNOT on mainnet today. Follow `docs/mainnet-runbook.md`;
   about 2 GNOT covers the two deploys and a publish. Deploy with the same key
   that deployed on testnet. Then publish once with `source = "mainnet"` so the
   board shows a mainnet row, and put the two Mainnet lines at the top of
   Details, in the form above.

1. **Publish on the testnet.** Done on 2026-12-05: `check` measured the
   board's own `Publish` at 4,442,361 gas (pass, 20,000,000 budget) and
   `publish` landed at height 1643233 with 4,363,399 gas, hash
   `sha256:0943cbd3...`. The board lists one entry. Re-running from the
   same key overwrites that row, which is fine for a second take.

2. **Record the video.** Recorded and shipped at
   `site/assets/realmbudget-demo.mp4` (1:09). Upload it to YouTube or Loom
   only if the form insists on a player link, and send that link; the direct
   mp4 is already public and linked.

3. **Post on X.** Use a draft below after the deploy, with the live board
   link. Tag `@_gnoland`. Send the post URL; it is for visibility, not a
   form field.

4. **Submit the BUIDL.** Copy the text below into the form, with the repo,
   the video and the board link. Then send the submission URL so I can log
   it and tick ROADMAP 4.3.

## Submit now, 2026-12-12

Nothing on DoraHacks yet means no score, no GNOT batch and no prize. The GNOT
payments only go to builds that were submitted and screened, so submit before
anything else. Submitting now is safe: a later submission replaces this one and
only the newest is judged.

Order and times:

1. Join the hackathon on DoraHacks, then submit a BUIDL with the text below.
   Do this today, so the build can be screened by 2026-12-16 01:00 UTC.
2. Buy 40 to 50 GNOT on MEXC or KuCoin and withdraw to
   `g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2`. Do not wait for the second batch.
3. Deploy on mainnet with the same key:
   `./scripts/mainnet-preflight.sh --key mykey --deploy`
4. Publish once with `source = "mainnet"`.
5. Edit the BUIDL Details and add the two lines at the top, then save before
   2026-12-18 01:00 UTC.

### Copy and paste into the form

Name:

```
RealmBudget
```

One line description:

```
A cost-regression tool for Gno realms: budget gas per call, catch regressions, publish the numbers to an on-chain board.
```

Full description:

```markdown
Mainnet deployment link: https://gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard
Mainnet realm or package path: gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard

RealmBudget is a cost-regression toolkit for Gno realms. A realm's gas cost
depends on its stored state and its arguments, so a change that looks harmless
can charge every caller more. RealmBudget makes that cost visible before it
ships.

You write a scenario file: the realm path, a node, a key, and one call per
entry with optional arguments, attached coins, setup calls and a gas budget.
`realmbudget measure` runs each call with `gnokey maketx call -simulate only`,
parses GAS USED, STORAGE DELTA and STORAGE FEE, and prints the report as text,
JSON or Markdown. `realmbudget check` does the same and also fails the run when
a call crosses its budget or a lint rule fires, which is what a CI job wants.
`--output` writes the report JSON that `publish` reads.

Three lint rules ship, and each one ships only because its fix was measured to
save gas: RB001 saves 661,086 gas per call, RB004 saves 1,908,891 and RB005
saves 144,510. Two more rules were deleted because their fixes measured slower.

`realmbudget publish` sends the per-function numbers and the SHA-256 of the full
report to the budgetboard realm. One entry per realm and publisher, no history,
no admin. The full report stays in the repository; the hash ties the on-chain
numbers to it without paying chain storage for the whole file.

The package and realm are live on mainnet `gnoland-1` (deployed 2026-12-17)
and on the Onyx testnet, in the deployer's namespace, deployed by
`scripts/deploy.sh`, which stages copies, rewrites module paths and skips what
is already live. The mainnet board holds six rows from the 2026-12-17 showcase run:
`Publish` (2343959), `gov/dao` `Render` (2343962), Six Bells `Render`
(2343963), `demo/profile` `SetStringField` (2343966), TavernLedger `Register`
(2343969) and RealmProof `RegisterEvidence` (2343975).

Every Gno fact in the repository was checked by running it and is recorded in
docs/assumptions.md. The decision log is in ARCHITECTURE.md. The roadmap records
the evidence for each task, including the measurements of three other builders'
realms: TavernLedger 2,815,835 gas, TavernQuests 3,046,517 and RealmProof
2,093,605, reproducible with `./scripts/third-party-bench.sh`.

Known limits: the board is a latest-value board, not a history or a ranking;
simulated gas differs with the signing key, so the live test compares same-key
runs; the tool can only measure crossing calls.

Repo: https://github.com/Tollcraft/RealmBudget
Mainnet board: https://gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard
Testnet board: https://onyx.testnets.gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard
Judge guide: https://github.com/Tollcraft/RealmBudget/blob/main/docs/judge-guide.md
Demo video: https://tollcraft.github.io/RealmBudget/assets/realmbudget-demo.mp4
```

Repository:

```
https://github.com/Tollcraft/RealmBudget
```

Demo video:

```
https://tollcraft.github.io/RealmBudget/assets/realmbudget-demo.mp4
```

Live mainnet deployment:

```
https://gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard
```

Tags: `Gno`, `Go`, `Smart Contracts`, `Developer Tools`, `Testing`, `Gas`

### Set Tags, the optional fields on the form

Key innovation domains:

```
Developer Tools
Infrastructure
Security
```

`Developer Tools` is the main one. `Security` fits because the tool blocks a
gas regression and a secret-adjacent mistake before they ship. Pick only tags
the list offers and skip the rest; a wrong domain reads worse than a short list.

Infrastructure, L1s:

```
Gno.land
```

If the list has no Gno.land entry, use the free text field to add `Gno.land`
with the chain id `gnoland-1`. Gno.land is its own L1 since 2026-09-12. It is not
an L2, and it is not a Cosmos SDK appchain: mainnet is a fresh chain built on
the project's own Tendermint2 node, so leave those fields empty.

Do not pick Cosmos or AtomOne for this build. The tool deploys to `gnoland-1`
only, and the board lives there.

L2s: leave empty.

Appchains: leave empty, see above.

Other open source ecosystems: leave empty. The build is not an oracle network,
a DAO tool or an API market.

### The two lines for Details, after the deploy

```
Mainnet deployment link: https://gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard
Mainnet realm or package path: gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard
```

Put them at the top of Details, above the full description. Save before
2026-12-18 01:00 UTC.

### Organizer questions (only the organizers see these)

Testnet deployment link:

```
https://onyx.testnets.gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard
```

Realm or package path:

```
gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard
```

New project, or started before Gnome Tavern:

```
New. The first commit is 2026-12-03, inside the program. Everything in the repo
was built during Gnome Tavern: the Go CLI with measure, check and publish, the
costreport package and the budgetboard realm, the cost report format, three
lint rules with measured savings, the deploy and preflight scripts, the test
suites, and the docs. 71 commits, all by the two-person team.
```

Wallet address for the prize payout:

```
g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2
```

This is the same key that deployed the testnet realm, so a mainnet deploy from
it keeps one address for the build and the payout.

How did you hear about Gnome Tavern: the human answers this one.

Country of residence: the human answers this one.

Contact for prize verification: the human answers this one, with an email or a
Telegram handle that is checked weekly.

KYC: answer Yes. One team member must be able to complete identity verification
before a payout, and saying so now avoids a delay after judging.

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

The board already holds one entry from the deployer: its own `Publish`
simulated at 4,442,361 gas and published at height 1643233, hash
`sha256:0943cbd3...`.

Repo: https://github.com/Tollcraft/RealmBudget
Board: https://onyx.testnets.gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard
Video: https://tollcraft.github.io/RealmBudget/assets/realmbudget-demo.mp4

Known limits: the board is a latest-value board, not a history or a ranking;
the tool cannot measure non-crossing functions; simulated gas differs with the
signing key, so the live test compares same-key runs and keeps a budget
derived from the coldest keys.
```

Repository: `https://github.com/Tollcraft/RealmBudget`

Demo video: https://tollcraft.github.io/RealmBudget/assets/realmbudget-demo.mp4

Live deployment: `https://onyx.testnets.gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard`, package
`gno.land/p/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/costreport`, realm
`gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard`.

Tags: Gno, Go, Smart Contracts, Developer Tools, Testing, Gas.

## X post drafts

Use one, with the board link filled in, after the deploy. Attach a screenshot
of the board or a 30 second clip.

Draft A:

```
RealmBudget: a cost-regression toolkit for Gno realms.

Budget gas per call, catch a regression before it ships, publish the numbers to an on-chain board.

Live on Onyx: https://onyx.testnets.gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard
Code: https://github.com/Tollcraft/RealmBudget

Built for the Gnome Tavern hackathon @_gnoland
```

Draft B, shorter:

```
A change that looks harmless can raise gas for every caller.

RealmBudget measures each call, fails on a budget, and publishes the hash on chain.

Board: https://onyx.testnets.gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard
Code: https://github.com/Tollcraft/RealmBudget

Gnome Tavern @_gnoland
```

Do not write "Gno" as a prefix of the project name; the hackathon rules
forbid implying an official connection, and the repo already says so.

## Checklist mapping

| Requirement | Where it is | State |
|-------------|-------------|-------|
| Public repository link | GitHub, `Tollcraft/RealmBudget` | done |
| Demo video | `site/assets/realmbudget-demo.mp4` | recorded and public (1:09, 30 fps, 1920x1080, narrated); upload the player link if the form requires one |
| Live mainnet deployment with link | not yet: the Details field gets the `gno.land` link first | open |
| Live testnet deployment with link | README, board link | done 2026-12-05, re-verified 2026-12-06 |
| Live publish | `publish` on `onyx-1` | done 2026-12-05, one entry on the board |
| Genuine Gno component | `gno/p/costreport`, `gno/r/budgetboard` | code done, both live on `onyx-1` |
| README | `README.md` | done, updated after the deploy |
| Short description | this file, README checklist | done |
| Name without a "Gno" prefix | `RealmBudget` | done |

## After the form is submitted

- Keep the board reachable until 2026-12-21; if the testnet resets, redeploy
  and update the form link (ROADMAP 5.1).
- If selected, KYC by 2026-12-22 and a wallet address for the GNOT payout.
- Run ROADMAP 4.4 on 2026-12-17: re-open every link in this file and the
  README, confirm the testnet is alive at the same height or later, and log
  it. A 405 from DoraHacks to a scripted request is bot protection, not a
  dead page; open it in a browser.
- If the testnet resets before judging, redeploy and update the board link
  in the form (ROADMAP 5.1).
