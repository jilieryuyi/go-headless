# Stage 2081 — Lab/LCH D50 neutral-ramp and adaptation precision

Date: 2026-12-23  
Branch: `main`  
Module: Raster CSS color parsing  
Status: Implementation committed; local validation pending.

## Goal

Strengthen exact-output coverage for Lab/LCH conversion from the D50 reference white through Bradford adaptation to D65 and encoded sRGB.

## Changes

- Added `TestParseRasterLabLCHD50NeutralRamp` to the existing `raster_test.go`.
- Tested lightness levels 0, 25, 50, 75, and 100.
- Compared Lab with LCH at varied hue angles and zero chroma.
- Asserted exact neutral sRGB bytes: 0, 59, 119, 185, and 255.
- No production-code change and no new test file.

## Validation

Awaiting user-local execution:

```powershell
git pull --ff-only origin main
go test . -run '^TestParseRasterLabLCHD50NeutralRamp$' -count=1 -v
go test ./... -count=1 -v -timeout 300s
```

CI is intentionally ignored.
