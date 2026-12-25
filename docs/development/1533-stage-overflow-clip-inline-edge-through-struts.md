# Stage 1533 — overflow:clip through-struts stop at promoted inline edges

## Problem

The overflow:clip through-strut optimization counted only in-flow block children. Inline content is intentionally absent from that count. Consequently, a clip container with one empty block plus leading or trailing inline content could satisfy the one-block-child condition and incorrectly merge the empty block's top and bottom margins through both clip edges.

## Fix

Both `emptyBlockTopMarginStrut` and `emptyBlockBottomMarginStrut` now require the candidate empty descendant to be both the first and last in-flow block child before merging its complete through-strut. The first/last edge helpers account for flattened inline content and therefore reject the optimization when either edge is interrupted.

## Regression coverage

Added `TestLayoutOverflowClipEmptyThroughStrutStopsAtPromotedInlineEdges` to the existing `layout_test.go`.

- Leading inline text inside nested `display:contents` blocks top-edge propagation; the bottom edge can still collect the empty descendant's bottom margin.
- Trailing inline content inside nested `display:contents` blocks bottom-edge propagation; the top edge can still collect the empty descendant's top margin.

No new test file.

## Status

- [x] Production guard updated on both edges.
- [x] Regression source added.
- [x] Development plan and roadmap updated.
- [ ] Focused local test passed.
- [ ] Full local test suite passed.
- CI is intentionally ignored.

## Validation

```sh
go test ./... -run '^TestLayoutOverflowClipEmptyThroughStrutStopsAtPromotedInlineEdges$' -count=1 -v
go test ./... -count=1 -v -timeout 10s
```
