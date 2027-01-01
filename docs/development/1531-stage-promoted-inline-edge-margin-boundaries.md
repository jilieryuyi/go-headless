# Stage 1531 — independent inline boundaries across nested contents wrappers

## Goal

Verify the top and bottom parent-edge margin collectors independently respect inline content promoted through nested `display:contents` wrappers. Leading inline text must stop top-edge propagation; trailing inline content must stop bottom-edge propagation. A `display:none` sibling with extreme margins must not alter either edge.

## Change

Added `TestLayoutEmptyMarginStrutsStopAtBothPromotedInlineEdges` to the existing `layout_test.go`.

The integrated fixture combines:
- leading inline text inside nested `display:contents` wrappers;
- an empty first block with a large top margin;
- a hidden sibling with extreme positive margins;
- an empty last block inside nested `display:contents` wrappers;
- trailing inline content inside nested wrappers.

Expected external edge extrema remain the parent's authored top margin (+11px) and bottom margin (+13px).

No production code change and no new test file.

## Status

- [x] Regression source added.
- [x] Development plan and roadmap updated.
- [ ] Focused local test passed.
- [ ] Full local test suite passed.
- CI is intentionally ignored.

## Validation

```sh
go test ./... -run '^TestLayoutEmptyMarginStrutsStopAtBothPromotedInlineEdges$' -count=1 -v
go test ./... -count=1 -v -timeout 10s
```
