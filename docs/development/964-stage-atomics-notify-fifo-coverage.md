# Stage 964 — Atomics notify count and FIFO regression coverage

## Implemented

- [x] Add a deterministic shared-byte-store regression for multiple waiters at one byte offset.
- [x] Verify notify count zero wakes nobody.
- [x] Verify count one wakes only the earliest registered waiter.
- [x] Verify a subsequent larger count wakes the remaining waiters and clears the queue.
- [x] Keep the regression in the existing `js/builtin_typedarrays_test.go` module; do not add a new test file.

## Validation status

- [ ] Run focused Atomics/shared-store tests.
- [ ] Run the full CGO-disabled Go test suite.
- [ ] Run race detector and vet.
- [ ] Confirm exact-head GitHub Actions results on supported platforms; queued runs are not passes.

## Follow-up

- [x] Implement `Atomics.waitAsync` after defining Runtime-safe Promise/job-queue settlement and cancellation ownership; see Stage 965.
- [ ] Add end-to-end Test262 coverage for wait/notify and asynchronous wait behavior.


## Follow-up concurrency coverage

- [x] Add a 200-iteration concurrent timeout-removal versus notify race test.
- [x] Assert exactly one operation claims each waiter.
- [x] Assert the ready channel is closed if and only if notify wins.
- [x] Assert no waiter remains registered after either outcome.
- [ ] Run the focused test repeatedly and under the Go race detector.
- [ ] Confirm exact-head cross-platform CI.
