# Stage 1292 — transitive definiteness isolation for descendant percentage max-height under resolved percentage min-height

## Goal

Complete the paired descendant-constraint coverage for an intermediate auto-height BFC whose percentage `min-height` resolves against a definite ancestor. Its resolved used minimum must not make a further auto-height BFC wrapper definite for a grandchild percentage `max-height`.

## Regression geometry

- Outer flow-root has a definite 400px content height.
- Middle flow-root has `min-height: 50%`, resolving to 200px.
- Middle's natural content is 170px: a 130px wrapper plus a 40px filler. Its used content height is therefore 200px after the min-height constraint.
- Wrapper remains auto-height at 130px and contains an inner flow-root.
- Inner is border-box with `max-height: 50%`, 30px vertical padding/borders, and 100px natural content.
- Wrapper's used auto height must not resolve inner's percentage max-height. Inner stays at 100px content; incorrect resolution against 130px would clamp its border-box to 65px (35px content).
- The deeper 50% height remains unresolved at its natural 100px.

## Acceptance

- [x] Add `TestLayoutNestedBFCResolvedPercentageMinHeightDoesNotResolveGrandchildPercentageMaxHeight` to existing `layout_test.go`.
- [x] Assert outer/middle/wrapper/inner content heights and inner vertical edges are 400px/200px/130px/100px/30px.
- [x] Assert grandchild percentage height remains unresolved at 100px.
- [x] Keep tests grouped; no new test file and no production layout code change.
- [ ] Run the focused regression and full local Go tests.
- [ ] Run `go vet ./...` and record actual local output.
- CI results ignored.

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**
