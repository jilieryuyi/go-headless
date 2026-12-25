# Stage 1972 — dpcm tolerance and strict range boundaries

Date: 2026-12-23
Branch: `main`
Status: Implemented; local verification pending.

## Scope

Pin down behavior immediately outside the compatibility equality tolerance used for rounded decimal `dpcm` spellings of `1dppx`. Values below the lower boundary must remain strictly below the actual resolution; values above the upper boundary must remain strictly above it. The same ordering must hold when the `resolution` feature is the left operand.

## Changes

- Extended the existing resolution-equivalence table in `page_pipeline_test.go`.
- Covered strict and inclusive comparisons just outside both tolerance boundaries.
- Added reversed-operand checks for lower and upper boundaries.
- No production code changes and no additional test file.

## Validation

Pending user-local execution:

```powershell
go test . -run '^TestCSSViewportRangeResolutionEquivalentUnitEquality$' -count=1 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```

CI results are intentionally ignored per project instructions.
