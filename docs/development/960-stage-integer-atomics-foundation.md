# Stage 960 — Initial integer Atomics operations

## Scope

Introduce the JavaScript Atomics namespace and the first integer TypedArray operations on shared backing stores. Keep all changes on main and keep tests consolidated in the existing TypedArray test file.

## Implemented

- [x] Expose a lazily initialized global `Atomics` object.
- [x] Add integer TypedArray validation for Int8/Uint8, Int16/Uint16, Int32/Uint32, BigInt64, and BigUint64.
- [x] Reject floating-point and Uint8ClampedArray element types. Non-wait Atomics operations support both ordinary and shared integer TypedArrays; wait/waitAsync require SharedArrayBuffer, while notify on ordinary buffers returns 0.
- [x] Implement `load` and `store`.
- [x] Implement `exchange`, `compareExchange`, `add`, `sub`, `and`, `or`, and `xor`.
- [x] Add a sharedByteStore read-modify-write primitive that holds one exclusive lock for the complete operation, making updates linearizable across Runtime instances.
- [x] Implement `isLockFree` as false because the current implementation uses mutex-backed storage.
- [x] Cover signed, unsigned, BigInt, index-range, content-type, and unsupported-buffer cases in `js/builtin_typedarrays_test.go`.
- [x] Add a multi-Runtime concurrent increment regression test to detect lost read-modify-write updates.

## Deliberate limitations

- [x] Add a public SharedArrayBuffer constructor, dedicated prototype, byteLength getter, slice, and constructor species behavior. Atomics accepts only TypedArrays whose backing object has the internal shared-store brand; ordinary ArrayBuffers remain rejected.
- [ ] Complete the broader SharedArrayBuffer surface (resizable/growable buffers, maxByteLength/grow, and full Test262 conformance).
- [x] Implement synchronous `wait` and `notify` with shared-store waiter queues and cross-Runtime wakeups.
- [ ] Implement `waitAsync` with Promise/job-queue integration and cancellation.
- [ ] Full ECMAScript memory-model conformance and Test262 validation remain pending.
- [ ] Focused/full Go tests, race detector, vet, and exact-head cross-platform CI remain pending.

## Validation

Source and regression tests have been committed. Do not mark this stage verified until exact-head CI and local test/race/vet results are available.

## Follow-up

Stage 961 added the public SharedArrayBuffer API and synchronous wait/notify. Stage 963 records spec-ordering and waiter-key corrections; waitAsync remains pending.


Stage 961 follow-up: public SharedArrayBuffer support was added in the next increment; see `docs/development/961-stage-shared-arraybuffer-public-api.md`.