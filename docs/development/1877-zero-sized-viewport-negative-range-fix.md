# Stage 1877 — Zero-sized viewport values in reversed negative ranges

## Problem

The reversed negative lower-bound path used `cssViewportRangeLengthFeatureValue`, which reports width/height as unavailable when the dimension is zero. This incorrectly made valid comparisons such as `-1px < width` fail for a zero-width viewport.

## Fix

- Read the width/height numeric value directly in the dedicated reversed negative-bound path.
- Treat zero as a valid numeric viewport dimension for this range comparison.
- Keep the general helper unchanged so existing boolean and min/max feature semantics are not broadened.
- Reuse the existing zero-width and zero-height regression cases in `page_pipeline_test.go`; no new test file.

## Status

- Production fix: complete.
- Focused local validation: pending user execution.
- Full local validation: pending user execution.
- CI: intentionally ignored.

## Commands

```powershell
git pull origin main
go test . -run '^(TestCSSViewportReversedNegativeRangeComparisons|TestCSSViewportNegativeLowerBoundRangeChains|TestCSSViewportRangeChainOperatorValidation)$' -count=1 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
