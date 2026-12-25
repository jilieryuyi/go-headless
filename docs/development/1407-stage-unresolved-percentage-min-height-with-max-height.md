# Stage 1407 — Unresolved percentage min-height with definite max-height

## Goal

Verify that an unresolved percentage `min-height` behaves as `auto` when the containing block has an auto height, without disabling an independently definite `max-height`.

## Regression coverage

Added `TestLayoutEmptyInlineFlowRootUnresolvedPercentageMinHeightRespectsMaxHeight` to the existing `layout_test.go` group.

- Parent is an auto-height `flow-root`.
- Atomic inline `flow-root` has `min-height: 50%` and `max-height: 40px`.
- Its natural child content height is 80px.
- The percentage minimum is unresolved, but the definite 40px maximum still clamps the atomic box.
- `content-box`: 40px content + 14px vertical padding/border = 54px outer height.
- `border-box`: 40px border-box maximum - 14px vertical edges = 26px content height.
- The descendant retains its natural 80px height; the ancestor's max constraint does not rewrite descendant content sizing.

## Production impact

No production change was made. The stage adds coverage for independent resolution of percentage min-height and definite pixel max-height in `constrainBlockContentHeight`.

## Status

- Regression committed: `b7f2cb43490fb9f0661da6f49ab14c2e865de1e5`.
- Development plan updated: `09436aca5092b797c48e70b58140ab42c333015a`.
- Local focused and full test execution: **pending**; no local repository shell is available in this session.
- CI results are intentionally ignored.
