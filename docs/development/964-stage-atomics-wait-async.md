# Stage 964 — Atomics.waitAsync and host-scheduled Promise jobs

## Implemented

- [x] Expose `Atomics.waitAsync` for Int32Array and BigInt64Array shared views.
- [x] Return `{ async: false, value: "not-equal" | "timed-out" }` for immediate outcomes.
- [x] Return `{ async: true, value: Promise }` for registered waits.
- [x] Resolve asynchronous waits with `"ok"` after notify and `"timed-out"` after timeout.
- [x] Add a thread-safe Runtime async-completion queue; completion callbacks never execute JavaScript on notifier/timer goroutines.
- [x] Add `Runtime.RunJobs()` and `Runtime.SetJobQueueNotifier(func())` so hosts can schedule Promise completions on the Runtime owner goroutine.
- [x] Drain asynchronous completions and Promise reactions at normal Runtime exit.
- [x] Make waiter completion single-shot and cancel timeout timers when a waiter is notified.
- [x] Add colocated tests for cross-Runtime notification, immediate mismatch/timeout, asynchronous timeout completion, and FIFO/count behavior across multiple waiters.

## Host integration contract

A notifier can be called from any goroutine. It must schedule `RunJobs()` on the goroutine that owns the Runtime; it must not call RunJobs inline or execute JavaScript on the notifying goroutine. If no notifier is registered, the host must call `RunJobs()` after it knows a waitAsync completion may be pending.

The Runtime itself remains single-owner and is not made generally goroutine-safe by this queue.

## Remaining

- [x] Add multiple-waiter FIFO/count tests.
- [ ] Add stress/race-detector coverage.
- [ ] Verify DoWaitAsync ordering, timeout conversion, and promise behavior against Test262.
- [ ] Run focused/full Go tests, race detector, vet, and exact-head cross-platform CI.
- [ ] Integrate the notifier with go-headless host/event-loop adapters where applicable.
