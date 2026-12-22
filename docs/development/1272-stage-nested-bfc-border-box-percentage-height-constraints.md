# Stage 1272 — nested BFC border-box percentage min/max-height constraints

## Scope

Cover the interaction of percentage min/max-height constraints, border-box sizing, and descendant percentage-height definiteness on a nested BFC.

## Regression

Added `TestLayoutNestedBFCBorderBoxPercentageMinHeightOverridesMaxHeight` to the existing `layout_test.go`.

Fixture geometry:
- Outer BFC has definite content height 400px.
- Middle BFC uses border-box sizing, 10px vertical padding and 5px vertical borders (30px total vertical inner edges).
- Its 50% min-height is 200px border-box and its conflicting 25% max-height is 100px border-box. The min-height wins, yielding a 170px content box.
- Middle's specified height remains auto, so its descendant's 50% height remains unresolved and the descendant follows its 40px natural content height.

## Status

- [x] Add regression to existing `layout_test.go`.
- [x] Cover percentage min-height overriding percentage max-height.
- [x] Cover border-box conversion through vertical padding and borders.
- [x] Assert auto-height does not become definite for descendant percentage height.
- [ ] Run focused local regression.
- [ ] Run full local Go test suite.
- CI results are intentionally ignored.

## Commit

`7f7e9d8880f28813453968f40d5355fc9655c22c`
