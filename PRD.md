# PRD: RealmBudget

Status: stub. The doc set references a full PRD; this file is a placeholder so
the tree is complete (scaffold commit). Fill it in before Phase 1 work starts.

> **ROADMAP RULE (mandatory):** every contribution updates `ROADMAP.md` in the
> same commit or PR.

## 1. Problem

Realm authors discover gas and storage regressions after users pay for them.

## 2. Users

Gno realm authors and reviewers who need a budget guard in CI.

## 3. What it does

Measure gas per scenario call, enforce budgets, lint `.gno` source for cost
problems, and publish the summary to an on-chain board.

## 4. Minimum winning slice

TODO: copy section 8 of the agreed PRD. Not written yet.

## 5. Non-goals

History, ranking, retract, a frontend, and a plugin ecosystem are out of scope
before the minimum slice ships.
