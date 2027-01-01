# Stage 2046 — CSS color() percentage equivalence across color spaces

**Date:** 2026-12-23  
**Branch:** `main`  
**Status:** Implemented; awaiting user-local validation.

## Scope

Verify that percentage channel notation and normalized numeric notation produce identical raster colors for every color space currently accepted by the CSS `color()` parser.

## Completed

- Added equivalence cases for sRGB and linear sRGB.
- Added Display P3, Adobe RGB (1998), ProPhoto RGB, and Rec.2020.
- Added XYZ, XYZ-D65, and XYZ-D50 cases.
- Compared alpha in normalized numeric and percentage forms.
- Kept all regression coverage in the existing `raster_test.go`.
- Recorded the user's full-suite pass for Stage 2045 in `DEVELOPMENT_PLAN.md`.

## Validation

No Go tests were executed remotely. Run locally:

```powershell
go test . -run '^TestParseRasterColorFunctionPercentEquivalent$' -count=1 -v
go test ./... -count=1 -v -timeout 300s
```

CI results are intentionally ignored.
