# Stage 1475 — Top-edge strut stops at first-child BFC

## Finding

Stage 1474 prevented recursion into a descendant BFC but continued scanning later siblings. That is not correct for parent/first-child top-margin adjacency: once the first in-flow child establishes a BFC, later siblings cannot become top-edge-adjacent through that boundary.

## Change

`emptyBlockTopMarginStrut` now returns the accumulated strut immediately when it encounters the first descendant BFC instead of skipping it and continuing to later siblings.

## Regression

Added `TestLayoutEmptyTopMarginStrutDoesNotSkipPastFirstChildBFC` to the existing `layout_test.go`:

- outer top margin: +12px;
- first child BFC top margin: +90px;
- later empty sibling top margin: +70px;
- expected outer top-edge strut: `(+12, 0)`.

Neither the BFC margin nor the later sibling margin may leak into the outer top-edge strut.

## Progress

- [x] Stop top-edge traversal at the first descendant BFC.
- [x] Add regression to existing layout tests.
- [x] Update roadmap and bugfix tracker.
- [ ] Run focused top-edge BFC tests and signed-extrema regression.
- [ ] Run full suite: `go test ./... -count=1 -v -timeout 10s`.

CI results are intentionally ignored. Local validation is pending.
