# Stage 1461 — empty hidden promoted inline flow-root remains an atomic margin boundary

## Goal

Verify that a hidden modern inline flow-root promoted through nested display:contents still separates adjacent block margins when its in-flow child has zero height. Non-empty-child coverage alone does not establish that the atomic boundary survives an empty content box.

## Regression coverage

- Extend the existing TestLayoutHiddenPromotedModernInlineFlowRootSeparatesAdjacentBlockMargins in layout_test.go.
- Add a zero-height atomic child case while retaining the existing positive, negative, and mixed-sign margin controls.
- Keep visibility:hidden, both modern display keyword orders, nested display:contents wrappers, and checks for both external gaps.
- Assert the empty child remains represented in the layout tree and the atomic inline flow-root content height is exactly zero.
- Do not add a new test file or change production layout code.

## Status

- [x] Add zero-height child case to the existing grouped regression.
- [x] Assert zero-height atomic content and retained child layout node.
- [x] Update the development plan and roadmap.
- [ ] Run focused local regression and full local test suite; validation pending.
- [x] Ignore CI results as a development gate.

## Implementation

- Regression-only change; production layout implementation is unchanged.
- CI results are intentionally ignored.
