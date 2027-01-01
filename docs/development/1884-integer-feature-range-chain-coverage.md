# Stage 1884 — Expand integer display-feature range-chain boundary coverage

## Scope

Extend the existing integer display-feature range-chain matrix to exercise exact boundaries, zero-valued features, and integer-token validation.

## Changes

- Added inclusive and strict-boundary cases for the fixed color-depth value.
- Added zero-valued monochrome and color-index chains, including negative bounds.
- Added exact and strict-boundary cases for horizontal and vertical viewport segment counts.
- Added fractional and exponent-form operands that must fail integer range syntax validation.
- Reused `TestCSSViewportRangeChainDirectionAcrossFeatureFamilies` in `page_pipeline_test.go`.
- No new test file and no production-code change.

## Status

- Regression tests: committed.
- Focused and full local validation: pending user execution.
- CI: ignored by request.

## Verification

```powershell
git pull origin main
go test . -run '^TestCSSViewportRangeChainDirectionAcrossFeatureFamilies$' -count=1 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
