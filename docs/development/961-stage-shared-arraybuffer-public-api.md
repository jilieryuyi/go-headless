# Stage 961 — Public SharedArrayBuffer API foundation

## Implemented

- [x] Register a lazy global `SharedArrayBuffer` constructor.
- [x] Create a dedicated `SharedArrayBuffer.prototype` with constructor, byteLength accessor, slice method, and `Symbol.toStringTag`.
- [x] Allocate a sharedByteStore for each public SharedArrayBuffer instance.
- [x] Preserve subclass prototype selection through newTarget.
- [x] Add constructor species behavior for slice.
- [x] Add regression coverage for public construction, byteLength, toStringTag, typed-array views, Atomics operations, slice copying, and prototype-spoof rejection.
- [x] Keep the existing ordinary ArrayBuffer path separate; Atomics rejects it.

## Remaining

- [ ] Complete resizable/growable SharedArrayBuffer semantics and maxByteLength/grow.
- [ ] Verify exact spec ordering and error classes against Test262 for constructor and slice.
- [x] Implement blocking wait and notify with per-byte-range wait queues, timeout conversion, atomic compare-and-enqueue, Runtime interruption cancellation, and cross-Runtime wakeup tests, cross-width waiter identity, NaN timeout behavior, ordinary-buffer notify behavior, and value-before-timeout coercion ordering.
- [x] Implement waitAsync and promise/job-queue integration with safe cancellation and ordering; see Stage 964.
- [ ] Run focused/full Go tests, race detector, vet, and exact-head CI on Linux/macOS/Windows.

## Implementation notes

The current public object is represented by the existing internal arrayBufferObject with a non-nil sharedByteStore. This preserves existing TypedArray/DataView storage paths while keeping SharedArrayBuffer prototype identity separate from ArrayBuffer. The shared-store pointer is the internal brand used at the Atomics boundary; script-created objects that merely inherit SharedArrayBuffer.prototype do not acquire that brand.

The current API is intentionally bounded: no growable buffers or Atomics.waitAsync support is claimed.


The synchronous wait path blocks only the calling Go goroutine. It does not hold the shared-store mutex while waiting, so another Runtime can notify it. A short interrupt poll also removes the waiter and propagates InterruptedError when Runtime.Interrupt is called. Waiter lists are keyed by shared-store byte offset so a compatible view of another waitable width can notify the same memory location. waitAsync remains deliberately separate because it must integrate with the Runtime promise/job queue rather than block.