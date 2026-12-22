# Stage 150 — Async Runtime-owner partial handoff failure

**Status: DETERMINISTIC REGRESSION PASSED 20 TIMES; ADJACENT VALIDATION REPORTED PASSED BEFORE DIAGNOSTIC CLEANUP; POST-CLEANUP RERUN PENDING.**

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

## Stage 150 follow-up review — 2026-12-22

A second control-flow review traced the complete worker-to-coordinator path:

1. A successful `enqueueNextHostCompletion` is followed by incrementing `acceptedCompletions` before that worker can exit.
2. A rejected enqueue publishes its own terminal result, records `handoffFailed`, and cancels the worker pool.
3. The coordinator waits for all workers before snapshotting `acceptedCompletions` and `handoffFailed`, so the snapshot cannot omit a successful handoff from a worker that is still running.
4. The accepted-completion acknowledgement channel is buffered to `jobCount`; both apply and discard callbacks publish one acknowledgement. The number of accepted completions cannot exceed that capacity.
5. When `handoffFailed` is true, the coordinator intentionally skips acknowledgements and closes `done`; the already accepted completion remains in the owner queue for later apply/discard.

This review did not expose a source-level defect that justifies changing production scheduling. Changing acknowledgement ordering or queue semantics without a failing focused reproduction could break the accepted-completion delivery contract.

**Execution limitation:** this environment cannot resolve github.com for a local clone, so the Go test binary cannot be run here. The repository has not been marked validated. The required local reproduction remains:

```sh
go test ./... -run '^TestStartAsyncScriptResourceFetchesReleasesCoordinatorAfterPartialHandoffFailure$' -count=20 -v -timeout 15s
```

If it fails, retain the complete goroutine dump and repair the first blocked state. If it passes, run the adjacent async handoff/cancellation tests, then the full local suite and `go vet ./...`. CI remains ignored.
## Stage 150 follow-up review — 2026-12-22 (result-channel and shutdown audit)

A third review checked the remaining paths that could otherwise strand the coordinator after partial handoff:

- Every script job has one terminal-result path: direct publication on enqueue rejection; publication from an accepted completion's apply or discard; publication by a worker that claims a job after cancellation; or publication by the coordinator for jobs left buffered after workers exit.
- `results` and `delivered` are both buffered to `jobCount`. Since each job can be accounted for only once and accepted completions are a subset of all jobs, callbacks do not need the navigation goroutine to drain either channel before they can publish.
- The coordinator waits for `workers.Wait()` before draining unclaimed jobs and reading the final accepted-handoff count. This avoids racing its drain against workers still claiming jobs.
- Runtime-owner shutdown drains pending host completions through their discard callbacks; normal consumption invokes apply. The async callback publishes its terminal result before its acknowledgement in either path.

No deterministic production deadlock was established by this audit. The remaining uncertainty is runtime reproduction of the queue-full/partial-acceptance interleaving, not a demonstrated source defect. Do not change queue semantics or mark BF-117 complete without the focused test result and, if failing, its complete goroutine dump.

The current local validation blocker reported by the user was Windows linker temporary-output disk exhaustion. Redirecting `TEMP`, `TMP`, `GOTMPDIR`, and `GOCACHE` to a drive with sufficient free space is an environment workaround; it does not count as a test result.

## Local Windows reproduction instructions

The last reported failure was linker temporary-output disk exhaustion, not a Go test assertion. Before interpreting another test run, redirect Go's temporary files and build cache to a drive with sufficient free space. In PowerShell:

```powershell
New-Item -ItemType Directory -Force D:\go-headless-tmp, D:\go-headless-cache | Out-Null
$env:TEMP = "D:\go-headless-tmp"
$env:TMP = "D:\go-headless-tmp"
$env:GOTMPDIR = "D:\go-headless-tmp"
$env:GOCACHE = "D:\go-headless-cache"

go test ./... -run '^TestStartAsyncScriptResourceFetchesReleasesCoordinatorAfterPartialHandoffFailure$' -count=20 -v -timeout 15s
```

If this focused run passes, run the related async-fetch regressions and then:

```powershell
go test ./... -count=1 -v -timeout 10s
go vet ./...
```

Do not interpret a linker disk-space failure as a product regression, and do not mark BF-117 validated until the focused test actually completes. Keep the full timeout dump if the focused test fails.


## Diagnostic test instrumentation — 2026-12-22

Enhanced the existing `TestStartAsyncScriptResourceFetchesReleasesCoordinatorAfterPartialHandoffFailure` in `page_pipeline_test.go` rather than adding another test file.

The test now emits full goroutine dumps at both controlled handoff checkpoints and on every timeout. Each dump includes:

- Runtime owner generation, executing/done state, completion queue occupancy/capacity, completion sequence, and pending request count;
- fetcher active/max-active counts and the exact paths whose fetches started;
- result-channel occupancy/capacity and coordinator completion-channel occupancy;
- all goroutine stacks captured by `runtime.Stack`.

The test still forces the first completion to be accepted and the second to be rejected while the Runtime owner is blocked. Run it with `-v` to retain both checkpoint dumps. Local execution and root-cause confirmation remain pending.


## Repeated local validation — 2026-12-22

The user executed the focused regression with `-count=20` and a 60-second timeout. The supplied filtered output shows 20 individual `--- PASS: TestStartAsyncScriptResourceFetchesReleasesCoordinatorAfterPartialHandoffFailure` lines and a final package `PASS`; no `FAIL`, panic, timeout, or `coordinator waited` marker was present.

The earlier version emitted intentional goroutine snapshots at both controlled checkpoints on every iteration. Commit `9bdb357` removed those unconditional success-path dumps while retaining complete owner/worker/channel state and goroutine stacks at every timeout/failure boundary. This is test-output cleanup only; it does not alter production scheduling or the queue-full contract. The first checkpoint remains aligned after the accepted completion fills the final available owner-queue slot (commit `8fcb1a3`).

**Updated assessment:** the precise partial-acceptance/queue-full regression has now passed 20 consecutive local executions. This is sufficient to mark focused BF-117 regression validation complete for this scenario, but it does not prove all async handoff paths or the full repository suite. Static source review still finds the intended contract: queue-full handoff publishes its own terminal result, records failure, cancels the worker pool, and causes the coordinator to skip waiting for acknowledgements from earlier accepted completions. No production behavior change is warranted without a new failing reproduction.

## Remaining work

- [x] Run the focused BF-117 partial-handoff regression 20 times locally.
- [x] Run adjacent async fetch/handoff/cancellation regressions locally. The supplied `bf117-adjacent.log` filtered output shows all listed adjacent tests passing, with no `FAIL`, panic, or timeout marker.
- [ ] Run the full local Go test suite and `go vet ./...`.
- [ ] Revisit production code only if one of those tests supplies a reproducible failure and diagnostic stack.

CI remains ignored as requested. Tests remain grouped in `page_pipeline_test.go`; no additional test file was created.
