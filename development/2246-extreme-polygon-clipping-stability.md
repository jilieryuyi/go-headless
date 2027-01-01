# Stage 2246 — Stabilize repeated polygon clipping at extreme scales

## Objective

Keep Sutherland–Hodgman axis clipping stable when finite coordinates approach float64 limits or subnormal magnitudes, including repeated clipping passes.

## Changes

- Clamp the computed crossing parameter to [0,1] before convex interpolation, preventing roundoff-induced extrapolation.
- Add a repeated four-plane clipping regression around coordinates of magnitude 1e308.
- Verify finite vertices, rectangle containment, duplicate suppression, and idempotence.
- Add a subnormal-coordinate crossing regression.
- Reuse raster.go and raster_test.go; no new test file.

## Status

- [x] Implement interpolation guard.
- [x] Add extreme-scale and subnormal clipping regressions.
- [x] Update DEVELOPMENT_PLAN.md.
- [x] Commit directly to main; ignore CI results.
- [x] User confirmed full-suite validation: go test ./... -count=1 -v -timeout 300s passed.

Implementation progress: 100%; validation pending.
