# Stage 2080 — Cross-function alpha byte-rounding consistency

Date: 2026-12-23  
Branch: `main`  
Module: Raster CSS color parsing  
Status: Implementation committed; local validation pending.

## Goal

Verify that alpha conversion in the existing CSS color-function families produces consistent 8-bit results at byte-rounding boundaries, rather than validating only `color()`.

## Changes

- Added `TestParseRasterAlphaByteRoundingAcrossColorFunctions` to the existing `raster_test.go`.
- Covered RGB, HSL, HWB, Lab, LCH, OKLab, and OKLCH.
- For each function, compare normalized numeric and percentage alpha values immediately below and above the half-step thresholds for output bytes 64, 128, and 192.
- No production-code change and no new test file.

## Validation

Awaiting user-local execution:

```powershell
git pull --ff-only origin main
go test . -run '^TestParseRasterAlphaByteRoundingAcrossColorFunctions$' -count=1 -v
go test ./... -count=1 -v -timeout 300s
```

CI is intentionally ignored.
