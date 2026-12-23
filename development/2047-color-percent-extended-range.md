# Stage 2047 — CSS color() extended-range percentage equivalence

**Date:** 2026-12-23  
**Branch:** `main`  
**Status:** Implemented; awaiting user-local validation.

## Scope

Extend percentage-versus-number equivalence coverage beyond the nominal 0–1 channel range for all color spaces supported by the CSS `color()` parser.

## Completed

- Added negative and above-one channel equivalence cases.
- Added negative and above-one alpha equivalence cases, verifying identical alpha clamping.
- Covered sRGB, linear sRGB, Display P3, Adobe RGB (1998), ProPhoto RGB, Rec.2020, XYZ, XYZ-D65, and XYZ-D50.
- Kept the regression in the existing `raster_test.go`; no new test file.
- No production change was necessary; this stage strengthens conformance coverage around extended-range inputs.

## Validation

The user reported the full suite passed before this stage. The new focused regression has not yet been run locally. Please run:

```powershell
go test . -run '^TestParseRasterColorFunctionPercentExtendedRangeEquivalent$' -count=1 -v
```

After focused validation, the already-passed full-suite result may be retained as the baseline; do not rerun it unless a regression requires it. CI results are intentionally ignored.
