# Stage 2084 — Lab/LCH and OKLab/OKLCH gamut clipping boundaries

Date: 2026-12-23  
Branch: `main`  
Module: Raster CSS color parsing  
Status: Regression tests committed; local validation pending.

## Goal

Verify final sRGB output clipping and perceptual color input boundary behavior for Lab/LCH and OKLab/OKLCH.

## Changes

- Added `TestParseRasterLabOKLabGamutClipping` to the existing `raster_test.go`.
- Covered positive and negative a/b directions with equivalent LCH/OKLCH hue forms.
- Added `TestParseRasterLabOKLCHNegativeChromaAndLightnessClamping`.
- Covered negative chroma and lightness values outside each model's normalized range.
- No production-code changes and no new test file.

## Validation

Awaiting user-local execution:

```powershell
git pull --ff-only origin main
go test . -run '^(TestParseRasterLabOKLabGamutClipping|TestParseRasterLabOKLCHNegativeChromaAndLightnessClamping)$' -count=1 -v
go test ./... -count=1 -v -timeout 300s
```

CI is intentionally ignored.
