# Stage 951 — TypedArray.filter Species destination views

**Status: implementation and regression committed; runtime validation and exact-head CI pending.**

## Finding

`TypedArray.prototype.filter()` correctly collected selected source element bytes, but when a custom `Symbol.species` constructor returned a different TypedArray view, the copy loop wrote through the raw typed-array storage at index `i`. That bypassed the destination view's offset and shared-store access path.

## Changes

- [x] Copy filtered values through `ret._putIdx(i, ...)`, preserving destination offset and shared backing-store access.
- [x] Read the temporary selected values through `keptTa._getIdx(i)`.
- [x] Add `TestSharedTypedArrayFilterSpeciesHonorsDestinationOffset` to `js/typedarrays_test.go`.
- [x] Verify custom Species returns a non-zero-offset view over the same shared backing store and assert both result values and complete backing bytes.
- [x] Keep related coverage in the existing TypedArray test file.
- [ ] Run focused tests, full CGO-disabled tests, race detector, and vet.
- [ ] Verify exact-head CI on Ubuntu, macOS, and Windows; repair failures and continue.
- [ ] Audit other Species-created destination writes and shared/ordinary cross-store copies.

Implementation commit: `04234f8c22c1de2fa1d9084e80178f7c20cb3d39`.
Regression commit: `219c44d1f8f5c05f25274d7825d95a019c02b570`.
