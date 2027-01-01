# Stage 1455 — promoted percentage min-height inside a definite parent BFC

## Goal

Verify the interaction between nested `display:contents` promotion, a percentage-min-height empty block, and a definite-height parent formatting context.

## Regression coverage

- Added `TestLayoutDisplayContentsPromotedPercentageMinHeightInsideParentBFC` to the existing `layout_test.go`.
- The parent establishes a BFC with a definite 200px content height.
- Two nested `display:contents` wrappers promote an empty child using `min-height:50%` and `max-height:0`.
- Expected child content height is 100px and the internal sibling gap is 160px.
- Assert the parent's fixed content height remains 200px.
- Assert the following external sibling remains 13px after the parent's content edge (collapse of 7px parent bottom margin and 13px next top margin).
- No production code change and no new test file.

## Status

- [x] Add nested promotion / definite parent BFC regression.
- [x] Commit directly to `main`.
- [ ] Run focused and full local Go tests; validation remains pending.
- CI results are intentionally ignored.
