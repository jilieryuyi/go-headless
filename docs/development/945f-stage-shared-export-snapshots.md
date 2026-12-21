# Stage 945f — Snapshot shared backing-store exports

## Scope

Close another shared-memory escape path before exposing SharedArrayBuffer. Ordinary ArrayBuffer behavior remains zero-copy; shared storage must never be returned through an unsynchronized mutable Go slice.

## Changes

- js/typedarrays.go: added an internal byte snapshot helper. ArrayBuffer.Bytes() now returns a copy for shared storage and retains the existing direct slice for ordinary ArrayBuffers.
- Shared TypedArray exports now copy the view bytes and reconstruct the same concrete Go slice type over the private snapshot.
- TypedArray and DataView byte-slice export paths return snapshots for shared backing stores.
- js/typedarrays_test.go: added one colocated regression test proving ArrayBuffer, TypedArray, and DataView exports do not reflect later writes to shared storage.

## Verification

- Implementation commit: d5ace891c1d64fc174c5671c8217534641c50a1a.
- Test commit: ffa9bef08ffa5b2b80bfd635e51c33a05b0cf223.
- Exact-head CI, focused tests, full tests, race tests, and vet have not yet been confirmed. Do not mark validation complete until evidence is available.

## Remaining work

- Audit every TypedArray bulk operation and direct .data access, including ArrayBuffer slice/copy and Go export paths.
- Preserve ordinary ArrayBuffer semantics and performance.
- Do not expose SharedArrayBuffer until all access and alias paths are covered.

# Stage 945g — Shared TypedArray bulk and iteration paths

**Status: implementation and regression coverage committed; CI validation pending.**

- [x] Route shared copyWithin through bounded snapshot reads and writes, preserving overlap semantics.
- [x] Route shared fill through the backing-store element writer.
- [x] Make TypedArray.set snapshot source values whenever either source or destination uses shared storage, preserving overlap and type conversion semantics.
- [x] Route shared TypedArray.slice copies through the backing-store access boundary.
- [x] Route toSorted input copies, iteration reads, map writes, and filter raw-byte capture through shared-safe accessors.
- [x] Fix toReversed and with to use shared-safe indexed reads/writes.
- [x] Extend the existing js/typedarrays_test.go shared backing-store test to cover copyWithin, fill, set, slice, toSorted, every, at, map, filter, toReversed, with, and reduce.
- [ ] Audit remaining direct data and typed-slice access in every TypedArray builtin, especially species paths and detached/resizable buffer semantics.
- [ ] Verify focused tests, full CGO-disabled tests, race tests, vet, and exact-head CI across Linux, macOS, and Windows.

Implementation commits: b38d7265631b4491bd1720bd48f27170dfc57409, 1e287423813475264b22ffd76b00bd2e12e8ab77.
Regression test commits: 4a681e5bd5fff647fa043fe5b67bab1c62739067, ee5ec91d9b3ccc264948073747ac2774c829c214.

# Stage 945h — ArrayBuffer and view bounds/slice migration

**Status: backing-store length and copy paths migrated; colocated JS regression coverage committed; CI pending.**

- [x] Use backing-store byteLength for ArrayBuffer.prototype.byteLength and slice range calculations.
- [x] Copy ArrayBuffer.prototype.slice through readBytes/writeBytes so shared source/destination storage never leaks through direct slices.
- [x] Use backing-store byteLength for DataView constructor bounds and typed-array-from-ArrayBuffer bounds.
- [x] Route TypedArray slice species writes through the indexed accessor.
- [x] Extend js/typedarrays_test.go to cover shared ArrayBuffer slice, TypedArray construction from a shared buffer, and DataView construction/access.
- [ ] Continue auditing constructor/species and direct-data paths, then verify all tests, race, vet, and CI.

