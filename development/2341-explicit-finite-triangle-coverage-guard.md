# Stage 2341 — Explicitly reject non-finite triangle coverage inputs (2026-12-24)

## Goal

Make the triangle coverage entry point reject non-finite geometry and sample coordinates before top-left edge ownership is evaluated.

## Changes

- Add a finite-value guard for all six vertex coordinates and both sample coordinates.
- Return `false` for NaN, positive infinity, or negative infinity.
- Retain the grouped regression cases in `raster_test.go`.

## Status

- [x] Stage 2340 full-suite validation accepted from user feedback.
- [x] Implement explicit finite-coordinate guard.
- [x] Direct main; CI ignored.
- [ ] Await user-local validation: `go test ./... -count=1 -v -timeout 300s`.

Implementation progress: 100%; validation pending.
