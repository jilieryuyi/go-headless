# Stage 2042 — Adobe RGB and ProPhoto RGB gamut-clipping regressions

**Date:** 2026-12-23  
**Branch:** `main`  
**Status:** Implemented; awaiting user-local full-suite confirmation.

## Scope

Extend the wide-gamut-to-sRGB clipping coverage to Adobe RGB (1998) and ProPhoto RGB, whose transfer curves and conversion matrices differ from Display P3 and Rec.2020.

## Completed

- Added Adobe RGB mixed-channel cases with negative and above-one linear sRGB outputs.
- Added ProPhoto RGB mixed-channel cases with negative and above-one linear sRGB outputs.
- Asserted exact clipped 8-bit channels and alpha preservation.
- Kept all tests in the existing `raster_test.go`; no additional test file.
- Recorded the user's Stage 2041 full-suite pass in `DEVELOPMENT_PLAN.md`.

## Validation

The user reported that `go test ./... -count=1 -v -timeout 300s` passed before this stage. Per instruction, it was not rerun for this change. Run locally:

```powershell
go test . -run '^TestParseRasterAdobeProPhotoGamutClipping$' -count=1 -v
go test ./... -count=1 -v -timeout 300s
```

CI results are intentionally ignored.
