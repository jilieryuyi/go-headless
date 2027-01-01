# Stage 1534 — signed margin extrema at overflow:clip inline boundaries

## Goal

Extend the Stage 1533 inline-edge regression beyond positive-only margins. Verify that signed margin struts preserve both their positive maximum and negative minimum on the edge that remains collapsible, while the edge interrupted by inline content retains only the clip container's own authored margin.

## Coverage

Added `TestLayoutOverflowClipInlineEdgesPreserveMixedSignedMarginExtrema` to the existing `layout_test.go`.

Four cases cover:
- Leading inline text blocks top propagation; the bottom edge retains the empty descendant's negative bottom margin.
- Trailing inline content blocks bottom propagation; the top edge retains the empty descendant's negative top margin.
- Negative clip margins combined with positive descendant margins at a leading boundary.
- The corresponding trailing-boundary case.

All inline content is nested through `display:contents`. No production code change or new test file.

## Status

- [x] Regression source added.
- [x] Development plan and roadmap updated.
- [ ] Focused local test passed.
- [ ] Full local test suite passed.
- CI is intentionally ignored.

## Validation

```sh
go test ./... -run '^TestLayoutOverflowClipInlineEdgesPreserveMixedSignedMarginExtrema$' -count=1 -v
go test ./... -run '^TestLayoutOverflowClip' -count=1 -v
go test ./... -count=1 -v -timeout 10s
```
