# Stage 2039 — Adobe RGB transfer-curve reference regressions

**Date:** 2026-12-23  
**Branch:** `main`  
**Status:** Implemented; awaiting user-local full-suite confirmation.

## Scope

Strengthen the existing CSS `color(a98-rgb ...)` raster conversion coverage. Adobe RGB (1998) decodes encoded channels with the 563/256 exponent before conversion to linear sRGB.

## Completed

- Added neutral reference samples at 10%, 25%, 50%, 75%, and 99% encoded input.
- Asserted expected sRGB output bytes (19, 62, 129, 193, and 253).
- Asserted neutral channel equality and opaque alpha for every sample.
- Kept all tests in the existing `raster_test.go`; no additional test file.
- Recorded the user's Stage 2038 full-suite pass in `DEVELOPMENT_PLAN.md`.

## Validation

The user reported that `go test ./... -count=1 -v -timeout 300s` passed before this stage. Per instruction, it was not rerun for this change. Run locally:

```powershell
go test . -run '^TestParseRasterAdobeRGBGammaReferenceSamples$' -count=1 -v
go test ./... -count=1 -v -timeout 300s
```

CI results are intentionally ignored.
