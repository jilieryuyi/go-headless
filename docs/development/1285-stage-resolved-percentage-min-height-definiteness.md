# Stage 1285 — resolved percentage min-height does not establish definiteness

## Goal

Complement Stage 1284 by verifying that a percentage min-height can resolve against a definite containing block and clamp an intermediate auto-height BFC, without making that BFC's specified auto height definite for deeper percentage constraints.

## Regression

- Outer BFC has definite 400px content height.
- Intermediate BFC has auto height and `min-height: 50%`; the min-height resolves to 200px.
- Inner border-box BFC has auto height and `min-height: 50%`, with 30px total vertical padding and border. Its percentage min-height remains unresolved because the intermediate specified height is auto.
- A deeper child with `height: 50%` remains auto-sized from its 40px natural content.

## Acceptance

- [x] Add `TestLayoutNestedBFCResolvedPercentageMinHeightDoesNotEstablishDefiniteness` to existing `layout_test.go`.
- [x] Assert outer/middle/inner content heights and inner vertical edges are 400px/200px/40px/30px.
- [x] Assert the descendant percentage height remains unresolved at 40px.
- [ ] Run focused regression, full local Go tests, and vet.
- CI results are ignored.

## Status

**REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**
