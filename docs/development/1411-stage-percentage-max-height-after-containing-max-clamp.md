# Stage 1411 — Descendant percentage max-height uses the containing block's max-height-clamped used height

## Goal

Verify that a descendant percentage `max-height` resolves against the containing block's used content height after the containing block's own `max-height` constraint is applied.

## Regression coverage

Added `TestLayoutInlineFlowRootPercentageMaxHeightUsesContainingBlockMaxHeightClamp` to the existing `layout_test.go` group.

- Parent has `height: 300px` and `max-height: 240px`, so its used content height is expected to be 240px.
- Atomic inline `flow-root` child has `max-height: 50%` and a natural 180px content descendant.
- The child's percentage max-height should resolve to 120px from the parent's clamped 240px content height.
- With 14px of child vertical padding and borders, `content-box` yields 120px content / 134px outer height; `border-box` yields 106px content / 120px outer height.
- The natural descendant content height remains 180px.

## Production impact

No production code changed. This stage adds a paired regression case for the min-height-clamp scenario covered by Stage 1410.

## Status

- Regression committed: `819a2c0a73e69fc9ea2aceb4d58f70f164e98e29`.
- Development plan updated: `3ecf47e2c79685c5329d0dec698a3fc994efe242`.
- Local focused and full test execution: **pending**; no local repository shell is available in this session.
- CI results are intentionally ignored.
