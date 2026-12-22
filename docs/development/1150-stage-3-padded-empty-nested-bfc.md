# Stage 1150 — Padded empty nested BFC

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

## Scope
- [x] Add regression in existing layout_test.go for a padded empty BFC between non-empty BFC siblings inside a hidden outer BFC.
- [x] Check that padding separates the two collapsed margin gaps (20px and 25px), with 7px total padding.
- [x] Check zero content height and 72px outer content height.
- [ ] Run focused and broader layout tests with a 10-second timeout; record actual results.

No production code changed. CI is not a development gate. Next: cover mixed ordinary-block and BFC boundaries.
