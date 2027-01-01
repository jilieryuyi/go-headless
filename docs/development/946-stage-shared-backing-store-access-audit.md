# Stage 946 — Shared backing-store access-path audit

**Status: static audit completed for the inspected TypedArray/DataView paths; regression coverage committed; runtime validation and exact-head CI pending.**

## Audit findings

- TypedArray indexed reads/writes branch on `sharedData` and route through `getSharedElement` / `setSharedElement`; the ordinary unsafe typed-slice path is retained only for non-shared buffers.
- Raw element reads and writes similarly route through bounded ArrayBuffer numeric helpers for shared storage.
- DataView numeric accessors use `arrayBufferObject` read/write helpers, which in turn use `readBytes` / `writeBytes`; shared storage therefore remains behind `sharedByteStore` synchronization.
- ArrayBuffer, DataView, and TypedArray byte exports take copies for shared backing stores rather than returning the store's internal slice.
- TypedArray constructors still create their legacy typed-slice wrapper from `buf.data`; shared views have `data == nil`, so correctness depends on all observable operations continuing to branch before dereferencing that wrapper. This is a maintenance hazard to keep auditing as new methods are added.
- The store mutex provides implementation-level race protection only; it is not an ECMAScript Atomics memory model or wait/notify implementation.

## Changes

- [x] Extend the existing `js/typedarrays_test.go` coverage for DataView 64-bit float and BigUint access over a shared store.
- [x] Keep related tests in the existing TypedArray test file.
- [x] Record the remaining maintenance hazard around legacy typed-slice wrappers for shared views.
- [ ] Run focused shared TypedArray/DataView tests and the full CGO-disabled Go test suite.
- [ ] Run race detector and `go vet`; repair failures and continue.
- [ ] Verify exact-head CI on Ubuntu, macOS, and Windows.
- [ ] Before public SharedArrayBuffer exposure, audit every TypedArray prototype algorithm and all constructors/copy paths for direct legacy-slice access.

Regression-test commit: `d1192a18cfff875db922da055d9b2baeda61679f`.
