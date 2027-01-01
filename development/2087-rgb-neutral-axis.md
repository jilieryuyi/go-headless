# Stage 2087 — Preserve the neutral axis across RGB color spaces

Date: 2026-12-23  
Branch: `main`  
Module: Raster CSS Color 4 conversion  
Status: Regression coverage committed; user-local verification pending.

## Goal

Verify that equal-channel neutral inputs in every supported RGB color space remain neutral after conversion into the raster backend's sRGB output.

## Changes

- Added `TestParseRasterRGBColorSpacesPreserveNeutralAxis` to the existing `raster_test.go`.
- Cover sRGB, linear sRGB, Display P3, A98 RGB, ProPhoto RGB, and Rec. 2020.
- Exercise dark, low, mid, high, and full-scale neutral values.
- Allow at most one byte of channel spread for matrix coefficient rounding.
- Keep coverage grouped in `raster_test.go`; no new test file and no production change.

## Validation

Awaiting user-local execution:

```powershell
git pull --ff-only origin main
go test . -run '^TestParseRasterRGBColorSpacesPreserveNeutralAxis$' -count=1 -v
go test ./... -count=1 -v -timeout 300s
```

CI is intentionally ignored.
