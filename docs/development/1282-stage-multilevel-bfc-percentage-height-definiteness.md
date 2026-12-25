# Stage 1282 — multilevel BFC percentage-height definiteness isolation

## Goal

Ensure that used heights created by min-height constraints do not leak definite-height state through multiple nested auto-height BFC ancestors.

## Regression

- Outer BFC has auto specified height and `min-height: 400px`.
- Intermediate BFC also has auto specified height and `min-height: 300px`.
- A deeper nested BFC uses border-box sizing and `min-height: 50%`, with 20px total vertical padding and 10px total vertical border.
- Neither ancestor's min-height makes its specified auto height definite for the deeper percentage min-height.
- The deeper BFC remains naturally 40px content height; its descendant's 50% height remains unresolved.

## Acceptance

- [x] Add `TestLayoutNestedBFCPercentageMinHeightDoesNotInheritThroughIntermediateMinHeight` to existing `layout_test.go`.
- [x] Assert outer/middle/inner content heights and inner vertical edges are 400px/300px/40px/30px.
- [x] Assert the deeper descendant percentage height remains unresolved at 40px.
- [ ] Run focused regression, full local Go tests, and vet.
- CI results are ignored.

## Status

**REGRESSION ADDED — local validation pending.**
