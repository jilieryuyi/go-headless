# Stage 1454 — promoted border-box percentage min-height margin barrier

## Goal

Verify that nested `display:contents` promotion preserves percentage `min-height` resolution when the promoted block uses `box-sizing:border-box` with vertical padding and borders.

## Regression coverage

- Added `TestLayoutDisplayContentsPromotedBorderBoxPercentageMinHeightMarginBarrier` to the existing `layout_test.go`.
- Two nested `display:contents` wrappers promote the constrained block into a parent with a definite 200px content height.
- The promoted block uses `min-height:50%`, `max-height:0`, `box-sizing:border-box`, 10px total vertical padding, and 4px total vertical border.
- Expected border-box height is 100px and content height is 86px after subtracting the 14px vertical edges.
- The adjacent sibling gap remains 160px, confirming the promoted box remains a margin-collapse boundary.
- No production code change and no new test file.

## Status

- [x] Add border-box/padding/border percentage-min-height regression.
- [x] Commit directly to `main`.
- [ ] Run focused and full local Go tests; validation remains pending.
- CI results are intentionally ignored.
