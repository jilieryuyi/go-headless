# Stage 1290 — transitive definiteness isolation for descendant percentage max-height

## Goal

Complement Stage 1289 by checking the descendant percentage max-height path through an intermediate auto-height BFC wrapper.

## Regression

- Outer BFC has definite 400px content height.
- Middle BFC has auto height and `max-height: 50%`; a 260px filler makes its natural content exceed the 200px cap.
- An intermediate wrapper is an auto-height flow-root.
- Inner BFC uses border-box `max-height: 50%`, 30px vertical padding/borders, and 100px natural content.
- The middle used max-height and wrapper's auto height must not make inner's percentage max-height resolvable. Inner content remains 100px rather than being clamped to 70px.
- The deeper percentage height remains auto at 100px.

## Acceptance

- [x] Add `TestLayoutNestedBFCResolvedPercentageMaxHeightDoesNotResolveGrandchildPercentageMaxHeight` to existing `layout_test.go`.
- [x] Assert outer/middle/wrapper/inner content heights and inner vertical edges are 400px/200px/100px/100px/30px.
- [x] Assert deeper percentage height remains unresolved at 100px.
- [ ] Run focused regression, full local Go tests, and vet.
- CI results ignored.

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**
