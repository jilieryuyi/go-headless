# Stage 2342 — Harden explicit non-finite triangle input rejection (2026-12-24)

## Reported regression

The Stage 2341 full-suite run reported that a triangle with vertex 0 X equal to negative infinity was classified as covering the sample.

## Change

- Replace the compact coordinate iteration with explicit checks for NaN, positive infinity, and negative infinity for each of the eight coordinates.
- Keep the existing regression test grouped in `raster_test.go`.
- No new test file.

## Status

- [x] Production guard updated on `main`.
- [ ] Await user-local validation: `go test ./... -count=1 -v -timeout 300s`.
- [x] CI ignored.

Implementation progress: 100%; validation pending.
