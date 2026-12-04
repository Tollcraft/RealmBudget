# RealmBudget report

- Schema: 1
- Tool version: 0.1.0
- Source: gnodev
- Realm: gno.land/r/example/counter

## Calls

| Name | Function | Gas | Max gas | Status | Error |
|------|----------|-----|---------|--------|-------|
| Increment | Increment | 1678077 | 1900000 | pass |  |
| Add | Add | 1687932 | 1700000 | over |  |
| Burn | Burn | 0 | 0 | failed | insufficient balance |

## Lint

- Errors: 0
- Warnings: 1
- Findings: 1

| Rule | File | Line | Message | Fix |
|------|------|------|---------|-----|
| RB001 | realm/counter.gno | 12 | loop over stored state has no bound | page the loop with a validated limit |

## Hash

`sha256:a387652d924a5a80ef62209969a95dd201b4995c335a5bb274996b422171bf86`
