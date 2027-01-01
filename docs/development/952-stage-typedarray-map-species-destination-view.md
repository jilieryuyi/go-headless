# Stage 952 — TypedArray.map Species destination views

**Status: regression coverage committed; implementation path audited; runtime validation and exact-head CI pending.**

## Audit

`TypedArray.prototype.map()` already routes callback results through `dst._putIdx(i, value)`. Unlike the older `filter()` Species copy loop, this path uses the destination TypedArray's indexed accessor and therefore applies its view offset and shared-store write path.

## Changes

- [x] Add `TestSharedTypedArrayMapSpeciesHonorsDestinationOffset` to the existing `js/typedarrays_test.go`.
- [x] Exercise a custom Species constructor returning a non-zero-offset view over the same shared backing store.
- [x] Verify mapped values, source-view values after aliasing writes, and all backing bytes.
- [x] Confirm `map()` writes through `_putIdx`; no implementation change was needed for this path.
- [x] Keep tests consolidated in the existing TypedArray test file.
- [ ] Run focused tests, full CGO-disabled tests, race detector, and vet.
- [ ] Verify exact-head CI on Ubuntu, macOS, and Windows; repair failures and continue.
- [ ] Continue auditing `set()` overlap/cross-width behavior and Species conversion/error paths.

Regression commit: `6689db33dffce5f2e1131e49e4d56d4f99433d2a`.
