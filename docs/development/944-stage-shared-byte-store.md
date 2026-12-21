# Stage 944 — Introduce synchronized shared byte storage

**Status: primitive and focused tests added; not yet connected to JavaScript objects.**

## Changes

- Added private `sharedByteStore` with a mutex-protected byte slice. The constructor returns an error for negative sizes instead of depending on a Runtime-specific RangeError helper.
- Added bounded `readAt` and `writeAt` operations that copy data and never return a mutable backing-slice alias.
- Added a locked byte-length accessor and a negative-size regression test.
- Added focused tests to the existing `js/typedarrays_test.go` rather than creating another test file.
- Added a concurrent read/write test that checks each copied four-byte observation is internally consistent.

## Safety boundary

This primitive is only a foundation. Existing ArrayBuffer, TypedArray and DataView objects still access `arrayBufferObject.data` directly. No JavaScript-visible SharedArrayBuffer constructor is installed, and no cross-Runtime sharing claim is made yet.

## Validation still required

- Run focused Go tests and `go test -race` for the new storage tests.
- Integrate the store into all relevant buffer/view accessors.
- Verify the complete existing TypedArray/DataView test suite and ordinary ArrayBuffer behavior.
- Run full tests, race tests, vet and Linux/Windows/macOS CI.

## Next stage

Stage 945: migrate internal byte access to a storage abstraction while preserving the existing fast path for ordinary ArrayBuffers; close all unsafe alias escape paths before exposing shared buffers.
