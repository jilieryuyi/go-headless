# Stage 1300 — multiple auto-height BFC wrapper isolation

## Goal

Extend the nested BFC percentage-height definiteness coverage from one intermediate auto-height wrapper to two consecutive auto-height BFC wrappers. Neither wrapper's used height may make a grandchild content-box percentage min/max constraint resolvable.

## Regression

Added `TestLayoutNestedBFCMultipleAutoHeightBFCWrappersDoNotResolveGrandchildContentBoxPercentageMinMaxHeight` to the existing `layout_test.go`.

The fixture keeps the established 400/200/130/130/40/30 geometry:
- Outer content height: 400px.
- Middle content height: 200px, constrained by percentage max-height.
- Wrapper and nested wrapper are both auto-height BFCs with 130px used content height.
- The nested wrapper contains the 70px inner outer box and a 60px direct filler.
- Inner content-box percentage min-height 60% and max-height 40% must remain unresolved through both auto-height wrappers.
- Inner natural content remains 40px with 30px vertical padding/borders; resolving against 130px would make min-height win at 78px.

The test asserts each direct-child relationship in the BFC ancestry and the direct filler relationship.

## Acceptance

- [x] Add a two-consecutive-auto-wrapper regression to existing `layout_test.go`.
- [x] Assert wrapper and nested wrapper are each 130px.
- [x] Assert inner content remains 40px and vertical edges remain 30px.
- [x] Assert the 60px filler is a direct child of the nested wrapper.
- [x] No new test file and no production layout change.
- [ ] Run focused Stage 1298–1300 regressions and full local Go tests.
- [ ] Run `go vet ./...` and record actual output.
- CI results ignored.

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**
