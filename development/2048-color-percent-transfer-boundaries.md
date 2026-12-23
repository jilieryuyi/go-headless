# Stage 2048 — CSS color() percentage transfer-boundary equivalence

**Date:** 2026-12-23  
**Branch:** `main`  
**Status:** Implemented; awaiting user-local validation.

## Scope

Exercise percentage channel normalization at low-end transfer-function boundaries and verify it produces the same raster output as normalized numeric notation.

## Completed

- Added paired numeric/percentage samples immediately below, at, and above the sRGB transfer transition for sRGB, linear sRGB, and Display P3.
- Added ProPhoto RGB samples around its 1/32 encoded-channel transition.
- Added Rec.2020 samples around its low-end transfer transition.
- Added representative Adobe RGB samples to the same grouped regression.
- Asserted percentage and numeric forms produce identical RGBA output and that neutral input remains neutral.
- Kept all coverage in the existing `raster_test.go`; no new test file.
- No production code changed.

## Build-fix follow-up

- Removed the test-only `strconv` dependency and its float-parsing helper. Boundary samples now carry explicit numeric/percentage string pairs, so the test has no dependency on that import.

## Validation

The user's latest full-suite pass validates Stage 2047. Stage 2048's new focused test has not yet been run. Please run:

```powershell
go test . -run '^TestParseRasterColorFunctionPercentTransferBoundaries$' -count=1 -v
```

CI results are intentionally ignored.