Implementation commits: f7e50fd6dbf7b60b9ba34088d51bceb7a03ef913, 8391b8172f2abe92631f0602bee4faa927f79c20, a66225ecd5f0e290762d4d1d1296923c8c257879, cace5225d41381cf8b1464c529c54b4cad525c40.
Regression test commit: cbd9cb037399222d837fd2723df1dda2f9dcc935.

## Follow-up hardening (same Stage 945g/945h scope)

- [x] Preserve TypedArray.fill's single value conversion by writing its converted raw element directly to shared storage.
- [x] Route array-like TypedArray.set writes through the shared element writer and apply the destination offset in bounds checks.
- [x] Add overlapping shared TypedArray.set regression coverage and verify ArrayBuffer/DataView view construction from shared stores.
- [ ] CI run 7943 (Linux, macOS, Windows) is queued; no passing or failing conclusion is available yet.

Additional commits: 1f564c625b4df649419729730fd25eb1d913336c, f9622299219f3e5f940f23ef17cbffd5d603c6fc, 195423d50a296081e7d504f81bd4055999bc44ad, aec75e006fe7667ec52a46cc4519080ff53aad22, 3ab404de0733bf808fb8def71e44ee34efe623a4, a7b68ad79a96b1a50f4f2e8a60fa8c852e9c369d.

## Stage 945i — TypedArray copy-constructor shared-storage audit

**Status: implementation and regression tests committed; CI queued.**

- [x] Migrate same-constructor TypedArray copy construction from shared sources through bounded readBytes/writeBytes snapshots.
- [x] Migrate cross-constructor copy conversion to source indexed reads, preserving shared-store visibility and typed conversion semantics.
- [x] Extend the existing js/typedarrays_test.go coverage for same-type and cross-type copy construction from shared views.
- [x] Re-audit remaining direct `.data` references in TypedArray builtins: retained direct slices are restricted to branches where sharedData is nil; shared branches use backing-store accessors.
- [ ] Validate exact-head CI on Linux, macOS, and Windows; investigate and repair any failures.
- [ ] Continue auditing DataView, ArrayBuffer transfer/resize/detach and all constructor/species paths.

Implementation commit: eda5618dfa7ff0a1b95f8d7e27bef40887adf381.
Regression test commit: 83feb59cf985ff87ee06a4b19207bca93f95ee73.
CI run: 7949 (queued at last inspection).


## Stage 945j — Shared DataView bounds and access regression coverage

**Status: implementation and regression tests committed; CI status must be confirmed on the current head.**

- [x] Harden DataView index/width checks using subtraction-based bounds validation, avoiding integer overflow in `index + width`.
- [x] Extend the existing shared TypedArray integration test with DataView shared-store Uint8/Int8/Uint16/Uint32 reads and writes.
- [x] Cover oversized indices and access widths that exceed the view, expecting RangeError.
- [ ] Confirm CI execution for the latest code commit and resolve failures before marking validation complete.
- [ ] Continue auditing ArrayBuffer detach/transfer/resize semantics and shared DataView access widths.

Implementation commit: ba4855da6d7186d02319aba09a7ac5aa765e8430.
Regression test commit: 3ff1c1a12357c24924fced94d3845770eb0d376b.
Previously observed CI run 7949 remained queued on Windows, macOS, and Ubuntu at last inspection; this is not a passing result.


## Stage 945k — ArrayBuffer shared export and lifecycle guards

**Status: implementation and regression coverage committed; latest-head CI run not yet returned by the workflow lookup.**

- [x] Route Go byte-slice export of shared ArrayBuffer backing stores through an independent bytes snapshot; ordinary ArrayBuffer export behavior remains unchanged.
- [x] Make `ArrayBuffer.Detach()` return false for nil, already-detached, and shared backing stores; shared storage remains attached.
- [x] Extend the existing `TestSharedBackingStoreExportsAreSnapshots` to verify ArrayBuffer export isolation and shared detach rejection.
- [ ] Confirm CI for the latest code head; do not mark tests passed until the workflow reports completion.
- [ ] Continue auditing transfer/resize/grow and DataView lifecycle behavior before starting the public SharedArrayBuffer/Atomics surface.

