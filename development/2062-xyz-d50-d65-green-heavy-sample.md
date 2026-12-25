# Stage 2062 — CSS XYZ D50/D65 green-heavy chromatic sample

## Scope

Add a third non-neutral XYZ reference pair to broaden D50-to-D65 chromatic-adaptation regression coverage beyond the existing red- and blue-heavy samples.

## Regression coverage

- D65 XYZ `(0.29938223, 0.46049965, 0.09318669)` must produce opaque sRGB `(128, 200, 40)`.
- D50 XYZ `(0.31962133, 0.46337370, 0.07423038)` must produce the same opaque sRGB result after Bradford adaptation.
- Keep both cases in `TestParseRasterXYZD50D65EquivalentChromaticSample` in `raster_test.go`; do not create another test file.

## Status

- [x] Implementation and grouped regression cases committed on `main`.
- [ ] User-local focused and full-suite validation pending.
- [x] CI results intentionally ignored.
