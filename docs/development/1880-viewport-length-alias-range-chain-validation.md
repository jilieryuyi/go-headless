# Stage 1880 — Align viewport length alias chain syntax validation

## Finding

The five-token chain matcher already accepts the shared set of viewport length features, including the legacy `min-` and `max-` spellings. The syntax/evaluability checker had a narrower condition and accepted only literal `width` and `height`, so the two layers were inconsistent.

## Change

- Reuse `cssViewportRangeLengthFeature` in the five-token chain syntax check.
- Add regression cases for `min-width`, `max-width`, `min-height`, and `max-height` in the existing `TestCSSViewportNegativeLowerBoundRangeChains` test.
- Keep tests grouped in `page_pipeline_test.go`; no new test file.

## Status

- Production change: committed.
- Regression tests: committed.
- Focused and full local validation: pending user execution.
- CI: ignored by request.

## Verification

```powershell
git pull origin main
go test . -run '^(TestCSSViewportNegativeLowerBoundRangeChains|TestCSSViewportReversedNegativeRangeComparisons|TestCSSViewportRangeChainOperatorValidation)$' -count=1 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
