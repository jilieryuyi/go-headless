# Stage 2079 — CSS color() alpha byte-rounding boundaries

Date: 2026-12-23  
Branch: `main`  
Module: Raster CSS color parsing  
Status: Implementation committed; local validation pending.

## Goal

Pin down alpha conversion at the byte-rounding boundaries. The existing grouped alpha test covered broad fractional values and the exact 0.5 tie, but did not exercise values immediately below and above several half-byte thresholds.

## Changes

- Extended `TestParseRasterColorFunctionAlphaRoundingAndClamping` in the existing `raster_test.go`.
- Added numeric and percentage forms immediately below and above the half-step thresholds that round to output bytes 64, 128, and 192.
- Retained the exact 0.5 tie case and existing clamping, zero, and full-opacity checks.
- No production-code change and no new test file.

## Validation

Awaiting user-local execution:

```powershell
git pull --ff-only origin main
go test . -run '^TestParseRasterColorFunctionAlphaRoundingAndClamping$' -count=1 -v
go test ./... -count=1 -v -timeout 300s
```

CI is intentionally ignored.
