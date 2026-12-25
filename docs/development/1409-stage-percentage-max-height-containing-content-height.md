# Stage 1409 — Percentage max-height uses containing block content height

## Goal

Confirm that a percentage `max-height` on an atomic inline `flow-root` resolves against the containing block's content height, not its outer height including padding and borders.

## Regression coverage

Added `TestLayoutEmptyInlineFlowRootPercentageMaxHeightUsesContainingContentHeight` to the existing `layout_test.go` group.

- Parent has `height: 200px`, plus vertical padding and borders.
- Its content height must remain 200px; outer edges do not enlarge the percentage basis.
- Child has `max-height: 25%`, vertical padding, and borders, with an 80px natural-height descendant.
- `content-box`: max content height is 50px and child outer height is 64px.
- `border-box`: max border-box height is 50px, leaving 36px content height.
- The descendant's own natural content height remains 80px after the ancestor's used height is clamped.

## Production impact

No production change was made. This adds a regression guard for percentage max-height resolution and the existing box-sizing conversion in block sizing.

## Status

- Regression committed: `b7f4bbd1cf5b60f46e042c04134ae74e81de295f`.
- Development plan updated: `107422093dab5fb37024384e71b734b491483041`.
- Local focused and full test execution: **pending**; no local repository shell is available in this session.
- CI results are intentionally ignored.
