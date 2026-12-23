# Stage 2256 — Exact clipped area across translated binades

## Goal

Verify that exact rational clipped-polygon area remains invariant when geometry and clipping planes are translated across widely separated float64 magnitudes, including the range around 2^52 where representable spacing reaches one unit.

## Regression coverage

Added `TestRasterExactClippedPolygonAreaIsTranslationInvariantAcrossBinades` to the existing `raster_test.go`:

- Positive and negative offsets at 2^40, 2^48, 2^50, and 2^52.
- Integer-representable rectangle geometry and clipping boundaries.
- All 24 permutations of the four clipping planes.
- Both input windings and every cyclic starting vertex.
- Exact expected clipped area of 16.

No new test file was added.

## Status

- [x] Add grouped binade-translation regression.
- [x] Update `DEVELOPMENT_PLAN.md`.
- [x] Commit directly to `main`; ignore CI results.
- [ ] Await user-local validation: `go test ./... -count=1 -v -timeout 300s`.

Implementation progress: 100%; validation pending.
