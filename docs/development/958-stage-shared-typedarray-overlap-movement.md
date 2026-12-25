# Stage 958 — Shared TypedArray overlapping movement and view boundaries

## Scope

Audit TypedArray.prototype.copyWithin and reverse for shared backing stores, overlapping ranges, and non-zero-offset views.

## Findings and coverage

- [x] Confirm copyWithin snapshots the source byte range before writing an overlapping destination range on a shared backing store.
- [x] Confirm reverse routes shared elements through the shared backing-store accessors rather than ordinary typed-slice memory.
- [x] Add a regression case combining a non-zero-offset Uint8Array view, overlapping copyWithin, reverse, and protected prefix/suffix bytes.
- [x] Keep coverage in js/typedarrays_test.go; no additional test file.
- [ ] Run focused/full Go tests, race detector, and vet.
- [ ] Confirm exact-head CI on Ubuntu, macOS, and Windows; repair failures and continue.

## Implementation decision

This audit found no demonstrated runtime defect in the reviewed copyWithin/reverse paths. Stage 958 therefore adds targeted regression coverage without changing runtime code. Automated test and CI validation remain pending.

Regression commit: 218ffdd920f9703ac576a4bf837c4c72cb24da72.
