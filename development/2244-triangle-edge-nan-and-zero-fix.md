# Stage 2244 — Fix triangle edge NaN fallback and preserve exact boundary zeros

## Reported failures

- TestRasterTriangleTopLeftCoverageSurvivesExtremeCoordinateScales/very_large: the determinant can become NaN through Inf - Inf, which was not detected by the old overflow fallback.
- TestRasterizeBorderCornerFractionalCoverageCompositesOverBackground: treating every zero determinant as underflow caused exact points on a shared diagonal to be renormalized and lose their exact-zero classification, changing top-left ownership and fractional coverage.

## Changes

- Detect NaN and infinite determinant products and use normalized coordinates for the extreme-scale path.
- Only classify a zero determinant as underflow when the scale is tiny and both products have vanished.
- Preserve exact collinear zeros at ordinary scales.
- Add a focused exact-zero and non-top-left boundary regression to the existing raster_test.go.

## Status

- [x] Update rasterTriangleEdge.
- [x] Add regression coverage in the existing test file.
- [x] Commit directly to main.
- [ ] User-local validation pending: go test ./... -count=1 -v -timeout 300s.

Implementation progress: 100%; validation: pending.
