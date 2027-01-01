# Stage 2094 — RGB extended-range clipping safety

Date: 2026-12-23  
Branch: `main`  
Module: Raster CSS Color 4 conversion  
Status: Regression coverage committed; user-local verification pending.

## Goal

Exercise finite values well outside the nominal [0, 1] channel interval through every supported RGB conversion path, ensuring final sRGB output clipping is deterministic and safe.

## Changes

- Added `TestParseRasterRGBColorSpacesExtendedRangeClipping` to `raster_test.go`.
- Cover sRGB, linear sRGB, Display P3, A98 RGB, ProPhoto RGB, and Rec. 2020.
- Check all-negative, all-high, and isolated-primary high inputs.
- Assert expected opaque black, white, and primary endpoint outputs.
- Reuse the existing test file; no production changes and no new test file.
- Mark Stage 2093 validated based on the user's report that the full test suite passed.

## Validation

Awaiting user-local execution:

```powershell
git pull --ff-only origin main
go test . -run '^TestParseRasterRGBColorSpacesExtendedRangeClipping$' -count=1 -v
go test ./... -count=1 -v -timeout 300s
```

CI is intentionally ignored.
