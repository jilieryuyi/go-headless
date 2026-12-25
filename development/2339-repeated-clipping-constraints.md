# Stage 2339 — Verify repeated clipping constraints are idempotent (2026-12-24)

## Goal

Ensure that repeating an already-applied axis-aligned clipping plane does not alter exact normalized polygon coverage.

## Regression coverage

- Add `TestRasterExactClippedPolygonAreaIsInvariantToRepeatedConstraints` to the existing `raster_test.go`.
- Repeat all four viewport-style half-plane constraints and compare the exact float64 bit pattern with the single-application result.
- Cover all 24 plane permutations, every cyclic triangle start, and both windings.
- Keep the test grouped in the raster module; do not add a new test file.

## Status

- [x] Stage 2338 full-suite validation accepted from the user's report.
- [x] Add the repeated-constraint idempotence regression.
- [x] Directly target `main`; CI ignored.
- [ ] Await user-local validation: `go test ./... -count=1 -v -timeout 300s`.

Implementation progress: 100%; validation pending.
