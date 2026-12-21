# Stage 965 — Atomics.waitAsync host integration design

## Current findings

- [x] Confirm the Runtime drains Promise jobs synchronously from `Runtime.leave`.
- [x] Confirm `jobQueue` is Runtime-owned mutable state and Promise objects are not goroutine-safe.
- [x] Confirm the existing synchronous wait implementation polls Runtime interruption while blocked.
- [x] Record the required constraint: a shared-store notification must never settle a Promise or mutate a Runtime from a foreign goroutine.

## Design requirements

- [ ] Implement the ECMAScript result record: `{ async: false, value: "not-equal" | "timed-out" }` for immediate outcomes and `{ async: true, value: Promise }` for an enqueued wait.
- [ ] Reuse the shared-store compare-and-enqueue lock path so a notify cannot be lost between value comparison and waiter registration.
- [ ] Represent async waiters separately from blocking waiters while preserving FIFO ordering and byte-offset identity across Int32Array / BigInt64Array.
- [ ] Define a Runtime-owned, thread-safe completion handoff. Foreign goroutines may publish completion only; Promise settlement and job-queue mutation must execute on the owning Runtime goroutine.
- [ ] Define when a host wakes an idle Runtime to process completion; do not silently rely on a future unrelated RunString call as the only event-loop mechanism.
- [ ] Define timeout cancellation, notify-vs-timeout single-winner arbitration, Runtime interruption, and cleanup on abrupt exit.
- [ ] Keep callbacks and Promise reactions out of sharedByteStore locks.
- [ ] Add tests for immediate not-equal, zero/negative/NaN timeout, notify, timeout, FIFO counts, cross-Runtime notification, and cancellation.
- [ ] Add Test262 coverage after the host scheduling contract is settled.

## Validation

- [ ] Focused Atomics/shared-store tests.
- [ ] Full Go test suite with CGO disabled.
- [ ] Race detector and vet.
- [ ] Exact-head Linux, macOS, and Windows CI.

## Exit criteria

Do not expose `Atomics.waitAsync` until Promise settlement is demonstrably Runtime-thread-safe and the host wakeup contract is explicit and testable.
