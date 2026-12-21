# Stage 945m — ArrayBuffer detach and view lifecycle audit

## Scope

Verify the observable state of ArrayBuffer-backed TypedArray and DataView objects after detachment, and continue the pre-SharedArrayBuffer lifecycle audit.

## Changes

- Added `TestArrayBufferDetachViewLifecycle` to the existing `js/typedarrays_test.go`.
- The test checks normal view metadata before detachment; after detachment it verifies ArrayBuffer byteLength and TypedArray length/byteLength/byteOffset become zero, indexed TypedArray access is unavailable, the views retain their buffer identity, and DataView metadata/data access throws TypeError.

## Verification

- Regression test commit: `3647606622b38154ff864158ae69ffba902fa3e0`.
- Focused tests, full CGO-disabled tests, race tests, vet, and exact-head CI are still pending. The latest observed GitHub Actions run is queued on Ubuntu, Windows, and macOS; queued is not a pass.

## Remaining work

- Run the new focused lifecycle regression and broader Go validation.
- Continue auditing direct storage and view arithmetic.
- Do not mark the SharedArrayBuffer/Atomics prerequisites complete until CI and local validation are confirmed.

## Follow-up: host export after detachment

The audit found that the ordinary TypedArray Go export path could expose the old typed Go slice after the backing ArrayBuffer was detached. The ArrayBuffer clears its own data field, but the view's internal typed slice may retain the old storage.

- Fixed `typedArrayObject.export` to return a zero-length slice of the correct element type when the backing buffer is detached.
- Added `TestDetachedTypedArrayExportDoesNotExposeBackingBytes` in the existing `js/typedarrays_test.go`, using a non-zero-offset view to ensure the stale slice cannot escape.
- Implementation commit: `8c2a5a3b9e780a707c637f065da44c6891a6ee88`.
- Regression test commit: `039c8255280988620e64301ab1bdb39c0466558b`.
- Runtime tests and CI remain pending; this is not yet marked verified.

