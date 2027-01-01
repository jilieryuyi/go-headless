# Stage 1416 — Percentage min-height precedence above max-height

## Goal

Cover the CSS sizing rule that a larger minimum height wins over a smaller maximum height even when natural content exceeds both limits.

## Regression coverage

- Added `TestLayoutInlineFlowRootPercentageMinHeightOverridesMaxHeightAboveBothLimits` to the existing root `layout_test.go`.
- Reuses one table-driven test for `content-box` and `border-box`; no new test file.
- Uses a 200px definite containing-block content height, `min-height: 75%` (150px), `max-height: 50%` (100px), and 180px natural content.
- Expected used content heights: 150px for content-box and 136px for border-box, with outer heights 164px and 150px respectively.
- Confirms the natural descendant remains 180px and overflows rather than allowing the smaller max-height to override min-height.

## Status

- [x] Add grouped regression coverage to `layout_test.go`.
- [x] Commit directly to `main`.
- [ ] Run focused test `go test ./... -run '^TestLayoutInlineFlowRootPercentageMinHeightOverridesMaxHeightAboveBothLimits$' -count=1`.
- [ ] Run full local suite `go test ./... -count=1 -v -timeout 10s`.
- [ ] Mark validation complete only after local results are available.

CI results are intentionally ignored and do not affect this stage.
