# Stage 955 — TypedArray Species content-type validation

**Status: implementation fix and regression coverage committed; runtime validation and CI pending.**

## Finding

The shared `typedArraySpeciesCreate` helper created and validated the returned TypedArray object and detached backing buffer, but did not compare the source and destination TypedArray content types. The Number/BigInt distinction is observable and must be preserved by Species creation.

This affected the common helper used by `map`, `filter`, `slice`, and `subarray`. A Number TypedArray could therefore accept a BigInt TypedArray Species result (and vice versa) instead of throwing a TypeError.

## Changes

- [x] Update `typedArraySpeciesCreate` to call `checkTypedArrayMixBigInt` after constructing the destination.
- [x] Add `TestTypedArraySpeciesCreateRejectsBigIntContentTypeMismatch` to the existing `js/builtin_typedarrays_test.go`.
- [x] Cover Number-to-BigInt mismatch for map, filter, slice, and subarray.
- [x] Cover the reverse BigInt-to-Number mismatch for slice.
- [x] Keep coverage in the existing TypedArray test file; no new test file.
- [ ] Run focused and full Go tests, race detector, and vet.
- [ ] Verify exact-head GitHub Actions on Ubuntu, macOS, and Windows; repair failures and continue.

Implementation commit: `fefd680c76b02bb8293e116a4adda9f4274c06a8`.
Regression-test commit: `4942b23ac84fffe647c467cee7d0b92fdc6dc89f`.

## Next

Continue auditing detached-buffer rechecks during Species constructor side effects and the TypedArray copy methods. Treat all CI failures as repair work, not as a reason to stop development.