Implementation commit: 21e4c80546f62dfb620bdb483434ce71122c3dcd.
Regression test commit: 24989a21ca813cbef0fe0e500a737e5868712dc5.


## Stage 945l — Overflow-safe view construction bounds

**Status: implementation and regression tests committed; GitHub Actions remains queued at the latest code head.**

- [x] Replace both DataView constructor `byteOffset + byteLen` checks with subtraction-based bounds validation after validating the offset.
- [x] Replace TypedArray-from-ArrayBuffer `byteOffset + length * elementSize` validation with `length <= (byteLength - byteOffset) / elementSize`, avoiding overflow in the multiplication.
- [x] Add regression cases for oversized DataView offsets/lengths and oversized Uint32Array offsets/lengths; retain the valid zero-length DataView-at-end case.
- [ ] Confirm CI completion and repair any failures; current latest-head runs are queued, not passed.
- [ ] Continue auditing ArrayBuffer lifecycle methods and all view-construction paths before expanding the SharedArrayBuffer/Atomics API.

Implementation commits: `7d11dac0d293c4936ad67baf8ad4be00f8549b54`, `1c1bbdf7a44f621c7833b161635d7410facae5ab`.
Regression test commits: `49a3fdf21e1ba5d949947a5f84f2f17b9660b964`, `bc0dd37cb462c43de7cbb335b1cf5c1d79daa55d`.

## Stage 945n — shared byte-store bounds and synchronization tests

**Status: regression coverage committed; runtime execution and exact-head CI pending.**

- [x] Add direct unit coverage for exact-boundary reads/writes, zero-length access at the end boundary, negative/out-of-range offsets, oversized ranges, and maximum-int offsets.
- [x] Cover rejection of negative allocation sizes.
- [x] Add concurrent readers/writers that assert reads never observe a partially written byte pattern; the store lock must make each operation atomic relative to other store operations.
- [x] Keep the tests in the existing `js/builtin_typedarrays_test.go`; no additional test file.
- [ ] Run focused shared-store tests, full CGO-disabled tests, race tests, and vet.
- [ ] Confirm exact-head Actions on Ubuntu, macOS, and Windows; investigate queued runners or failures without pausing further development.

Regression-test commit: `08eb13ffcaed5408e5752432403547cfafbbb021`.

### Stage 945n follow-up — Go byte export snapshot isolation

- [x] Add `TestSharedArrayBufferBytesReturnsIndependentSnapshot` in the existing `js/builtin_typedarrays_test.go`.
- [x] Verify mutating and extending the returned `ArrayBuffer.Bytes()` slice cannot mutate shared backing storage.
- [x] Verify each subsequent `Bytes()` call returns a fresh snapshot and shared backing storage rejects detachment.
- [ ] Run focused and full tests, race detector, vet, and confirm exact-head CI.

Regression-test commit: `01baf40f9289ebb76199bf38edf7d4882d2e0db3`.

### Stage 945o — shared multi-byte ArrayBuffer access regression tests

- [x] Cover shared-store `getUint32`/`setUint32` round trips in little-endian and big-endian order, including their byte layouts.
- [x] Cover signed 16-bit big-endian access through the same shared backing-store boundary.
- [x] Verify out-of-bounds multi-byte reads and writes fail rather than partially accessing the store.
- [x] Keep coverage in the existing `js/builtin_typedarrays_test.go`.
- [ ] Run focused tests, full CGO-disabled tests, race tests, vet, and confirm exact-head CI.

Regression-test commit: `c91d4ef9c5b707072976d32864027a65a582847a`.

### Stage 945o follow-up — concurrent multi-byte shared access

