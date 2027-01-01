# Stage 1410 — Descendant percentage max-height uses the containing block's clamped used height

## Goal

Guard the rule that descendant percentage height constraints use the containing block's used content height after its own min/max constraints have been applied.

## Regression coverage

Added `TestLayoutInlineFlowRootPercentageMaxHeightUsesContainingBlockMinHeightClamp` to the existing `layout_test.go` layout test group.

- Parent has `height: 200px` and `min-height: 240px`, so its used content height is expected to be 240px.
- Atomic inline `flow-root` child has `max-height: 50%` and a natural 180px content descendant.
- The child's percentage max-height should therefore be 120px, based on the parent's clamped 240px content height.
- With 14px of child vertical padding and borders, `content-box` yields 120px content / 134px outer height; `border-box` yields 106px content / 120px outer height.
- The natural descendant content height remains 180px.

## Production impact

No production code changed. This is a focused regression test for the existing constrained-height propagation path.

## Status

- Regression committed: `249939faa3f576b2c5d1a99512d5c1636a8e34d3`.
- Development plan updated: `8bcfa0f9692c4ac1301a6ce0ef00cd771c3c5498`.
- Local focused and full test execution: **pending**; no local repository shell is available in this session.
- CI results are intentionally ignored.
