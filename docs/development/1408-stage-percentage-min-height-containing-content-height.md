# Stage 1408 — Percentage min-height uses containing block content height

## Goal

Confirm that a percentage `min-height` on an atomic inline `flow-root` resolves against the containing block's content height, not its outer height including padding and borders.

## Regression coverage

Added `TestLayoutEmptyInlineFlowRootPercentageMinHeightUsesContainingContentHeight` to the existing `layout_test.go` group.

- Parent has `height: 200px`, plus vertical padding and borders.
- Its content height must remain 200px; the outer edges do not enlarge the percentage basis.
- Child has `min-height: 25%`, vertical padding, and borders.
- `content-box`: child content height is 50px and outer height is 64px.
- `border-box`: child content height is 36px and outer height is 50px.

## Production impact

No production change was made. This is a regression guard for the existing containing-block content-height value passed into block sizing.

## Status

- Regression committed: `f76ba97eb6ed2ccb34fca7177e76c20cdf6268f8`.
- Development plan updated: `194b7ee33ce0fff7e95ab5091fabee31d54592b6`.
- Local focused and full test execution: **pending**; no local repository shell is available in this session.
- CI results are intentionally ignored.
