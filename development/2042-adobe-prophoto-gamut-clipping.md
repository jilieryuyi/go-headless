# Stage 2042 — Adobe RGB and ProPhoto RGB gamut-clipping regressions

**Date:** 2026-12-23  
**Branch:** `main`  
**Status:** Implemented; user-local validation pending after a reported test failure.

## Scope

Extend the wide-gamut-to-sRGB clipping coverage to Adobe RGB (1998) and ProPhoto RGB, whose transfer curves and conversion matrices differ from Display P3 and Rec.2020.

## Completed

- Added Adobe RGB mixed-channel cases with negative and above-one linear sRGB outputs.
- Added ProPhoto RGB mixed-channel cases with negative and above-one linear sRGB outputs.
- Asserted exact clipped 8-bit channels and alpha preservation.
- Kept all tests in the existing `raster_test.go`; no additional test file.
- Recorded the user's Stage 2041 full-suite pass in `DEVELOPMENT_PLAN.md`.

## Validation

A user-reported full-suite run found that the ProPhoto upper-red/blue test expected blue=0, while the implementation returned blue=255. The test expectation was corrected on main in commit `19e02d7`. The corrected focused test and full suite still require user-local confirmation:

```powershell
go test . -run '^TestParseRasterAdobeProPhotoGamutClipping$' -count=1 -v
go test ./... -count=1 -v -timeout 300s
```

CI results are intentionally ignored.
