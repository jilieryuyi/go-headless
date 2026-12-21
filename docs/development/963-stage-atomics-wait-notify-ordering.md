# Stage 963 — Atomics wait/notify ordering and waiter identity

## Implemented

- [x] Validate waitable TypedArray brand/type separately from shared-buffer checks so `Atomics.notify` can accept an ordinary-buffer Int32Array/BigInt64Array and return 0 as specified.
- [x] Keep `Atomics.wait` rejecting non-SharedArrayBuffer backing stores before index/value/timeout processing.
- [x] Convert expected value and timeout before reading/registering the wait; compare and enqueue under one shared-store lock to prevent lost notifications.
- [x] Treat NaN and positive-infinity timeouts as infinite; treat negative-infinity and negative timeouts as zero.
- [x] Enqueue zero-timeout waits before removing them, preserving the notify-vs-timeout race.
- [x] Keep blocking waits responsive to `Runtime.Interrupt`; remove the waiter before propagating `InterruptedError`.
- [x] Key waiter queues by shared block byte offset, not element width, so Int32Array and BigInt64Array views at the same address share a waiter list.
- [x] Add colocated tests for cross-width wakeups, NaN timeout wakeup, ordinary-buffer notify, mismatch, timeout, and conversion side effects.

## Remaining

- [x] Implement waitAsync with Promise/job-queue integration and cancellation; see Stage 964.
- [x] Add a regression verifying `Runtime.Interrupt` aborts a blocked wait and leaves no stale waiter.
- [ ] Add multi-waiter count/FIFO tests and race-detector coverage.
- [ ] Run focused/full tests, race detector, vet, and exact-head CI on Linux/macOS/Windows.
- [ ] Complete broader Test262 coverage and shared-memory memory-model validation.

## Spec references

- ECMAScript 2026, DoWait and Atomics.notify: https://tc39.es/ecma262/2026/multipage/structured-data.html#sec-dowait
- Waiter lists are keyed by shared data block and byte offset; typed-array element width is not part of the waiter-list identity.
