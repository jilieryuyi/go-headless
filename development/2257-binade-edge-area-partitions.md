# Stage 2257 — Clipped-area conservation across binade-edge partitions

## Goal

Exercise exact clipped-area conservation where float64 spacing changes at powers of two. The fixtures use adjacent representable values rather than decimal approximations, so each partition boundary is exactly representable.

## Regression coverage

Added `TestRasterExactClippedPolygonAreaConservesPartitionsAcrossBinadeEdges` to the existing `raster_test.go`:

- Positive and negative centers at 2^52, 2^53, and 2^100.
- Separate X and Y intervals, using successive `math.Nextafter` values.
- A rectangle split into four cells at the adjacent-float boundaries.
- Exact expected area for the whole rectangle and each individual cell.
- Area-sum conservation for both input windings.

This specifically covers unequal ULP widths across a binade edge and keeps the regression with the existing raster clipping tests.

## Status

- [x] Add grouped binade-edge partition regression.
- [x] Update `DEVELOPMENT_PLAN.md`.
- [x] Commit directly to `main`; ignore CI results.
- [ ] Await user-local validation: `go test ./... -count=1 -v -timeout 300s`.

Implementation progress: 100%; validation pending.
