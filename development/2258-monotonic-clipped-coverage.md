# Stage 2258 — Monotonic clipped coverage under added constraints

## Goal

Verify the geometric monotonicity invariant of axis-aligned clipping: adding another half-plane constraint can preserve or reduce the covered area, but must never increase it.

## Regression coverage

Added `TestRasterExactClippedPolygonAreaIsMonotonicAsConstraintsTighten` to the existing `raster_test.go`:

- A finite triangle with normalized coverage below the helper's cap.
- All 24 permutations of four axis-aligned clipping planes.
- Every prefix of each plane ordering, so each newly added constraint is checked independently.
- Both input windings and every cyclic starting vertex.
- Exact monotonic comparison of the helper's normalized coverage values.

No new test file was added.

## Status

- [x] Mark Stage 2257 passed based on user-reported full-suite validation.
- [x] Add grouped monotonicity regression.
- [x] Update `DEVELOPMENT_PLAN.md`.
- [x] Commit directly to `main`; CI is ignored.
- [x] User reported the full `go test ./... -count=1 -v -timeout 300s` suite passed.

Implementation progress: 100%; validation passed in the user-reported full suite.
