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

## Follow-up hardening

The same failure report was supplied after the initial fix. The coordinator now snapshots the parent context's `Done` channel before creating the child worker-pool context. It only reads/returns `ctx.Err()` when the parent signal is closed. This explicitly prevents an internal pool cancellation from being interpreted as a parent cancellation.

- [x] Follow-up code committed: `042395c387ce7c78fd398063d863871cb0d74676`.
- [ ] Re-run focused aggregate-budget test and parent-cancellation test.
- [ ] Full suite and vet pending.

## Reproduction triage

The failing test passes `context.Background()` to the coordinator. Its parent `Done` channel is nil. The committed implementation at `042395c387ce7c78fd398063d863871cb0d74676` can only send a non-nil coordinator error if a non-nil parent cancellation signal is observed. Thus the reported result cannot be produced by the current committed implementation and current test together.

No further speculative source change is appropriate until the local checkout is verified. Required local check:
```sh
git fetch origin
git switch main
git pull --ff-only origin main
git rev-parse HEAD
go test ./... -run '^TestStartAsyncScriptResourceFetchesTreatsAggregateBudgetAsFatal$' -count=10 -v -timeout 30s
```

The expected checkout must include `042395c387ce7c78fd398063d863871cb0d74676`. If the test still reports the same error at that revision, capture the current function body and inspect every send to the returned `done` channel before modifying production code.

Local execution is unavailable through the GitHub repository interface; CI is not used.
