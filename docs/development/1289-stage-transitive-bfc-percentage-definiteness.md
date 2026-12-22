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
- [x] Assert outer/middle/wrapper/inner content heights and inner vertical edges are 400px/200px/70px/40px/30px.
- [x] Assert grandchild percentage height remains unresolved at 40px.
- [ ] Run focused regression, full local Go tests, and vet.
- CI results ignored.

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**


## Stage 1289 follow-up — correct layout-tree child-count guard

- **Reported failure:** `TestLayoutNestedBFCResolvedPercentageMaxHeightDoesNotResolveGrandchildPercentageMinHeight` failed at `layout_test.go:8285` with the unexpected-layout guard.
- **Cause:** The guard expected two children under `outer` and one under `middle`, reversing the fixture's actual tree. `outer` contains only `middle`; `middle` contains `wrapper` and `filler`.
- **Fix:** Swap those two expected child counts. Geometry assertions and production layout code are unchanged.
- **Validation:** User-reported full-suite run exposed this guard failure; focused and full reruns after the fix are pending.


## Stage 1289/1290 follow-up — make nested BFC tree guards explicit

- **Reported failures:** Both grandchild percentage min-height and max-height regressions failed in their initial deeply chained layout-tree guards.
- **Cause:** The repeated index/child-count expressions were brittle and obscured which fixture node each count represented. The previous single count swap did not correct every path.
- **Fix:** Replaced both guards with stepwise traversal and named checks: document roots, outer → middle (one child), middle → wrapper/filler (two children), wrapper → inner, inner → target, target → content (one child at each step).
- **Geometry assertions:** Unchanged. **Production layout code:** Unchanged.
- **Validation:** User-reported full-suite run exposed both guard failures; focused and full reruns after this correction are pending.


## Follow-up — decouple regression traversal from incidental root-box indexes

- Replaced repeated `div` fixture tags with distinct block-level semantic tags so each node is unambiguous.
- Locate the named fixture boxes recursively, then verify their direct BFC parent/child relationships. This avoids assuming that `html` and `body` always appear at fixed layout-tree indexes.
- Production layout code and all expected geometry remain unchanged.
- **Validation:** Focused and full local tests plus vet pending; CI ignored.
- **Status:** Test-guard robustness update committed; behavioral validation pending.


## Geometry correction

- Wrapper content height is 70px, not 40px: it contains the inner border-box (40px content + 30px vertical padding/borders). Inner content remains 40px, so its percentage min-height is still unresolved.
- Updated the existing regression assertion accordingly. Production layout code unchanged.
- Local focused/full test validation pending; CI ignored.


## Follow-up: wrapper box-model assertion

- Current `main` expects wrapper content height 70px: the child inner border-box is 40px content plus 30px vertical padding/borders. The supplied failure still reports the obsolete 40px wrapper expectation, indicating an older test source was run.
- No production layout change. Focused/full local validation pending; CI ignored.
