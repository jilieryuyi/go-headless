# Stage 2066 — CSS XYZ neutral grayscale ramp

## Scope

Verify the neutral XYZ axis across a useful range of encoded sRGB output levels and all supported XYZ whitepoint forms.

## Regression coverage

- Five gray levels: 32, 64, 128, 188, and 225.
- Each level is represented as D65 XYZ, the `xyz` alias, and Bradford-adapted D50 XYZ.
- Every result must preserve equal red, green, and blue bytes and match the expected gray level.
- Tests remain grouped in `raster_test.go`.

## Status

- [x] Implementation and regression committed on `main`.
- [ ] User-local focused and full-suite validation pending.
- [x] CI results intentionally ignored.
