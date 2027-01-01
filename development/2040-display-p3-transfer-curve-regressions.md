# Stage 2040 — Display P3 transfer-curve and matrix reference regressions

**Date:** 2026-12-23  
**Branch:** `main`  
**Status:** Implemented; awaiting user-local full-suite confirmation.

## Scope

Strengthen CSS `color(display-p3 ...)` raster conversion coverage with non-neutral reference samples and boundary checks for its sRGB transfer curve.

## Completed

- Added reference samples for red, green, and blue primaries at representative encoded levels.
- Added a mixed-channel reference sample with 50% alpha.
- Added below/at/above samples around the sRGB encoded transfer breakpoint (0.04045).
- Asserted monotonic output and no greater-than-one-byte jump across adjacent boundary samples.
- Kept all coverage in the existing `raster_test.go`; no new test file.
- Recorded the user's Stage 2039 full-suite pass in `DEVELOPMENT_PLAN.md`.

## Validation

The user reported that `go test ./... -count=1 -v -timeout 300s` passed before this stage. Per instruction, it was not rerun for this change. Run locally:

```powershell
go test . -run '^TestParseRasterDisplayP3(ReferenceSamples|TransferCurveBoundary)$' -count=1 -v
go test ./... -count=1 -v -timeout 300s
```

CI results are intentionally ignored.
