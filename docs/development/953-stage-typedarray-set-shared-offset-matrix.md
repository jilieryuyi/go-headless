# Stage 953 — TypedArray.set shared view offset and width matrix

**Status: regression coverage committed; implementation audit complete; runtime validation and exact-head CI pending.**

## Audit

`TypedArray.prototype.set()` has distinct paths for ordinary same-type copies, ordinary cross-type conversions, and operations where either source or destination uses the synchronized shared byte store. Existing tests cover overlapping ordinary cross-width copies and basic shared same-type overlap, but did not exercise the full source/destination storage and view-offset matrix together.

The implementation snapshots source values whenever shared storage is involved, then writes through the destination's shared element helper or ordinary typed-array setter. The new regression checks these branches without requiring a runtime change.

## Changes

- [x] Add `TestTypedArraySetSharedBackingStoreOffsetAndWidthMatrix` to the existing `js/typedarrays_test.go` module test file.
- [x] Cover a non-zero-offset shared Uint16Array source copied into a non-zero-offset shared Uint8Array destination.
- [x] Cover shared-source to ordinary-destination and ordinary-source to shared-destination conversions.
- [x] Verify element values and the complete shared destination byte snapshot, including untouched prefix/suffix bytes.
- [x] Keep the regression alongside existing TypedArray.set tests; no new test file.
- [ ] Run focused TypedArray.set tests and the full CGO-disabled Go test suite.
- [ ] Run `go test -race` and `go vet`.
- [ ] Verify exact-head GitHub Actions on Ubuntu, macOS, and Windows; fix failures and continue development.

Regression-test commit: `f3e91f70b88cdbc81a2d9992ea95cad524d6910e`.

## Next

Continue the TypedArray Species conversion/error audit, then re-check detached-buffer behavior in bulk-copy paths before considering the SharedArrayBuffer/Atomics public API.
