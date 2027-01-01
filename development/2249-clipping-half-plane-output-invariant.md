# Stage 2249 — Enforce clipping half-plane invariants on emitted vertices

## Reported failure

The repeated extreme-coordinate clipping regression continued to observe an X coordinate one ULP beyond the expected clipping rectangle, despite bounding interpolation to its endpoint interval. This shows endpoint-bounded interpolation alone is insufficient to guarantee the output invariant in all accumulated clipping cases.

## Changes

- After assembling the output polygon, explicitly enforce the active clipping half-plane on every emitted vertex.
- Snap only violating coordinates to the current clipping boundary; preserve all coordinates already satisfying the half-plane.
- Add an extreme-input regression checking the active half-plane invariant.
- Reuse raster.go and raster_test.go; no new test file.

## Status

- [x] Implement output half-plane enforcement.
- [x] Add focused regression coverage.
- [x] Update DEVELOPMENT_PLAN.md.
- [x] Commit directly to main; ignore CI results.
- [ ] Await user-local validation: go test ./... -count=1 -v -timeout 300s.

Implementation progress: 100%; validation pending.
