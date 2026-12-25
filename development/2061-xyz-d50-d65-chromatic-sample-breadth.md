# Stage 2061 — CSS XYZ D50/D65 chromatic sample breadth

## Scope

Extend the existing XYZ chromatic adaptation regression with a second, blue-heavy asymmetric sRGB reference color. The new D65 XYZ tuple is paired with a D50 tuple transformed through the implementation's Bradford adaptation path.

## Regression coverage

- D65 XYZ `(0.270373517339, 0.291979673582, 0.790763192976)` must produce opaque sRGB `(51, 153, 230)`.
- D50 XYZ `(0.250342287938, 0.283695964003, 0.596451243362)` must produce the same opaque sRGB result.
- Keep both cases in `TestParseRasterXYZD50D65EquivalentChromaticSample` in `raster_test.go`; do not create another test file.

## Status

- [x] Implementation and grouped regression cases committed on `main`.
- [ ] User-local focused and full-suite validation pending.
- [x] CI results intentionally ignored.
