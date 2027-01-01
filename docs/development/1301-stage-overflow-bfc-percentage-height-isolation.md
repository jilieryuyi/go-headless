# Stage 1301 — overflow-established BFC percentage height isolation

## Goal

Verify that an intermediate auto-height BFC established by `overflow: hidden`, rather than `display: flow-root`, also does not make a grandchild content-box percentage min/max constraint resolvable.

## Regression

Added `TestLayoutNestedBFCOverflowAutoHeightWrapperDoesNotResolveGrandchildContentBoxPercentageMinMaxHeight` to existing `layout_test.go`.

The test reuses the established nested two-wrapper geometry, but changes the inner wrapper's BFC trigger to `overflow: hidden`. It verifies:
- Outer/middle/wrapper/nested/inner content heights remain 400/200/130/130/40px.
- Inner vertical padding/borders remain 30px.
- The nested wrapper's 60px filler is a direct child.
- Inner content-box percentage min-height 60% and max-height 40% remain unresolved through the overflow-established auto-height BFC.
- If incorrectly resolved against 130px, min-over-max would produce 78px rather than the expected natural 40px.

## Acceptance

- [x] Add the overflow-established BFC regression to existing `layout_test.go`.
- [x] Preserve explicit ancestry, filler, and geometry assertions.
- [x] Reuse existing test file; no production layout change.
- [ ] Run focused Stage 1300/1301 tests and full local Go tests.
- [ ] Run `go vet ./...` and record actual output.
- CI results ignored.

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**
