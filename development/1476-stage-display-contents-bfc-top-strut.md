# Stage 1476 — BFC top-edge boundary through display:contents

## Goal

Verify that the Stage 1475 first-child BFC stopping rule still works when the BFC is exposed through one or more `display:contents` wrappers.

## Regression

Added `TestLayoutEmptyTopMarginStrutStopsAtBFCThroughDisplayContents` to the existing `layout_test.go`:

- `.outer` has `margin-top:12px`;
- two nested wrappers use `display:contents`;
- the first flattened child is a `display:flow-root` with `margin-top:90px`;
- a later sibling has `margin-top:70px`;
- expected outer top-edge strut: `(+12, 0)`.

The test protects both flattened-child discovery and the rule that later siblings cannot cross the first-child BFC boundary.

## Progress

- [x] Add regression to existing layout tests.
- [x] Update roadmap and bugfix tracker.
- [ ] Run focused display:contents and first-child BFC tests.
- [ ] Run signed-extrema regression and full suite: `go test ./... -count=1 -v -timeout 10s`.

No production code change in this stage. CI results are intentionally ignored; local validation is pending.
