# Stage 1972 — Preserve dpcm tolerance boundaries across numeric and escaped unit spellings

Date: 2026-12-23

## Scope

Continue the CSS Media Queries Level 4 resolution-range boundary work. This stage checks that the narrowly scoped dpcm-to-dppx equality compatibility window does not depend on the numeric spelling or CSS identifier escaping of the dpcm unit.

## Changes

- Added scientific-notation equivalents for the inclusive lower and upper dpcm tolerance boundaries.
- Added escaped-identifier cases for the inclusive lower boundary and a value immediately outside that boundary.
- Kept all regression cases in the existing `TestCSSViewportRangeResolutionEquivalentUnitEquality` table in `page_pipeline_test.go`.
- No production behavior changed; no new test file was added.

## Validation

Pending user-local execution:

```powershell
go test . -run '^TestCSSViewportRangeResolutionEquivalentUnitEquality$' -count=1 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```

CI is intentionally ignored. Do not mark this stage validated until the user reports local test results.
