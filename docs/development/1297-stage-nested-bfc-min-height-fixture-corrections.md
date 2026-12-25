# Stage 1297 — nested BFC percentage min-height fixture corrections

## Reported failures

The user reported two geometry assertion failures:

1. `TestLayoutNestedBFCResolvedPercentageMaxHeightDoesNotResolveGrandchildPercentageMinHeight`: actual wrapper content height was 130px, while the test expected 70px.
2. `TestLayoutNestedBFCResolvedPercentageMaxHeightDoesNotResolveGrandchildContentBoxPercentageMinHeight`: actual wrapper content height was 70px, while the test expected 130px.

## Corrections

- The first fixture already contains a 60px `.wrapper-filler` direct child, in addition to the inner box's 70px outer height. Its wrapper auto content height is therefore 130px; corrected the assertion and expected diagnostic.
- The second fixture's intended 130px geometry depends on the same 60px sibling. The current main-branch fixture contains that sibling; strengthened the test to locate the `div` and assert it is a direct child of the wrapper, preventing accidental removal or promotion from silently invalidating the geometry.
- No production layout code changed. Tests remain in the existing `layout_test.go`.

## Acceptance

- [x] Correct the first wrapper-height expectation from 70px to 130px.
- [x] Explicitly assert the second fixture's 60px wrapper filler exists and is a direct child.
- [x] Preserve the 400/200/130/40/30 expected geometry.
- [x] Record the reported failure and fix in `bugfix.md` and `DEVELOPMENT_PLAN.md`.
- [ ] Run both reported tests locally.
- [ ] Run the full local Go test suite and `go vet ./...`.
- CI results ignored by project instruction.

**Status: FIX COMMITTED; LOCAL VALIDATION PENDING.**
