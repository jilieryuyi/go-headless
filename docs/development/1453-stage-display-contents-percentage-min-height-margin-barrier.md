# Stage 1453 — display:contents promotion preserves percentage min-height margin barrier

## Goal

Ensure nested `display:contents` wrappers do not hide a promoted in-flow empty block from percentage-height resolution or empty-through margin-collapse classification.

## Regression coverage

- Added `TestLayoutDisplayContentsPromotedPercentageMinHeightBlocksMarginCollapse` to the existing `layout_test.go`.
- Two nested `display:contents` wrappers surround the promoted empty block.
- The parent has a definite 200px content height; the promoted block uses `min-height:50%` and `max-height:0`.
- Expected promoted block content height is 100px and the adjacent sibling gap is 160px.
- Asserts the parent retains exactly three promoted layout children and a 200px content height.
- No production code change and no new test file.

## Status

- [x] Add nested display-contents promotion regression.
- [x] Commit directly to `main`.
- [ ] Run focused and full local Go tests; validation remains pending.
- CI results are intentionally ignored.
