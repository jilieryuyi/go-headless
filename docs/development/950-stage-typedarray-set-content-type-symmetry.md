# Stage 950 — TypedArray.set Number/BigInt content-type symmetry

**Status: implementation and colocated regression committed; runtime validation and exact-head CI pending.**

## Finding

The TypedArray source/target content-type guard rejected BigInt source to Number destination, but did not reject the reverse direction at the same preflight stage. The per-element conversion could still throw, but the guard was asymmetric with the TypedArray content-type requirement.

## Changes

- [x] Compare source and destination BigInt content-type classification symmetrically in `checkTypedArrayMixBigInt`.
- [x] Add `TestTypedArraySetRejectsNumberBigIntContentTypeMixing` to the existing `js/typedarrays_test.go`.
- [x] Verify both Number-to-BigInt and BigInt-to-Number `set` calls throw TypeError and leave destination contents unchanged.
- [x] Keep related tests consolidated in the existing TypedArray test file.
- [ ] Run focused tests, full CGO-disabled tests, race detector, and vet.
- [ ] Verify exact-head CI on Ubuntu, macOS, and Windows; repair failures and continue.
- [ ] Continue auditing bulk-copy algorithms and species destinations for view offsets, aliasing, and conversion ordering.

Implementation commit: `7e22e23ff116f45db413355b2b8d18b6376fd441`.
Regression commit: `7500175805c8d98f98211043daca582df8d1a2bb`.
