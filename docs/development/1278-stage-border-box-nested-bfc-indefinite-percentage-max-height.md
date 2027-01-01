# Stage 1278 — border-box nested BFC with indefinite percentage max-height

## Goal

Cover the unresolved percentage max-height path when the constrained nested BFC uses border-box sizing and has nonzero padding and borders.

## Regression

- Outer BFC has auto specified height and `min-height: 400px`.
- Nested BFC uses `box-sizing: border-box`, `max-height: 50%`, 20px total vertical padding, and 10px total vertical border.
- The percentage max-height remains unresolved because the outer specified height is auto; it behaves as none.
- The nested BFC retains its natural 140px content height and 30px vertical edges.
- The nested auto height does not resolve the descendant's 50% height; descendant and content remain 140px.

## Acceptance

- [x] Add `TestLayoutNestedBFCBorderBoxPercentageMaxHeightIgnoresAncestorMinHeightDefiniteness` to existing `layout_test.go`.
- [x] Assert outer/middle content heights and middle vertical edges are 400px/140px/30px.
- [x] Assert descendant percentage height remains unresolved at 140px.
- [ ] Run focused regression, full local Go tests, and vet.
- CI results are ignored.

## Status

**REGRESSION ADDED — local validation pending.**
