# Stage 1462 — empty child margins inside hidden promoted inline flow-root

## Goal

Verify that a zero-height in-flow child with positive top and bottom margins is contained by the BFC established by a hidden modern inline flow-root promoted through nested display:contents. The child's own adjoining margins should collapse internally, but must not escape the atomic formatting context or alter its external sibling margin boundary.

## Regression coverage

- Extend TestLayoutHiddenPromotedModernInlineFlowRootSeparatesAdjacentBlockMargins in layout_test.go.
- Add an empty child with 0px height, 7px top margin, and 11px bottom margin; assert its margins collapse internally to an 11px contribution to the flow-root content height.
- Assert the child layout node remains present with zero content height.
- Retain both display keyword orders, visibility:hidden, nested display:contents promotion, and 30px/40px external sibling gaps.
- Keep the regression in the existing layout test file; no production change.

## Status

- [x] Add empty-child positive-margin containment case.
- [x] Assert child content height and containing atomic flow-root content height separately.
- [x] Preserve the existing zero-margin empty-child and signed external-margin controls.
- [x] Update the development plan and roadmap.
- [ ] Run focused local regression and full local Go test suite; validation pending.
- [x] Ignore CI results as a development gate.

## Implementation

- Regression-only change; production layout implementation is unchanged.
- CI results are intentionally ignored.
