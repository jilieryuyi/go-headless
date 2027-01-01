# Stage 1477 — Bottom-edge BFC boundaries through display:contents

## Goal

Exercise bottom-edge margin-strut reconstruction when a descendant BFC is exposed through flattened `display:contents` wrappers, including trailing inline content.

## Regression

Added `TestLayoutEmptyBottomMarginStrutStopsAtBFCThroughDisplayContents` to the existing `layout_test.go` with two subcases:

1. The nested `display:contents` chain ends in a `display:flow-root` descendant.
2. The same flattened BFC is followed by trailing inline text, which prevents it from being the last in-flow block child for parent/child bottom-edge adjacency.

The outer block has `margin-bottom:12px`; the nested BFC has `margin-bottom:90px`; its inner empty child has `margin-bottom:-40px`. In both cases, the outer bottom-edge strut must remain `(+12, 0)`.

## Progress

- [x] Add both subcases to existing layout tests.
- [x] Update roadmap and bugfix tracker.
- [ ] Run focused top/bottom display:contents BFC tests.
- [ ] Run signed-extrema regression and full suite: `go test ./... -count=1 -v -timeout 10s`.

No production code change. CI results are intentionally ignored; local validation is pending.
