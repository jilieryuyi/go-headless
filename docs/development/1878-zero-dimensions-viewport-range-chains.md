# Stage 1878 — Zero dimensions in chained viewport range evaluation

## Problem

The five-token chained range path delegated width and height to `cssViewportFeatureValue`. That helper treats zero dimensions as unavailable, which is appropriate for boolean and min/max feature evaluation but incorrect for numeric range comparisons such as `-1px < width <= 0px`.

## Fix

- For width/height range feature tokens, read the numeric viewport dimension directly, including zero.
- Keep the special handling scoped to range-type width/height features.
- Preserve the existing feature-value helper behavior for other media feature paths.
- Reuse existing tests in `page_pipeline_test.go`; no new test file.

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
