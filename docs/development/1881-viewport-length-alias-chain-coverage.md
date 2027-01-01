# Stage 1881 — Expand viewport length alias range-chain coverage

## Scope

Stage 1880 aligned syntax validation for legacy `min-` and `max-` viewport length aliases. This stage strengthens runtime matching coverage so each alias is exercised in both ascending and descending chains, with explicit out-of-bound cases.

## Changes

- Added descending chain cases for `min-width`, `max-width`, `min-height`, and `max-height`.
- Added upper/lower boundary misses to verify runtime comparisons, not merely parser acceptance.
- Kept all cases in `TestCSSViewportNegativeLowerBoundRangeChains` in `page_pipeline_test.go`.
- No production code changes and no new test files.

## Status

- Regression tests: committed.
- Focused and full local validation: pending user execution.
- CI: ignored by request.

## Verification

```powershell
git pull origin main
go test . -run '^TestCSSViewportNegativeLowerBoundRangeChains$' -count=1 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
