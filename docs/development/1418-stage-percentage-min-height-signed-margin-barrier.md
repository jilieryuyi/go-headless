# Stage 1418 — Signed margins around a percentage min-height barrier

## Goal

Verify that a positive, definite percentage min-height continues to prevent empty-through margin collapse when adjoining margins include negative and mixed signs, even if max-height is zero.

## Regression coverage

- Added `TestLayoutEmptyBlockPercentageMinHeightOverridesZeroMaxHeightSignedMargins` to the existing `layout_test.go`.
- Uses a 200px definite parent, `min-height:50%`, and `max-height:0`; the empty candidate must have 100px used content height.
- Covers negative leading margin, negative trailing margin, and mixed-sign leading/trailing margins.
- Expected sibling gaps: 145px, 145px, and 90px respectively.
- No production code change and no new test file.

## Status

- [x] Add grouped signed-margin regression cases.
- [x] Commit directly to `main`.
- [ ] Run focused and full local Go tests; validation remains pending.
- CI results are intentionally ignored.
