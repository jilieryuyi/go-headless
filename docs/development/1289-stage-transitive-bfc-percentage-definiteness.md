# Stage 1289 — definiteness does not cross an intermediate auto-height BFC

## Goal

Verify that a resolved percentage max-height clamp cannot make a grandchild percentage min-height definite through an additional auto-height BFC wrapper.

## Regression

- Outer BFC has definite 400px content height.
- Middle BFC has auto height and `max-height: 50%`; a 260px filler makes its natural content exceed the 200px cap.
- An intermediate wrapper is itself an auto-height flow-root.
- Its inner descendant has border-box `min-height: 50%`, 30px vertical padding/borders, and 40px natural content.
- Neither the middle used max-height nor the wrapper's auto used height establishes definiteness for the inner percentage min-height.
- The deeper percentage height remains auto at 40px.

## Acceptance

- [x] Add `TestLayoutNestedBFCResolvedPercentageMaxHeightDoesNotResolveGrandchildPercentageMinHeight` to existing `layout_test.go`.
- [x] Assert outer/middle/wrapper/inner content heights and inner vertical edges are 400px/200px/40px/40px/30px.
- [x] Assert grandchild percentage height remains unresolved at 40px.
- [ ] Run focused regression, full local Go tests, and vet.
- CI results ignored.

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**


## Stage 1289 follow-up — correct layout-tree child-count guard

- **Reported failure:** `TestLayoutNestedBFCResolvedPercentageMaxHeightDoesNotResolveGrandchildPercentageMinHeight` failed at `layout_test.go:8285` with the unexpected-layout guard.
- **Cause:** The guard expected two children under `outer` and one under `middle`, reversing the fixture's actual tree. `outer` contains only `middle`; `middle` contains `wrapper` and `filler`.
- **Fix:** Swap those two expected child counts. Geometry assertions and production layout code are unchanged.
- **Validation:** User-reported full-suite run exposed this guard failure; focused and full reruns after the fix are pending.
