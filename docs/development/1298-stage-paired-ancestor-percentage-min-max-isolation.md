# Stage 1298 — paired ancestor percentage min/max isolation

## Goal

Extend the nested BFC definiteness matrix: paired percentage `min-height` and `max-height` on an intermediate auto-height BFC must not make that BFC's used height definite for a grandchild's content-box percentage min/max constraints.

## Regression

Added `TestLayoutNestedBFCResolvedPercentageMinMaxHeightDoesNotResolveGrandchildContentBoxPercentageMinMaxHeight` to the existing `layout_test.go`.

The fixture retains the established 400/200/130/40/30 geometry:
- Outer content height: 400px.
- Middle has `min-height: 25%; max-height: 50%`, with 200px used content height due to its maximum while its specified height remains auto.
- Inner's outer height is 70px; a 60px direct wrapper sibling makes wrapper content height 130px.
- A separate 260px middle sibling triggers the max-height clamp.
- Inner has content-box `min-height: 60%; max-height: 40%`; neither percentage may resolve against the wrapper's 130px used auto height.
- Inner natural content remains 40px with 30px vertical padding/borders; if resolved, min-over-max would make content 78px.

## Acceptance

- [x] Add the regression to existing `layout_test.go`.
- [x] Cover paired percentage min/max on both the intermediate ancestor and grandchild content box.
- [x] Preserve explicit ancestry and geometry assertions.
- [x] No new test file and no production layout change.
- [ ] Run focused Stage 1297/1298 tests and full local Go tests.
- [ ] Run `go vet ./...` and record actual output.
- CI results ignored.

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**
