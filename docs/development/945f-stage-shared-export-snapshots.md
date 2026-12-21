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
