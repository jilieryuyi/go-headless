# Stage 1286 — resolved percentage min-height does not resolve descendant percentage max-height

## Goal

Verify that an intermediate auto-height BFC whose percentage min-height resolves against a definite ancestor does not pass that used-size clamp as definite height to a descendant percentage max-height.

## Regression

- Outer BFC has definite 400px content height.
- Middle BFC has auto height and `min-height: 50%`, resolving to a 200px used minimum.
- Inner BFC is border-box with `max-height: 50%`, 30px vertical padding/borders, and 100px natural content.
- Because middle's specified height remains auto, inner's percentage max-height must remain unresolved. It must not clamp the inner content to 70px.
- The deeper `height: 50%` remains auto and follows the 100px natural content.

## Acceptance

- [x] Add `TestLayoutNestedBFCResolvedPercentageMinHeightDoesNotResolveDescendantPercentageMaxHeight` to existing `layout_test.go`.
- [x] Assert outer/middle/inner content heights and inner vertical edges are 400px/200px/100px/30px.
- [x] Assert descendant percentage height remains unresolved at 100px.
- [ ] Run focused regression, full local Go tests, and vet.
- CI results are ignored.

## Status

**REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**
