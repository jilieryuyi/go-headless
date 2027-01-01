# Stage 1530 — trailing inline content blocks empty bottom-edge collapse

## Goal

Complete the bottom-edge counterpart to the existing leading-inline-text top-edge regression. After flattening nested `display:contents` wrappers, non-whitespace text or an inline-level element after the final empty block must prevent that block's bottom margin from propagating through the parent's bottom edge. CSS whitespace-only text remains transparent.

## Change

Added table-driven `TestLayoutEmptyBottomMarginStrutStopsAtTrailingInlineContentThroughDisplayContents` to the existing `layout_test.go`.

Cases:
- Trailing non-whitespace text: only the parent's authored +12px bottom margin remains on the external edge.
- Trailing inline element: likewise blocks the empty child's +90px bottom margin.
- Trailing CSS whitespace: remains transparent, so the empty child's +90px margin reaches the bottom edge.

No production code change and no new test file.

## Status

- [x] Regression source added.
- [x] Development plan and roadmap updated.
- [ ] Focused local test passed.
- [ ] Full local test suite passed.
- CI is intentionally ignored.

## Validation

```sh
go test ./... -run '^TestLayoutEmptyBottomMarginStrutStopsAtTrailingInlineContentThroughDisplayContents$' -count=1 -v
go test ./... -count=1 -v -timeout 10s
```
