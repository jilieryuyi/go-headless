# Stage 2089 — RGB transfer-curve primary-axis monotonicity

Date: 2026-12-23  
Branch: `main`  
Module: Raster CSS Color 4 conversion  
Status: Regression coverage committed; user-local verification pending.

## Goal

Extend low-end transfer-curve regression coverage beyond neutral inputs. Verify that red, green, and blue primary-axis samples remain monotonic and do not jump by more than one output byte around the relevant transition or low-end reference interval.

## Changes

- Added `TestParseRasterRGBTransferCurvePrimaryMonotonicity` to the existing `raster_test.go`.
- Cover sRGB, linear sRGB, Display P3, A98 RGB, ProPhoto RGB, and Rec. 2020.
- Exercise all three independent primary axes for each color space.
- Probe immediately below, at, and above the piecewise transfer breakpoints; use a nearby low-end interval for the smooth A98 power curve.
- Assert the corresponding output primary channel is monotonic, has no greater-than-one-byte jump, and retains opaque alpha.
- No production implementation changes and no new test file.

## Validation

Awaiting user-local execution:

```powershell
git pull --ff-only origin main
go test . -run '^TestParseRasterRGBTransferCurvePrimaryMonotonicity$' -count=1 -v
go test ./... -count=1 -v -timeout 300s
```

CI is intentionally ignored.
