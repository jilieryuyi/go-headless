# Stage 1288 — content-box descendant min-height definiteness boundary

## Goal

Extend Stage 1287's resolved percentage max-height / descendant percentage min-height case to content-box sizing. This ensures the definiteness rule is independent of the descendant's box-sizing mode.

## Regression

- Outer BFC has definite 400px content height.
- Middle BFC has auto height and a 50% max-height; its natural content is clamped to 200px.
- Inner BFC uses content-box sizing, `min-height: 50%`, 30px vertical padding/borders, and 40px natural content.
- Middle's specified height remains auto. Inner's percentage min-height must remain unresolved; otherwise content-box sizing would raise inner content to 100px.
- The deeper percentage height remains auto at 40px.

## Acceptance

- [x] Add `TestLayoutNestedBFCResolvedPercentageMaxHeightDoesNotResolveDescendantContentBoxMinHeight` to existing `layout_test.go`.
- [x] Assert outer/middle/inner content heights and inner vertical edges are 400px/200px/40px/30px.
- [x] Assert descendant percentage height remains unresolved at 40px.
- [ ] Run focused regression, full local Go tests, and vet.
- CI results ignored.

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**
