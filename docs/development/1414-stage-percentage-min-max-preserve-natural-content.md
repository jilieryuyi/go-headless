# Stage 1414 — Percentage min/max conflict preserves content above both limits

## Goal

Extend percentage min/max precedence coverage to the case where an atomic inline flow-root's natural content is already taller than both resolved constraints.

## Regression coverage

Added `TestLayoutInlineFlowRootPercentageMinHeightOverridesMaxHeightAboveNaturalContent` to the existing `layout_test.go` test group.

- Containing block content height: 200px.
- `min-height: 75%` resolves to 150px.
- `max-height: 50%` resolves to 100px.
- Natural descendant content height: 180px.
- The used content height must remain 180px; the smaller max-height must not incorrectly clamp it because min-height takes precedence over max-height when the constraints conflict.
- Both `content-box` and `border-box` are covered; with 10px vertical padding and 4px vertical borders, outer height is 194px.

## Production impact

No production code changed. This is a complementary regression case to Stage 1413, which checks natural content shorter than the resolved minimum.

## Status

- Regression committed: `e1c2dc1044d22bca3a1b0697f3f991aa9a394f1e`.
- Development plan updated: `60013c7e40f3ccfd2340fce2b60b675d78a381f5`.
- Local focused and full test execution: **pending**; no local repository shell is available in this session.
- CI results are intentionally ignored.