- [x] Add concurrent 32-bit shared-store readers/writers using two distinct bit patterns.
- [x] Assert every observed value is one complete written pattern, never a torn mixture.
- [x] Keep the regression test in the existing `js/builtin_typedarrays_test.go`.
- [ ] Run focused tests, full CGO-disabled tests, race tests, vet, and confirm exact-head CI.

Regression-test commit: `e904e288577211e46b3e2e0f8fc8d80b3313bf11`.

### Stage 945p — JavaScript DataView access over shared backing storage

- [x] Exercise the JavaScript-visible DataView `getUint32`/`setUint32` path against an internally provisioned shared byte store.
- [x] Cover both little-endian and big-endian byte layouts.
- [x] Cover Float64 round-trip through the same shared backing store.
- [x] Keep the regression test in the existing `js/builtin_typedarrays_test.go`.
- [ ] Run focused tests, full CGO-disabled tests, race tests, vet, and confirm exact-head CI.

Regression-test commit: `dac2798b9765b961d0080a8ca5b61cd835299be1`.

### Stage 945p follow-up — DataView offset and numeric-width coverage

- [x] Exercise a DataView with a non-zero byte offset over shared storage.
- [x] Cover signed 16-bit little-endian access and Float32 big-endian access through JavaScript-visible methods.
- [x] Verify the resulting bytes at the translated backing-store offsets.
- [ ] Run focused tests, full CGO-disabled tests, race tests, vet, and confirm exact-head CI.

Regression-test commit: `a2a23d408a51097aee2eb2fc54e915554e2247c6`.

### Stage 945p follow-up — shared DataView BigInt access

- [x] Exercise JavaScript-visible `getBigInt64` / `setBigInt64` on shared backing storage.
- [x] Exercise `getBigUint64` / `setBigUint64` with a value above the signed 64-bit range.
- [x] Verify signed little-endian and unsigned big-endian backing bytes on a non-zero-offset view.
- [ ] Run focused tests, full CGO-disabled tests, race tests, vet, and confirm exact-head CI.

Regression-test commit: `4df06885558b4f633dd032621c48497bf658bb1e`.

### Stage 945p follow-up — DataView index and conversion boundaries

- [x] Verify fractional DataView indices use integer-index conversion before access.
- [x] Verify BigInt setter converts index and value before reporting an out-of-bounds access.
- [x] Verify very large safe-integer indices fail with `RangeError` without overflowing access-width arithmetic.
- [ ] Run focused tests, full CGO-disabled tests, race tests, vet, and confirm exact-head CI.

Regression-test commit: `a0eacacd8df93b072ae792968743650163512997`.

### Stage 945p follow-up — TypedArray shared-store operation coverage

- [x] Audit direct `ArrayBuffer.data` access in TypedArray builtins; byte-copy paths are guarded by `sharedData == nil`, while shared paths use locked read/write helpers or indexed accessors.
- [x] Exercise shared-backed TypedArray indexed writes, `set`, `copyWithin`, and `reverse`.
- [x] Verify `slice` and `toSorted` produce correct independent ordinary TypedArray results.
- [x] Verify final bytes in the shared store after the mutating operations.
- [ ] Run focused tests, full CGO-disabled tests, race tests, vet, and confirm exact-head CI.

Regression-test commit: `1fa7a11be092966bc0b58f441ea63da1a88fc818`.

### Stage 945p follow-up — callback and copy methods on shared TypedArrays

- [x] Exercise `map`, `filter`, `reduce`, and `forEach` on a shared-backed Uint8Array.
- [x] Exercise mutating `fill` and `sort` against shared backing storage.
- [x] Verify `with` returns a separate copy and leaves the shared source unchanged.
- [x] Verify the final backing-store bytes after callback and mutation methods.
- [ ] Run focused tests, full CGO-disabled tests, race tests, vet, and confirm exact-head CI.

Regression-test commit: `311736a0d837695c325b3fd3dc54006199f928d8`.
