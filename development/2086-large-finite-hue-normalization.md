# Stage 2086 — Large finite hue-unit normalization

Date: 2026-12-23  
Branch: `main`  
Module: Raster CSS perceptual color parsing  
Status: Regression coverage committed; user-local validation pending.

## Goal

Protect CSS hue normalization from intermediate floating-point overflow when very large but finite values use degrees, gradians, radians, or turns.

## Changes

- Added `TestParseRasterHueLargeFiniteUnits` to the existing `raster_test.go`.
- Cover large positive and negative degree values and near-maximum finite values in gradian, turn, and radian units.
- Added end-to-end LCH and OKLCH equivalence checks against normalized degree values.
- Reused the existing raster test file; no new test file and no production-code change. The implementation already reduces values in their original unit before converting to degrees.

## Validation

Awaiting user-local execution:

```powershell
git pull --ff-only origin main
go test . -run '^(TestParseRasterHueLargeFiniteUnits|TestParseRasterPerceptualColorsAcceptLargeFiniteHueUnits)$' -count=1 -v
go test ./... -count=1 -v -timeout 300s
```

CI is intentionally ignored.
