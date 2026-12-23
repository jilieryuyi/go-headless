# Stage 1883 — Expand resolution range-chain unit and precision coverage

## Scope

Extend the existing resolution range-chain regression matrix around accepted unit aliases, exact boundary semantics, and invalid numeric bounds.

## Changes

- Added ascending and descending chains using the `x` unit alias.
- Added strict lower- and upper-bound equality exclusions.
- Added nearby `dpcm` values to protect exact conversion behavior around the 1dppx boundary.
- Added negative-bound behavior and rejection of non-finite numeric input.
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
