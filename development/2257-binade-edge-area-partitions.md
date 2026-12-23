# Stage 2257 — Clipped-area conservation across binade-edge partitions

## Goal

Exercise exact clipped-area conservation where float64 spacing changes at powers of two. The fixtures use adjacent representable values rather than decimal approximations, so each partition boundary is exactly representable.

## Regression coverage

Added `TestRasterExactClippedPolygonAreaConservesPartitionsAcrossBinadeEdges` to the existing `raster_test.go`:

- Positive and negative centers at 2^52, 2^53, and 2^100.
- Exercise the large-coordinate interval independently on both X and Y.
- Use successive `math.Nextafter` values to form adjacent-float intervals at binade edges.
- Partition each rectangle into four cells.
- Use a reciprocal orthogonal extent to keep total normalized coverage at one. Derive each cell's expected coverage from per-axis segment fractions, avoiding raw large-coordinate products and ensuring every cell expectation remains within the helper's [0, 1] range.
- Check exact expected area for the whole rectangle and each individual cell.
- Verify area-sum conservation for both input windings.

No new test file was added.

## Status

- [x] Add grouped binade-edge partition regression.
- [x] Keep normalized coverage within the helper's [0, 1] output range.
- [x] Derive cell expectations from normalized axis fractions rather than raw coordinate products.
- [x] Update `DEVELOPMENT_PLAN.md`.
- [x] Commit directly to `main`; ignore CI results.
- [x] User reported the full `go test ./... -count=1 -v -timeout 300s` suite passed after the fraction-based expectation correction.

Implementation progress: 100%; validation passed in the user-reported full suite.
