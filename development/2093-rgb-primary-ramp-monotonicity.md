# Stage 2093 — RGB primary ramp monotonicity

Date: 2026-12-23  
Branch: `main`  
Module: Raster CSS Color 4 conversion  
Status: Regression coverage committed; user-local verification pending.

## Goal

Check end-to-end monotonicity through each supported RGB transfer curve and conversion matrix, beyond testing only the transfer-curve breakpoints.

## Changes

- Added `TestParseRasterRGBColorSpacesPrimaryRampsMonotonic` to `raster_test.go`.
- Cover sRGB, linear sRGB, Display P3, A98 RGB, ProPhoto RGB, and Rec. 2020.
- Sweep red, green, and blue independently from 0% through 100% in 1% increments.
- Assert the corresponding output sRGB channel never decreases and reaches 255.
- Reuse the existing test file; no production changes and no new test file.
- Mark Stage 2092 validated based on the user's report that the full test suite passed.

## Validation

Awaiting user-local execution:

```powershell
git pull --ff-only origin main
go test . -run '^TestParseRasterRGBColorSpacesPrimaryRampsMonotonic$' -count=1 -v
go test ./... -count=1 -v -timeout 300s
```

CI is intentionally ignored.
