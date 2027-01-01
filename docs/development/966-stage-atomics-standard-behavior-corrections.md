# Stage 966 — Atomics standard behavior corrections

## Implemented

- [x] Correct non-wait Atomics operations to accept ordinary integer TypedArrays as required by ECMAScript; keep floating-point and clamped integer TypedArrays rejected.
- [x] Keep `Atomics.wait` and `Atomics.waitAsync` restricted to SharedArrayBuffer-backed Int32Array/BigInt64Array.
- [x] Keep `Atomics.notify` validation/index/count ordering and return zero for ordinary ArrayBuffer-backed views.
- [x] Implement the mandated `Atomics.isLockFree(4) === true`; sizes 1, 2, and 8 currently return false.
- [x] Reorder DoWait conversions: validate view and index, convert expected value, convert timeout, then perform the shared-store comparison/registration under one lock.
- [x] Preserve the synchronous zero-timeout waiter race behavior while keeping asynchronous zero-timeout results immediate.
- [x] Revalidate ordinary-buffer atomic accesses after value conversion to account for conversion side effects that detach or invalidate the view.
- [x] Add colocated tests for ordinary-buffer load/store/RMW, wait/notify brand behavior, isLockFree sizes, timeout coercion ordering, and Atomics.store return values before element-width truncation.
- [x] Add pinned upstream Test262 fixtures for Atomics.store negative-zero normalization and waitAsync Symbol/coercion validation ordering.
- [x] Preserve same-Runtime waitAsync Promise reaction order by settling its Promise synchronously on notify; foreign Runtime completions still use the owner job queue.

## Specification notes

The current DoWait algorithm converts the expected value and timeout before entering the waiter-list critical section and reading the shared value. For async mode, timeout zero returns an immediate result without registering a Promise waiter; sync mode does not have that special case. Atomics.notify validates the index and count before returning zero for a non-shared backing buffer. Atomics.store returns the converted ToIntegerOrInfinity/ToBigInt value, not the truncated element value written to memory. Atomics.store returns the converted ToIntegerOrInfinity/ToBigInt value, not the truncated element value written to memory.

References: ECMA-262 2026, clauses 25.4.3.14–25.4.3.15 and 25.4.8–25.4.15:
https://tc39.es/ecma262/2026/multipage/structured-data.html

## Remaining

- [ ] Add Test262 cases for ordinary-buffer Atomics operations, DoWait coercion order, and async immediate timeout.
- [ ] Run focused/full Go tests, race detector, vet, and exact-head cross-platform CI.
