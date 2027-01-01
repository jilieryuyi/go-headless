# Stage 1293 — content-box transitive percentage max-height definiteness isolation

## Goal

Extend Stage 1292's transitive percentage max-height regression to the default content-box sizing model. A resolved percentage min-height on an intermediate BFC must not make an auto-height wrapper definite for an inner content-box percentage max-height.

## Regression geometry

- Outer flow-root has a definite 400px content height.
- Middle flow-root has `min-height: 50%`, resolving to 200px.
- Middle's natural content is 170px: a 130px wrapper plus a 40px filler.
- Wrapper remains auto-height at 130px and contains an inner flow-root.
- Inner uses the default content-box model, `max-height: 50%`, 30px vertical padding/borders, and 100px natural content.
- The wrapper's used auto height must not resolve inner's percentage max-height. Inner content remains 100px; incorrect resolution against 130px would clamp content to 65px.
- The deeper 50% height remains unresolved at its natural 100px.

## Acceptance

- [x] Add `TestLayoutNestedBFCResolvedPercentageMinHeightDoesNotResolveGrandchildContentBoxPercentageMaxHeight` to existing `layout_test.go`.
- [x] Assert outer/middle/wrapper/inner content heights and inner vertical edges are 400px/200px/130px/100px/30px.
- [x] Assert grandchild percentage height remains unresolved at 100px.
- [x] Keep tests grouped; no new test file and no production layout code change.
- [ ] Run the focused regression and full local Go tests.
- [ ] Run `go vet ./...` and record actual local output.
- CI results ignored.

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**
