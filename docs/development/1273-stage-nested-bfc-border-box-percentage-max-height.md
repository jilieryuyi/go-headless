# Stage 1273 — nested BFC border-box percentage max-height

## Scope

Cover border-box conversion for a percentage max-height on an auto-height nested BFC, while verifying that the max-height clamp does not establish definite height for descendant percentages.

## Regression

Added `TestLayoutNestedBFCBorderBoxPercentageMaxHeightDoesNotResolveDescendantPercentageHeight` to the existing `layout_test.go`.

Fixture geometry:
- Outer BFC has definite content height 400px.
- Middle BFC uses border-box sizing, 10px vertical padding and 5px vertical borders (30px total vertical inner edges).
- Its 25% max-height is 100px border-box; the resulting content-height maximum is 70px.
- Middle's specified height remains auto, so its descendant's 50% height remains unresolved and follows its 140px natural content height.

## Status

- [x] Add regression to existing `layout_test.go`.
- [x] Cover percentage max-height resolution against a definite containing block.
- [x] Cover border-box conversion through vertical padding and borders.
- [x] Assert auto-height does not become definite for descendant percentage height.
- [ ] Run focused local regression.
- [ ] Run full local Go test suite.
- CI results are intentionally ignored.

## Commit

`b49c5ee5652b49daa491a847b539c0ff9d04face`
