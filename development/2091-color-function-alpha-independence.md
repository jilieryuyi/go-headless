# Stage 2091 — Alpha independence across color() color spaces

Date: 2026-12-23  
Branch: `main`  
Module: Raster CSS Color 4 conversion  
Status: Regression coverage committed; user-local verification pending.

## Goal

Verify that alpha parsing, percentage handling, and clamping behave identically across supported `color()` color spaces, and that alpha never affects RGB conversion.

## Changes

- Added `TestParseRasterColorFunctionAlphaIsIndependentOfColorSpace` to `raster_test.go`.
- Cover sRGB, linear sRGB, Display P3, A98 RGB, ProPhoto RGB, Rec. 2020, XYZ-D65, and XYZ-D50.
- Test zero, fractional, percentage, opaque, and above-one alpha values.
- Assert converted RGB channels match the opaque baseline for every alpha input.
- Reuse the existing test file; no production changes and no new test file.
- Mark Stage 2090 validated based on the user's report that the full test suite passed.

## Validation

Awaiting user-local execution:

```powershell
git pull --ff-only origin main
go test . -run '^TestParseRasterColorFunctionAlphaIsIndependentOfColorSpace$' -count=1 -v
go test ./... -count=1 -v -timeout 300s
```

CI is intentionally ignored.
