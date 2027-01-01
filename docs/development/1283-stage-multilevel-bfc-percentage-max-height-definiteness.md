# Stage 1283 — multilevel BFC percentage max-height definiteness isolation

## Goal

Ensure that max-height constraints on multiple auto-height BFC ancestors do not leak definite-height state to deeper percentage max-height or percentage-height descendants.

## Regression

- Outer BFC has auto specified height and absolute `max-height: 100px`.
- Intermediate BFC has auto specified height and percentage `max-height: 80%`.
- Deeper border-box BFC has percentage `max-height: 50%`, with 30px total vertical padding and border.
- The outer used-size clamp does not make its specified auto height definite; the intermediate percentage max-height therefore remains unresolved.
- The intermediate auto height does not establish a definite containing block for the deeper percentage max-height.
- The deeper BFC and its percentage-height descendant retain their natural 140px content height (170px outer size including 30px vertical edges).

## Acceptance

- [x] Add `TestLayoutNestedBFCPercentageMaxHeightDoesNotInheritThroughIntermediateMaxHeight` to existing `layout_test.go`.
- [x] Assert outer/middle/inner content heights and inner vertical edges are 100px/170px/140px/30px.
- [x] Assert the deep descendant percentage height remains unresolved at 140px.
- [ ] Run focused regression, full local Go tests, and vet.
- CI results are ignored.

## Status

**REGRESSION ADDED — local validation pending.**
