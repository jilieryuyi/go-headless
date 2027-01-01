# Stage 1291 — transitive definiteness isolation for resolved percentage min-height

## Goal

Complement Stages 1289–1290 by verifying that a resolved percentage min-height on an intermediate auto-height BFC does not establish a definite height for a grandchild through another auto-height BFC wrapper.

## Regression

- Outer flow-root has a definite 400px content height.
- Middle flow-root has `min-height: 50%`, which resolves to 200px.
- Its child wrapper is an auto-height flow-root whose natural content height is 170px (an inner 70px border-box plus a 100px filler).
- Inner flow-root uses border-box `min-height: 50%`, 30px vertical padding/borders, and 40px natural content.
- The wrapper's used auto height must not make the inner percentage min-height resolvable.
- Inner content therefore remains 40px; if definiteness leaked, its 85px border-box minimum would raise content to 55px.
- The deeper 50% height remains unresolved at 40px.

## Acceptance

- [x] Add `TestLayoutNestedBFCResolvedPercentageMinHeightDoesNotResolveGrandchildPercentageMinHeight` to existing `layout_test.go`.
- [x] Assert outer/middle/wrapper/inner content heights and inner vertical edges are 400px/200px/170px/40px/30px.
- [x] Assert grandchild percentage height remains unresolved at 40px.
- [x] Keep the regression grouped in `layout_test.go`; no production layout code or new test file.
- [ ] Run the focused regression and full local Go tests.
- [ ] Run `go vet ./...` and record actual local output.
- CI results ignored.

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**
