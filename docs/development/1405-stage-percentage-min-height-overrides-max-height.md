# Stage 1405 — Percentage min-height overrides percentage max-height

## Goal

Characterize CSS minimum/maximum height precedence for an empty atomic inline `flow-root` when both constraints are percentages resolved against a definite containing block.

## Coverage

Added `TestLayoutEmptyInlineFlowRootPercentageMinHeightOverridesMaxHeight` to the existing `layout_test.go`:

- Containing block height: 200px.
- `min-height: 25%` resolves to 50px; `max-height: 20%` resolves to 40px.
- CSS minimum sizing wins when the minimum exceeds the maximum.
- `content-box`: 50px content height plus 14px vertical padding/border = 64px outer height.
- `border-box`: 50px used border-box height minus 14px vertical edges = 36px content height.
- The test is table-driven and remains colocated with existing atomic inline flow-root sizing tests.

## Implementation

No production change was needed: the existing `constrainBlockContentHeight` applies max-height first and min-height second. This stage locks down that ordering for percentage constraints and atomic inline promotion.

## Status

- Regression added and committed: `9ee7727756b73c662227d1c48797f4ee9006d1b7`.
- Development plan updated in commit `da11735614d5b77f17957e41d76d3ed859a35ae9`.
- Local focused and full test execution: **pending** (no local repository shell is available in this session).
- CI results: intentionally ignored; they do not affect stage status.
