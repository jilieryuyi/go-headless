# Stage 1187 — Separate async task failures from coordinator context errors

## Problem

The aggregate script source-budget failure is already delivered as the corresponding script's result. Returning the same fatal task error from the coordinator's `done` channel duplicates the error and violates the channel contract asserted by the async-fetch tests.

## Contract

- `results`: one terminal result per script, including the fatal task error and sibling/queued cancellation results.
- `done`: only the caller's parent-context outcome (`ctx.Err()`).
- A fatal task still cancels the internal worker pool; that internal cancellation is not itself a parent-context failure.

## Progress

- [x] Remove fatal task error aggregation from the coordinator's `done` result.
- [x] Preserve fatal result delivery and worker-pool cancellation.
- [x] Reuse existing `TestStartAsyncScriptResourceFetchesTreatsAggregateBudgetAsFatal`; no new test file.
- [x] Record BF-069 in `bugfix.md`.
- [ ] Repeat the reported test and BF-068 navigation-fatal regression.
- [ ] Run adjacent cancellation and owner-shutdown tests.
- [ ] Run full Go tests and `go vet ./...`; record actual output.

## Commit

`93e13f2dd6da203f1a869dfc8a06fb9f73763883` — fix async coordinator error-channel contract.

Validation has not been executed in this environment. CI results are explicitly excluded from the workflow.
