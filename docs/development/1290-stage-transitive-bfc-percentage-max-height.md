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
- [x] Assert outer/middle/wrapper/inner content heights and inner vertical edges are 400px/200px/130px/100px/30px.
- [x] Assert deeper percentage height remains unresolved at 100px.
- [ ] Run focused regression, full local Go tests, and vet.
- CI results ignored.

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**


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


## Reported failure reconciliation

- User-reported failure refers to an `unexpected nested BFC grandchild percentage max-height layout` guard at line 8338.
- Current `main` source uses recursive tag lookup plus direct-child ancestry assertions and does not contain that exact error string. Avoid speculative changes; re-run latest main and capture the active assertion if it persists.
- Local focused/full test validation pending; CI ignored.


## Follow-up: wrapper box-model assertion

- Observed wrapper/inner content heights are 130px/100px. The wrapper contains the inner border-box, so its content height is 100px + 30px vertical padding/borders = 130px.
- Updated the existing test expectation to 130px; inner content and percentage-max-height assertions remain unchanged. Production layout code unchanged.
- Focused/full local validation pending; CI ignored.
