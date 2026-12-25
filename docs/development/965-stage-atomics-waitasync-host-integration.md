# Stage 965 — Atomics.waitAsync host integration design

## Current findings

- [x] Confirm the Runtime drains Promise jobs synchronously from `Runtime.leave`.
- [x] Confirm `jobQueue` is Runtime-owned mutable state and Promise objects are not goroutine-safe.
- [x] Confirm the existing synchronous wait implementation polls Runtime interruption while blocked.
- [x] Record the required constraint: a shared-store notification must never settle a Promise or mutate a Runtime from a foreign goroutine.

## Design requirements

- [x] Implement the ECMAScript result record: `{ async: false, value: "not-equal" | "timed-out" }` for immediate outcomes and `{ async: true, value: Promise }` for an enqueued wait.
- [x] Reuse the shared-store compare-and-enqueue lock path so a notify cannot be lost between value comparison and waiter registration.
- [x] Represent async completion with the shared waiter's optional completion callback and timer state; preserve FIFO ordering and byte-offset identity across Int32Array / BigInt64Array.
- [x] Reuse the existing Runtime-owned, mutex-protected async completion handoff (`enqueueAsyncJob` / `RunJobs`). Foreign goroutines publish closures only; Promise settlement and job-queue mutation execute when the owner drains jobs.
- [x] Reuse the existing `SetJobQueueNotifier` host wakeup hook. The notifier is called after releasing the async queue lock and must schedule `RunJobs` on the owner goroutine; it must not execute JS inline.
- [x] Use shared-store waiter removal for notify-vs-timeout single-winner arbitration; stop the timeout timer when notify wins. Runtime interruption is non-blocking because waitAsync returns immediately; Runtime lifecycle cancellation remains an open host-integration concern.
- [x] Keep callbacks and Promise reactions out of sharedByteStore locks; waiter completion runs after the store lock is released.
- [x] Add colocated tests for immediate not-equal, zero/negative/NaN timeout, expected-value-before-timeout coercion order, ordinary-buffer brand rejection, Int32Array and BigInt64Array notification, timeout, cross-Runtime completion, same-Runtime Promise reaction ordering, and FIFO/count behavior.
- [x] Stress actual waitAsync notify-versus-timeout arbitration for 50 iterations; verify exactly one status, owner-queue completion, and no stale waiters.
- [x] Audit the existing bounded Test262 harness and pin upstream `waitAsync` fixtures for immediate mismatch, negative timeout, undefined/NaN-like timeout with same-agent notification, Symbol conversion failures, and waitable TypedArray validation order.

## Validation status

- Latest additions cover expected-value/timeout conversion order, BigInt64Array wakeups, and 50 end-to-end notify/timeout races. They are committed but not yet executed locally or by a completed CI run.
- The repository has a bounded Test262 harness and a pinned fixture set; these six upstream waitAsync fixtures extend the existing fixture directory without creating a separate test tree. The async executor now drains Runtime async completions before checking `$DONE`.
- Stage progress: implementation and targeted tests complete; standards conformance and CI validation remain open.

## Validation

- [ ] Focused Atomics/shared-store tests, including repeated notify/timeout races under `-race`.
- [x] Runtime async handoff tests: owner-only draining and concurrent producer safety.
- [ ] Full Go test suite with CGO disabled.
- [ ] Race detector and vet.
- [ ] Exact-head Linux, macOS, and Windows CI.

## Exit criteria

The initial implementation is exposed with an explicit host wakeup contract. Do not mark it fully conformant until Test262, race, lifecycle-cancellation, and exact-head CI validation pass.
