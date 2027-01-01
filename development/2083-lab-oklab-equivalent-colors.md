# Stage 2083 — Lab/LCH and OKLab/OKLCH equivalent color samples

Date: 2026-12-23  
Branch: `main`  
Module: Raster CSS color parsing  
Status: Implementation committed; local validation pending.

## Goal

Check cross-model conversion consistency using equivalent in-gamut colors represented in all four perceptual CSS color syntaxes.

## Changes

- Added `TestParseRasterLabAndOKLabEquivalentColorSamples` to existing `raster_test.go`.
- Added four chromatic samples: rose, sky blue, leaf green, and blue-gray.
- Each sample is represented as Lab, LCH, OKLab, and OKLCH.
- Asserted sRGB channel agreement within ±1 byte and opaque alpha.
- No production-code change and no new test file.

## Validation

Awaiting user-local execution:

```powershell
git pull --ff-only origin main
go test . -run '^TestParseRasterLabAndOKLabEquivalentColorSamples$' -count=1 -v
go test ./... -count=1 -v -timeout 300s
```

CI is intentionally ignored.
