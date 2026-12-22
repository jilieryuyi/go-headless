# Stage 1296 — paired content-box percentage min/max isolation

## Goal

Verify that neither percentage constraint on a grandchild content-box BFC becomes definite through an intermediate auto-height BFC wrapper when both `min-height` and `max-height` are specified.

## Regression geometry

- Outer flow-root has a definite 400px content height.
- Middle flow-root has `max-height: 50%`, yielding a 200px used maximum while its specified height remains auto.
- The inner flow-root has 40px natural content plus 30px vertical padding/borders, so its outer height is 70px.
- A 60px sibling inside the wrapper makes the wrapper's auto content height 130px; a separate 260px middle sibling causes the middle max-height clamp.
- Inner uses content-box sizing with `min-height: 60%` and `max-height: 40%`.
- Neither percentage may resolve against the wrapper's 130px used height. Inner content remains 40px.
- If both resolve, min-height computes to 78px and max-height to 52px; the CSS min-over-max rule makes the 78px minimum win. The deeper percentage height remains unresolved at 40px.

## Acceptance

- [x] Add `TestLayoutNestedBFCResolvedPercentageMaxHeightDoesNotResolveGrandchildContentBoxPercentageMinMaxHeight` to existing `layout_test.go`.
- [x] Assert outer/middle/wrapper/inner content heights and inner vertical edges are 400px/200px/130px/40px/30px.
- [x] Assert paired percentage min/max constraints do not affect the 40px natural content height.
- [x] Assert grandchild percentage height remains unresolved at 40px.
- [x] Keep tests grouped; no new test file and no production layout change.
- [ ] Run the focused regression and full local Go tests.
- [ ] Run `go vet ./...` and record actual local output.
- CI results ignored.

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**
