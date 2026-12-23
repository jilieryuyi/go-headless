# Stage 2043 — XYZ D50/D65 gamut-clipping regressions

**Date:** 2026-12-23  
**Branch:** `main`  
**Status:** Implemented; awaiting user-local full-suite confirmation.

## Scope

Exercise out-of-sRGB-gamut XYZ inputs for both D65 and D50 white points. The D50 cases additionally validate that Bradford chromatic adaptation occurs before clipping to the sRGB output gamut.

## Completed

- Added XYZ D65 samples with negative and above-one linear sRGB components.
- Added XYZ D50 samples exercising Bradford adaptation and clipping.
- Asserted exact clipped 8-bit channels and alpha preservation.
- Kept all tests in the existing `raster_test.go`; no additional test file.
- Recorded the user's Stage 2042 full-suite pass in `DEVELOPMENT_PLAN.md`.

## Validation

The user reported that `go test ./... -count=1 -v -timeout 300s` passed before this stage. Per instruction, it was not rerun for this change. Run locally:

```powershell
go test . -run '^TestParseRasterXYZD50D65GamutClipping$' -count=1 -v
go test ./... -count=1 -v -timeout 300s
```

CI results are intentionally ignored.
