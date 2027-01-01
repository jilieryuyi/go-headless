# Stage 1279 — border-box nested BFC with indefinite percentage min-height

## Goal

Cover the unresolved percentage min-height path when the nested BFC uses border-box sizing and nonzero vertical padding/borders.

## Regression

- Outer BFC has auto specified height and `min-height: 400px`.
- Nested BFC uses `box-sizing: border-box`, `min-height: 50%`, 20px total vertical padding, and 10px total vertical border.
- The percentage min-height remains unresolved because the outer specified height is auto; it does not impose a 200px border-box minimum.
- The nested BFC retains its natural 40px content height and 30px vertical edges.
- The nested auto height does not resolve the descendant's 50% height; descendant and content remain 40px.

## Acceptance

- [x] Add `TestLayoutNestedBFCBorderBoxPercentageMinHeightIgnoresAncestorMinHeightDefiniteness` to existing `layout_test.go`.
- [x] Assert outer/middle content heights and middle vertical edges are 400px/40px/30px.
- [x] Assert descendant percentage height remains unresolved at 40px.
- [ ] Run focused regression, full local Go tests, and vet.
- CI results are ignored.

## Status

**REGRESSION ADDED — local validation pending.**
