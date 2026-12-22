# Stage 1456 — hidden promoted percentage min-height margin barrier

## Goal

Confirm that `visibility:hidden` affects painting, not layout participation, when a percentage-min-height empty block is promoted through nested `display:contents` wrappers.

## Regression coverage

- Added `TestLayoutDisplayContentsPromotedHiddenPercentageMinHeightMarginBarrier` to the existing `layout_test.go`.
- A 200px definite-height parent contains two nested `display:contents` wrappers.
- The promoted child has `visibility:hidden`, `min-height:50%`, and `max-height:0`.
- Assert the hidden child still resolves to 100px content height.
- Assert the adjacent sibling gap remains 160px, so the used minimum height continues to prevent margin collapse.
- Assert the parent content height remains 200px.
- No production code change and no new test file.

## Status

- [x] Add hidden promoted percentage-min-height regression.
- [x] Commit directly to `main`.
- [ ] Run focused and full local Go tests; validation remains pending.
- CI results are intentionally ignored.
