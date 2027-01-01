# Stage 1406 — Unresolved percentage max-height with definite min-height

## Goal

Verify that a percentage `max-height` is ignored when the containing block has an auto height, even when the child has a definite pixel `min-height`.

## Regression coverage

Added `TestLayoutEmptyInlineFlowRootUnresolvedPercentageMaxHeightDoesNotClampMinHeight` to the existing `layout_test.go` group.

- Parent is an auto-height `flow-root`, so its height is not definite.
- Child is an empty atomic inline `flow-root` with `min-height: 40px` and `max-height: 25%`.
- The percentage max-height is unresolved and must behave as `none`; the definite minimum remains effective.
- `content-box`: 40px content + 14px vertical padding/border = 54px outer height.
- `border-box`: 40px border-box minimum - 14px vertical edges = 26px content height.

## Production impact

No production change was made. This stage adds regression coverage around the existing definite-containing-block check in `constrainBlockContentHeight`.

## Status

- Regression committed: `affac58cfad8a65129061c85fff7cd5c3d756b0e`.
- Development plan updated: `d88e9e57546985654ef4bba3b73354d92978deb2`.
- Local focused and full test execution: **pending**; no local repository shell is available in this session.
- CI results are intentionally ignored.
