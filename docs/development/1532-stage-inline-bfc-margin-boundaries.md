# Stage 1532 — inline and BFC boundaries in one empty-margin chain

## Goal

Exercise inline-content boundaries and a nested block formatting context (BFC) together, after nested `display:contents` wrappers are flattened. The top and bottom edge collectors must independently stop at their corresponding inline boundaries, and the BFC's descendant margins must remain contained.

## Change

Added `TestLayoutEmptyMarginStrutsRespectInlineAndBFCBoundariesTogether` to the existing `layout_test.go`.

The fixture combines:
- leading text promoted through nested `display:contents`;
- a nested `display:flow-root` promoted through nested wrappers;
- a child inside the BFC with large positive top and bottom margins;
- trailing inline content promoted through nested wrappers.

Expected external edge extrema remain the outer box's authored margins: +11px top and +13px bottom. This verifies that neither the inline boundaries nor the nested BFC's descendant margins leak into the external edge struts.

No production code change and no new test file.

## Status

- [x] Regression source added.
- [x] Development plan and roadmap updated.
- [ ] Focused local test passed.
- [ ] Full local test suite passed.
- CI is intentionally ignored.

## Validation

```sh
go test ./... -run '^TestLayoutEmptyMarginStrutsRespectInlineAndBFCBoundariesTogether$' -count=1 -v
go test ./... -count=1 -v -timeout 10s
```
