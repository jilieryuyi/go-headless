# Stage 150 — Async Runtime-owner partial handoff failure

**Status: DIAGNOSTICS AND DETERMINISTIC REGRESSION PRESENT; ROOT CAUSE / LOCAL VALIDATION PENDING.**

## Scope

Continue BF-117 investigation for `TestStartAsyncScriptResourceFetchesReleasesCoordinatorAfterPartialHandoffFailure`. The intended contract is that a later completion-queue rejection releases the fetch coordinator promptly, while an earlier accepted Runtime-owner completion remains queued and is eventually delivered or discarded exactly once.

## Source audit

Reviewed `javascript.go`:

- `startAsyncScriptResourceFetches` separates parent cancellation from internal worker-pool cancellation.
- Successful completion enqueue increments the accepted-handoff count.
- Failed enqueue publishes its own terminal result, records handoff failure, and cancels the worker pool.
- The coordinator snapshots accepted count and handoff-failure state only after all fetch workers exit.
- When a handoff failure occurred, the coordinator skips waiting for acknowledgements from earlier accepted completions.

Reviewed `runtime_owner.go`:

- Completion enqueue is non-blocking and returns `errPageRuntimeOwnerCompletionQueueFull` when the bounded queue is full.
- Completion sequence assignment and queue publication are serialized under `completionMu`.

Reviewed the grouped regression in `page_pipeline_test.go`:

- The Runtime owner is deliberately held inside a request.
- The completion queue is filled to leave exactly one slot.
- Per-URL release gates force the first completion to be accepted and the second to be rejected.
- The test requires the coordinator to finish before the owner is released, then verifies the accepted completion is still delivered.

## Findings

The source review has not yet isolated a production defect that explains the reported 10-second test timeout. The current handoff-failure branch appears intended to satisfy the regression contract, but a source-only review cannot prove the goroutine scheduling and shutdown behavior. Do not claim BF-117 fixed based only on this inspection.

## Progress

- [x] Inspect current `main` implementation of async fetch workers and completion enqueue.
- [x] Inspect the bounded Runtime-owner completion queue implementation.
- [x] Confirm the regression uses deterministic per-URL release gates and checks early coordinator termination.
- [ ] Reproduce with focused repeated local execution and preserve the complete goroutine dump if it fails.
- [ ] Fix the first confirmed production or test-harness defect; keep tests in `page_pipeline_test.go`.
- [ ] Run the full local Go test suite and vet after the focused test passes.
- [ ] Update BF-117 and this stage with exact evidence and commit.

## Constraints

Work directly on `main`; no new test file. Ignore CI results as a development gate. Never mark this stage complete without local verification.
