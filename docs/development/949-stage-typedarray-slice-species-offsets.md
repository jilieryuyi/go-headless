# Stage 949 — TypedArray slice Species destination offsets

**Status: implementation fix and colocated regression committed; runtime validation and exact-head CI pending.**

## Finding

The same-element-type fast path in `TypedArray.prototype.slice()` copied bytes to the beginning of the destination backing buffer. A custom `Symbol.species` constructor may return a TypedArray view with a non-zero byte offset (including a view over the same shared backing store). Writing at backing offset zero violates the destination view's indexed element range and can overwrite unrelated bytes.

## Changes

- [x] Shared-store slice copies now write at `dst.offset * dst.elemSize`.
- [x] Ordinary-buffer slice copies now copy into the destination view's byte offset as well.
- [x] Add `TestSharedTypedArraySliceSpeciesHonorsDestinationOffset` to the existing `js/typedarrays_test.go`.
- [x] Regression creates a Species result at a non-zero offset over the same shared backing store and verifies the destination view and complete backing bytes.
- [x] Add a separate ordinary-ArrayBuffer regression for the same custom Species destination-offset case.
- [x] Keep tests consolidated in the existing TypedArray test file.
- [ ] Run focused tests, full CGO-disabled tests, race detector, and vet.
- [ ] Verify exact-head CI on Ubuntu, macOS, and Windows; fix failures and continue.
- [ ] Audit other same-type bulk-copy fast paths for destination-view offsets and custom Species aliasing.

This fix addresses destination offset handling in the `slice` fast path only. It does not establish complete Species conformance, SharedArrayBuffer public API support, or Atomics semantics.

Implementation commit: `00d948c228bdbbef381a429ecbe16160a3ad4000`.
Regression-test commit: `30c07eaa330f7f69bda1b0d010803f9e99133bd8`.

Additional ordinary-buffer regression commit: `ff5ab0f188628b34c6df6b8af206b652769771ad`.
