# Stage 1882 — Expand aspect-ratio range-chain regression coverage

## Scope

The existing stylesheet media-query tests covered basic aspect-ratio comparisons and one equality chain. This stage expands coverage of chained comparisons without changing production behavior.

## Changes

- Added ascending and descending aspect-ratio chains.
- Covered inclusive and exclusive boundaries at both ends.
- Covered values inside and outside the interval.
- Added a zero-sized viewport case to ensure unavailable aspect ratio does not match.
- Kept all cases in `TestStylesheetMediaAppliesForViewport` in `page_pipeline_test.go`.
- No new test file and no production-code change.

## Status

- Regression tests: committed.
- Focused and full local validation: pending user execution.
- CI: ignored by request.

## Verification

```powershell
git pull origin main
go test . -run '^TestStylesheetMediaAppliesForViewport$' -count=1 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
