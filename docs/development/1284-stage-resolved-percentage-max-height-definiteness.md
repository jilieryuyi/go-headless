# Stage 1284 — resolved percentage max-height does not establish definiteness

## Goal

Cover the complementary case to Stage 1283: a percentage max-height can resolve against a definite containing block and clamp an auto-height BFC, while that used-size clamp must not make the BFC's specified auto height definite for descendants.

## Regression

- Outer BFC has a definite 400px content height.
- Intermediate BFC has auto height and `max-height: 50%`; its percentage max-height resolves to 200px and clamps its used content height.
- Inner border-box BFC has auto height and `max-height: 50%`, with 30px total vertical padding and border. Its percentage max-height remains unresolved because the intermediate BFC's specified height is auto.
- A deeper child with `height: 50%` remains auto-sized from its 260px natural content.

## Acceptance

- [x] Add `TestLayoutNestedBFCResolvedPercentageMaxHeightDoesNotEstablishDefiniteness` to existing `layout_test.go`.
- [x] Assert outer/middle/inner content heights and inner vertical edges are 400px/200px/260px/30px.
- [x] Assert the descendant percentage height remains unresolved at 260px.
- [ ] Run focused regression, full local Go tests, and vet.
- CI results are ignored.

## Status

**REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**
