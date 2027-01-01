# Stage 1281 — conflicting ancestor min/max-height and nested percentage constraints

## Goal

Verify that an auto-height ancestor remains indefinite for percentage resolution even when both min-height and max-height constrain it and the constraints conflict.

## Regression

- Outer BFC has auto specified height, `min-height: 200px`, and `max-height: 100px`.
- CSS min-height wins the conflict for used sizing, so the outer content height is 200px.
- Nested BFC uses border-box sizing, `min-height: 50%`, `max-height: 25%`, 20px total vertical padding, and 10px total vertical border.
- Neither ancestor constraint makes the outer specified auto height definite; both nested percentage constraints remain unresolved.
- The nested BFC retains its natural 40px content height; its descendant's 50% height also remains unresolved.

## Acceptance

- [x] Add `TestLayoutNestedBFCBorderBoxPercentageMinMaxHeightIgnoreAncestorConflictingConstraints` to existing `layout_test.go`.
- [x] Assert outer/middle content heights and middle vertical edges are 200px/40px/30px.
- [x] Assert descendant percentage height remains unresolved at 40px.
- [ ] Run focused regression, full local Go tests, and vet.
- CI results are ignored.

## Status

**REGRESSION ADDED — local validation pending.**
