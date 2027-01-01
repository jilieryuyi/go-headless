# Stage 2044 — XYZ extended-range and conversion-overflow regressions

**Date:** 2026-12-23  
**Branch:** `main`  
**Status:** Implemented; awaiting user-local validation.

## Scope

Expand XYZ D50/D65 coverage beyond nominal channel values and verify safe rejection when finite input components overflow during matrix conversion.

## Completed

- Added XYZ D65 samples with values above 1, asserting that gamut clipping occurs after XYZ-to-linear-sRGB conversion.
- Added XYZ D50 samples with extended-range components, exercising Bradford adaptation before clipping.
- Added large finite XYZ D65 and D50 samples that overflow during conversion and must return an error.
- Kept all regression tests in the existing `raster_test.go`.
- Corrected the plan's validation bookkeeping: Stage 2042's reported failure remains pending until the fixed expectation is confirmed by the user; Stage 2043 remains pending too.

## Validation

No Go tests were executed remotely. Run locally:

```powershell
go test . -run '^TestParseRasterXYZExtendedRangeAndOverflow$' -count=1 -v
go test ./... -count=1 -v -timeout 300s
```

CI results are intentionally ignored.
