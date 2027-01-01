# Stage 1280 — ancestor max-height does not establish nested percentage definiteness

## Goal

Cover the complementary boundary to Stage 1278: an ancestor with auto specified height and a max-height clamp must not establish a definite containing-block height for a nested percentage max-height.

## Regression

- Outer BFC has auto specified height and `max-height: 100px`.
- Nested BFC uses `box-sizing: border-box`, `max-height: 50%`, 20px total vertical padding, and 10px total vertical border.
- The outer max-height caps its used content height at 100px but does not make its specified auto height definite.
- The nested percentage max-height therefore remains unresolved and behaves as none; its natural content height remains 140px.
- The nested BFC's auto height does not resolve its descendant's 50% height.

## Acceptance

- [x] Add `TestLayoutNestedBFCBorderBoxPercentageMaxHeightIgnoresAncestorMaxHeightDefiniteness` to existing `layout_test.go`.
- [x] Assert outer/middle content heights and middle vertical edges are 100px/140px/30px.
- [x] Assert descendant percentage height remains unresolved at 140px.
- [ ] Run focused regression, full local Go tests, and vet.
- CI results are ignored.

## Status

**REGRESSION ADDED — local validation pending.**
