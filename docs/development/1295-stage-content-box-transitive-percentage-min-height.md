# Stage 1295 — content-box transitive percentage min-height isolation

## Goal

Pair Stage 1294's content-box percentage max-height case with percentage min-height. A resolved percentage max-height on an ancestor and an intermediate auto-height BFC wrapper must not make a grandchild's content-box percentage min-height definite.

## Regression geometry

- Outer flow-root has a definite 400px content height.
- Middle flow-root has `max-height: 50%`, resolving to a 200px used maximum while its specified height remains auto.
- Inner's natural outer height is 70px (40px content plus 30px vertical padding/borders); a 60px in-wrapper sibling makes the wrapper's auto content height 130px.
- A separate 260px sibling after the wrapper makes middle's natural content exceed its 200px max-height clamp.
- Wrapper remains auto-height at 130px and contains the inner flow-root.
- Inner uses content-box sizing, `min-height: 50%`, 30px vertical padding/borders, and 40px natural content.
- The wrapper's used auto height must not resolve inner's percentage min-height. Inner content remains 40px; incorrect resolution against 130px would raise it to 65px.
- The deeper percentage height remains unresolved at its natural 40px.

## Acceptance

- [x] Add `TestLayoutNestedBFCResolvedPercentageMaxHeightDoesNotResolveGrandchildContentBoxPercentageMinHeight` to existing `layout_test.go`.
- [x] Assert outer/middle/wrapper/inner content heights and inner vertical edges are 400px/200px/130px/40px/30px.
- [x] Assert grandchild percentage height remains unresolved at 40px.
- [x] Keep tests grouped; no new test file and no production layout change.
- [ ] Run the focused regression and full local Go tests.
- [ ] Run `go vet ./...` and record actual local output.
- CI results ignored.

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**
