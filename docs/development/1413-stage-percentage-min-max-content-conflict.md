# Stage 1413 — Atomic inline percentage min-height overrides smaller percentage max-height with content

## Goal

Extend the percentage min/max conflict coverage from empty atomic inline flow-root boxes to non-empty boxes with natural descendant content.

## Regression coverage

Added `TestLayoutInlineFlowRootPercentageMinHeightOverridesMaxHeightWithContent` to the existing `layout_test.go` group.

- Containing block has a definite 200px content height.
- Atomic inline `flow-root` has `min-height: 75%` and `max-height: 50%`.
- The minimum wins over the smaller maximum: the minimum is 150px.
- `content-box`: 150px content height plus 14px padding/border gives 164px outer height.
- `border-box`: 150px outer height leaves 136px content height.
- The child has a natural 80px content height, which is asserted independently.

## Production impact

No production code changed. This adds non-empty content coverage alongside the existing empty-box percentage min/max precedence test.

## Status

- Regression committed: `c86d236ec1445b1cf73b0a592be782046dd6d68c`.
- Development plan updated: `ba45712d6c0f25b6b6363a4faace363744c17f19`.
- Local focused and full test execution: **pending**; no local repository shell is available in this session.
- CI results are intentionally ignored.
