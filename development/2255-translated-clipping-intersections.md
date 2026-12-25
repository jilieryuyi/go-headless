# Stage 2255 — Exact boundary intersections under large translations

## Motivation

The clipping helper must pin the clipped coordinate exactly to the requested plane while retaining the correctly rounded interpolation of the other coordinate. Large positive and negative common offsets can expose errors hidden by near-origin fixtures.

## Changes

- Add one grouped regression to the existing `raster_test.go`.
- Exercise offsets of `±2^40` and `±2^50`.
- Exercise both coordinate axes and both half-plane directions.
- Verify exact boundary-coordinate equality, expected interpolated coordinates, and half-plane membership.
- Keep all related clipping regressions in the existing raster test file.

## Status

- [x] Add translated exact-intersection regression.
- [x] Update `DEVELOPMENT_PLAN.md`.
- [x] Commit directly to `main`; ignore CI results.
- [ ] Await user-local validation: `go test ./... -count=1 -v -timeout 300s`.

Implementation progress: 100%; validation pending.
