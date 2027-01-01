# Stage 2085 — Perceptual gamut-boundary continuity and hue-wrap stability

Date: 2026-12-23  
Branch: `main`  
Module: Raster CSS color parsing  
Status: Regression tests committed; local validation pending.

## Goal

Detect visible byte-level discontinuities around perceptual color gamut boundaries and polar hue wraparound.

## Changes

- Added `TestParseRasterPerceptualGamutBoundaryContinuity` to the existing `raster_test.go`.
- Probed tiny a-axis perturbations in Lab and OKLab around high-chroma samples.
- Probed LCH and OKLCH hue values immediately below and above 0 degrees.
- Asserted that adjacent encoded sRGB channels differ by no more than one byte.
- No production-code changes and no new test file.

## Validation

Awaiting user-local execution:

```powershell
git pull --ff-only origin main
go test . -run '^TestParseRasterPerceptualGamutBoundaryContinuity$' -count=1 -v
go test ./... -count=1 -v -timeout 300s
```

CI is intentionally ignored.
