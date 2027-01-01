# Stage 2082 — OKLab/OKLCH neutral-ramp precision and monotonicity

Date: 2026-12-23  
Branch: `main`  
Module: Raster CSS color parsing  
Status: Implementation committed; local validation pending.

## Goal

Verify neutral OKLab/OKLCH conversion at multiple lightness levels, including the encoded-sRGB output curve and monotonicity.

## Changes

- Added `TestParseRasterOKLabOKLCHNeutralRamp` to the existing `raster_test.go`.
- Covered normalized lightness 0, 0.1, 0.25, 0.5, 0.75, 0.9, and 1.
- Compared OKLab with zero-chroma OKLCH using varied hue values and units.
- Asserted exact neutral RGB bytes (0, 3, 34, 99, 174, 222, 255), opaque alpha, and strict monotonicity.
- No production-code change and no new test file.

## Validation

Awaiting user-local execution:

```powershell
git pull --ff-only origin main
go test . -run '^TestParseRasterOKLabOKLCHNeutralRamp$' -count=1 -v
go test ./... -count=1 -v -timeout 300s
```

CI is intentionally ignored.
