# Stage 954 — TypedArray map/filter Species validation and ordering

**Status: regression tests committed; implementation audit complete; runtime validation and CI pending.**

## Audit

`map` creates its Species destination before invoking the callback, whereas `filter` collects selected values first and creates its Species destination after callback processing. Both paths must reject a Species constructor that returns a non-TypedArray or a TypedArray whose length is too small.

The current implementation routes both operations through `typedArrayCreate`, which validates the returned object, detached backing buffer, and minimum requested length. This stage adds regression coverage around those shared guarantees and the observable ordering difference; no implementation change is justified unless runtime tests expose a failure.

## Changes

- [x] Add `TestTypedArrayMapAndFilterSpeciesValidationAndOrdering` to the existing `js/builtin_typedarrays_test.go` file.
- [x] Verify `map` rejects an undersized Species destination.
- [x] Verify `map` rejects a non-TypedArray Species result.
- [x] Verify `filter` rejects an undersized Species destination after callbacks have run.
- [x] Verify `filter` rejects a non-TypedArray Species result.
- [x] Verify map Species construction occurs before callback invocation.
- [ ] Run focused and full Go test suites, race detector, and vet.
- [ ] Verify exact-head CI on Ubuntu, macOS, and Windows; repair failures and continue.

Regression-test commit: `ac86b350b015b8a3217a1a53f12e7a985facf179`.

## Next

Audit TypedArray `slice` and `subarray` Species destination validation and detached-buffer rechecks, then consolidate any uncovered cases into the existing TypedArray test files.
