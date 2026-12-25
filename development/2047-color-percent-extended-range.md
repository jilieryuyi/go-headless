# Stage 2047 — CSS color() extended-range percentage equivalence

**Date:** 2026-12-23  
**Branch:** `main`  
**Status:** Fix implemented; awaiting fresh user-local validation.

## Scope

Extend percentage-versus-number equivalence coverage beyond the nominal 0–1 channel range for all color spaces supported by the CSS `color()` parser.

## Completed

- Added negative and above-one channel equivalence cases.
- Added negative and above-one alpha equivalence cases, verifying identical alpha clamping.
- Covered sRGB, linear sRGB, Display P3, Adobe RGB (1998), ProPhoto RGB, Rec.2020, XYZ, XYZ-D65, and XYZ-D50.
- Kept the regression in the existing `raster_test.go`; no new test file.
- No production change was necessary; this stage strengthens conformance coverage around extended-range inputs.

## Validation

The subsequent user-reported full-suite run exposed 18 failures because extended-range XYZ channels and out-of-range alpha were rejected. The parser fix is now committed; a fresh user-local full-suite run is required to validate the corrected behavior. CI results are intentionally ignored.
