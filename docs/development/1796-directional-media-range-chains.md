# Stage 1796 — Directional operators in chained media ranges

Date: 2026-12-23

## Goal

Align chained CSS media-feature range parsing and evaluation with the directional operator grammar in Media Queries Level 4.

## Implementation

- Added a shared chain-operator validator.
- Ascending chains accept only `<` and `<=` on both sides.
- Descending chains accept only `>` and `>=` on both sides.
- Equality remains supported for single comparisons, but is rejected inside a chained range.
- Applied the same validation to integer display features, width, height, aspect-ratio, and resolution in both syntax validation and matching.
- Kept regression tests in the existing `page_pipeline_test.go`; no additional test file.

## Regression coverage

- Valid exclusive and inclusive ascending chains.
- Valid exclusive and inclusive descending chains.
- Invalid equality-containing chains.
- Invalid mixed-direction chains.
- Stylesheet application and `not` behavior for invalid ranges.
- Color-depth and viewport-segment integer range features.

## Verification

Awaiting user-local focused and full-suite verification.

```powershell
go test . -run '^(TestCSSViewportSegmentCountMediaFeatures|TestCSSViewportDisplayFeatureRangeNegation|TestStylesheetMediaAppliesForViewport)$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```

Specification: https://www.w3.org/TR/mediaqueries-4/#mq-range-context

All development is performed directly on `main`. CI results are intentionally ignored.
