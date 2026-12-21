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
