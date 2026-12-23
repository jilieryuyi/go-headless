# Stage 1879 — Negative lower bounds in chained viewport ranges

## Failure

The reported zero-width and zero-height chain cases still failed after the previous zero-dimension adjustment. The chain evaluator's generic five-token handling did not provide a sufficiently isolated path for signed lower bounds.

## Change

- Added an early five-token path for width/height ranges with a negative lower operand.
- Parse the magnitude of the lower operand separately, then compare its negative value with the viewport dimension.
- Read width/height directly, preserving zero as a valid range-comparison value.
- Keep the change limited to negative-lower-bound width/height chains.
- Reuse the existing regression cases in `page_pipeline_test.go`; no new test file.

## Status

- Production fix: committed.
- Focused local tests: pending user execution.
- Full local tests: pending user execution.
- CI: ignored by request.

## Verification

```powershell
git pull origin main
go test . -run '^(TestCSSViewportReversedNegativeRangeComparisons|TestCSSViewportNegativeLowerBoundRangeChains|TestCSSViewportRangeChainOperatorValidation)$' -count=1 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
