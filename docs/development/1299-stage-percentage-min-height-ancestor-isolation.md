# Stage 1299 — percentage min-height ancestor isolation

## Goal

Complete the paired-constraint ancestor matrix with the min-height-dominant case: an intermediate auto-height BFC has percentage `min-height: 50%` and `max-height: 25%`, while a grandchild content-box BFC has percentage min/max constraints of its own.

## Regression

Added `TestLayoutNestedBFCResolvedPercentageMinHeightDoesNotResolveGrandchildContentBoxPercentageMinMaxHeight` to the existing `layout_test.go`.

The fixture preserves the established geometry:
- Outer content height: 400px.
- Middle's percentage min-height computes to 200px and wins over its 100px percentage max-height (CSS min-over-max precedence); its specified height remains auto.
- Wrapper content height remains 130px (70px inner outer height plus a 60px direct child).
- Inner content-box min-height 60% and max-height 40% must remain unresolved through the wrapper's used auto height.
- Inner natural content remains 40px with 30px vertical padding/borders; if resolved against 130px, min-over-max would make it 78px.

## Acceptance

- [x] Add the min-height-dominant ancestor paired-constraint regression to existing `layout_test.go`.
- [x] Assert the wrapper filler exists and is a direct child.
- [x] Preserve 400/200/130/40/30 geometry and grandchild height checks.
- [x] No new test file and no production layout change.
- [ ] Run focused Stage 1298/1299 tests and full local Go tests.
- [ ] Run `go vet ./...` and record actual output.
- CI results ignored.

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**
