# Stage 1303 — float-established BFC percentage height isolation

## Goal

Cover the float formatting-context trigger in the nested auto-height percentage-height isolation regression family.

## Regression

Added `TestLayoutNestedBFCFloatAutoHeightWrapperDoesNotResolveGrandchildContentBoxPercentageMinMaxHeight` to the existing `layout_test.go`. The nested wrapper now uses `float: left; width: 100%`, establishing a BFC through floating rather than through `display`.

Assertions retain the complete ancestry and direct-child filler checks and verify outer/middle/wrapper/nested/inner content heights of 400/200/130/130/40px, with 30px inner vertical edges. The inner content-box percentage min/max constraints must remain unresolved.

## Acceptance

- [x] Add float-established BFC regression to existing `layout_test.go`.
- [x] Preserve ancestry, filler, and geometry assertions.
- [x] No production layout change or new test file.
- [ ] Run focused Stage 1302/1303 regressions, full local Go tests, and vet.
- CI results ignored.

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**
