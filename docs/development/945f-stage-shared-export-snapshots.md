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
