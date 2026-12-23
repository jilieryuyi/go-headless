# Stage 2260 — Exact clipped area with redundant input vertices

## Goal

Verify that the exact polygon-area helper is invariant when a polygon's vertex stream contains redundant zero-length edges.

## Regression coverage

Added `TestRasterExactClippedPolygonAreaIgnoresRedundantInputVertices` to the existing `raster_test.go`:

- Consecutive duplicate copies of every vertex.
- An explicit final vertex repeating the first vertex.
- Both forms combined.
- Every cyclic starting vertex and both polygon windings.
- Bitwise comparison against the unmodified polygon's exact-area result.

The fixture is a non-degenerate convex quadrilateral with normalized coverage strictly between zero and one, avoiding interference from the helper's normalized cap.

No new test file was added.

## Status

- [x] Mark Stage 2259 passed based on user-reported full-suite validation.
- [x] Add grouped redundant-vertex regression.
- [x] Update `DEVELOPMENT_PLAN.md`.
- [x] Commit directly to `main`; CI is ignored.
- [ ] Await user-local validation: `go test ./... -count=1 -v -timeout 300s`.

Implementation progress: 100%; validation pending.
