# Stage 1417 — Percentage min-height over zero max-height in margin collapse

## Goal

Verify that a definite positive percentage `min-height` takes precedence over `max-height: 0` for an otherwise empty block, and that the resulting positive used height prevents empty-through margin collapse.

## Regression coverage

- Added `TestLayoutEmptyBlockPercentageMinHeightOverridesZeroMaxHeightMarginCollapse` to the existing `layout_test.go`.
- Parent has a definite 200px content height; the empty candidate uses `min-height: 50%` and `max-height: 0`.
- Expected candidate content height is 100px.
- The adjacent sibling gap is 160px: 20px leading collapsed margin + 100px used block height + 40px trailing collapsed margin.
- No production code change and no new test file.

## Status

- [x] Add the focused margin-collapse regression.
- [x] Commit directly to `main`.
- [ ] Run focused and full local Go tests; validation remains pending.
- CI results are intentionally ignored.
