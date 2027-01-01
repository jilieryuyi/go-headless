# Stage 1277 — nested BFC percentage max-height with an indefinite containing block

## Goal

Verify that an ancestor's min-height does not make its auto specified height definite for resolving a nested percentage max-height.

## Regression

- Outer BFC: auto height with `min-height: 400px`.
- Nested BFC: `max-height: 50%`; because the outer specified height remains auto, this percentage max-height is unresolved and behaves as none.
- Descendant: `height: 50%`; the nested BFC also remains auto-height/indefinite, so the percentage height stays unresolved.
- Natural 140px in-flow content must remain 140px.

## Acceptance

- [x] Add `TestLayoutNestedBFCPercentageMaxHeightIgnoresAncestorMinHeightDefiniteness` to existing `layout_test.go`.
- [x] Assert outer/middle heights are 400px/140px.
- [x] Assert descendant/content heights remain 140px/140px.
- [ ] Run focused regression, full local Go tests, and vet.
- CI results are ignored.

## Status

**REGRESSION ADDED — local validation pending.**
