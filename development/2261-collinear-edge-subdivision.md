# Stage 2261 — Exact clipped area under collinear edge subdivision

## Goal

Verify that adding distinct vertices along an existing straight polygon edge does not change its exact area.

## Regression coverage

Added `TestRasterExactClippedPolygonAreaIsInvariantToCollinearEdgeSubdivision` to the existing `raster_test.go`:

- Inserts three dyadic interior points at quarter, half, and three-quarter positions on every edge.
- Uses a non-degenerate convex quadrilateral with normalized area strictly between zero and one.
- Checks every cyclic starting vertex and both polygon windings.
- Compares exact float64 result bit patterns with the original polygon.

Unlike duplicate-vertex coverage, this exercises non-zero-length collinear edge segments and the shoelace accumulation over a denser vertex sequence.

No new test file was added.

## Status

- [x] Mark Stage 2260 passed based on user-reported full-suite validation.
- [x] Add grouped collinear-subdivision regression.
- [x] Update `DEVELOPMENT_PLAN.md`.
- [x] Commit directly to `main`; CI is ignored.
- [ ] Await user-local validation: `go test ./... -count=1 -v -timeout 300s`.

Implementation progress: 100%; validation pending.
