# Stage 2041 — Wide-gamut to sRGB gamut-clipping regressions

**Date:** 2026-12-23  
**Branch:** `main`  
**Status:** Implemented; awaiting user-local full-suite confirmation.

## Scope

Verify that wide-gamut Display P3 and Rec.2020 colors are transformed into linear sRGB before the raster output clips components outside the sRGB gamut.

## Completed

- Added mixed-channel Display P3 and Rec.2020 samples that produce negative linear sRGB components.
- Added samples that produce linear sRGB components above one.
- Asserted exact clipped 8-bit output values and preserved alpha values.
- Kept all tests in the existing `raster_test.go`; no additional test file.
- Recorded the user's Stage 2040 full-suite pass in `DEVELOPMENT_PLAN.md`.

## Validation

The user reported that `go test ./... -count=1 -v -timeout 300s` passed before this stage. Per instruction, it was not rerun for this change. Run locally:

```powershell
go test . -run '^TestParseRasterWideGamutGamutClipping$' -count=1 -v
go test ./... -count=1 -v -timeout 300s
```

CI results are intentionally ignored.
