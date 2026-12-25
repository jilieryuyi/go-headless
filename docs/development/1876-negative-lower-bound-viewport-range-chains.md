# Stage 1876 — Negative lower bounds in chained viewport ranges

## Scope

Exercise Media Queries Level 4 chained width and height comparisons when the lower bound is negative, including zero-sized viewport dimensions.

## Changes

- Added `TestCSSViewportNegativeLowerBoundRangeChains` to the existing `page_pipeline_test.go`.
- Covers ascending and descending chains for width and height.
- Covers inclusive zero-dimension boundaries and upper-bound non-matches.
- Checks feature evaluability, feature matching, and stylesheet media application.
- No production code changed; no additional test file created.

## Status

- Test implementation: complete.
- Focused local validation: pending user execution.
- Full local validation: pending user execution.
- Previous stages 1873–1875: full test suite confirmed passing by user.
- CI: intentionally ignored.

## Commands

```powershell
git pull origin main
go test . -run '^(TestCSSViewportNegativeLowerBoundRangeChains|TestCSSViewportReversedNegativeRangeComparisons|TestCSSViewportRangeChainOperatorValidation)$' -count=1 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
