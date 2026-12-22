# Stage 1287 — resolved percentage max-height does not resolve descendant percentage min-height

## Goal

Complement Stages 1285–1286 by checking the cross-constraint case: a resolved percentage max-height clamps an intermediate auto-height BFC, but must not make a descendant percentage min-height definite.

## Regression

- Outer BFC has definite 400px content height.
- Middle BFC has auto height and `max-height: 50%`; its natural content exceeds the resolved 200px cap, so its used content height is clamped to 200px.
- Inner BFC is border-box with `min-height: 50%`, 30px total vertical padding/borders, and 40px natural content.
- Since middle's specified height remains auto, inner's percentage min-height remains unresolved. It must not raise inner content to 70px.
- The deeper `height: 50%` remains auto at 40px.

## Follow-up fix

- Corrected the regression's box-tree shape guard: the filler is a second child of the intermediate `middle` BFC, not a sibling of `middle` under `outer`. The original guard failed before geometry assertions and did not indicate a layout-engine defect.

## Acceptance

- [x] Add `TestLayoutNestedBFCResolvedPercentageMaxHeightDoesNotResolveDescendantPercentageMinHeight` to existing `layout_test.go`.
- [x] Assert outer/middle/inner content heights and inner vertical edges are 400px/200px/40px/30px.
- [x] Assert descendant percentage height remains unresolved at 40px.
- [ ] Run focused regression, full local Go tests, and vet.
- CI results are ignored.

## Status

**REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**
