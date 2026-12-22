# Stage 1271 — nested BFC max-height and descendant percentage-height definiteness

## Scope

Cover the complementary max-height case to Stage 1270: an auto-height nested BFC constrained by max-height must not become a definite-height containing block for a descendant percentage height.

## Regression

Added `TestLayoutNestedBFCAutoHeightMaxHeightDoesNotResolveDescendantPercentageHeight` to the existing `layout_test.go`.

Fixture geometry:
- Outer BFC has definite content height 400px.
- Middle BFC has auto height and `max-height: 100px`, so its used content height is clamped to 100px.
- Target child declares `height: 50%`; because the middle BFC's height remains auto, this percentage remains unresolved.
- A 140px in-flow child determines the target's natural 140px height; it overflows the middle BFC's max-height constraint.

## Status

- [x] Add regression to existing `layout_test.go`.
- [x] Assert the max-height clamp on the middle BFC.
- [x] Assert descendant percentage height remains auto.
- [ ] Run focused local regression.
- [ ] Run full local Go test suite.
- CI results are intentionally ignored.

## Commit

`f69ccc7931b00eb43f954366a5a2b7f617008d01`
