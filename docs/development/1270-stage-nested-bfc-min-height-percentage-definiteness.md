# Stage 1270 — nested BFC min-height and descendant percentage height definiteness

## Goal

Verify that a percentage min-height can constrain an auto-height nested BFC without making that BFC's content height definite for percentage-height descendants.

## Regression coverage

Added `TestLayoutNestedBFCMinHeightDoesNotResolveDescendantPercentageHeight` to the existing `layout_test.go`.

Fixture:
- Outer BFC has a definite 400px height.
- Middle nested BFC has `min-height: 50%` and auto height.
- Its child has `height: 50%`, with a 40px in-flow descendant.

Expected geometry:
- Outer content height: 400px.
- Middle min-height resolves to 200px.
- Middle remains auto-height for percentage-height definiteness propagation.
- Child's 50% height remains unresolved/auto and its natural content height is 40px.

## Status

- [x] Add regression to existing `layout_test.go`.
- [x] Cover percentage min-height resolution against a definite containing block.
- [x] Assert min-height sizing does not establish descendant percentage-height definiteness.
- [ ] Run focused local regression.
- [ ] Run full local Go test suite.
- CI results are intentionally ignored.

## Commit

`6474f3ef55443aefd099f227db41dcc358486d7f`


## Follow-up correction

The first user-run test exposed an assertion-fixture traversal error, not a layout-engine defect. `Document.Layout` returns the root html box, whose child is body; the original test selected body as the fixture's outer div and therefore compared each expected height against the wrong ancestor. Corrected the traversal to select html → body → outer div → middle div → target div → content div. The expected 400px / 200px / 40px values now address the intended boxes.

- **Correction commit:** `5b681fd9ad7827c50ebedf1cf7d049668127d507`.
- **Production code:** unchanged.
- **Validation:** rerun focused and full local tests; pending user execution.
