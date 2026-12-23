# Stage 2063 — CSS XYZ D50/D65 percentage chromatic samples and alpha

## Scope

Verify that CSS percentage channel syntax is normalized correctly for XYZ colors in both D65 and D50 reference-white forms, including percentage alpha conversion.

## Regression coverage

- D65 percentage XYZ sample representing sRGB (204, 51, 102), with 50% alpha, must produce RGBA (204, 51, 102, 128).
- Equivalent D50 percentage XYZ sample must produce the same RGBA result after Bradford adaptation.
- Keep the test in the existing `raster_test.go`; do not add a test file.

## Status

- [x] Implementation and regression committed on `main`.
- [ ] User-local focused and full-suite validation pending.
- [x] CI results intentionally ignored.
