# Stage 2346 — Validate top-left coverage invariance and shared-edge ownership (2026-12-24)

## Goal

Verify that top-left triangle coverage remains stable under cyclic vertex rotation and assigns shared-edge samples exactly once.

## Coverage

- Check inside, outside, and boundary samples for all cyclic rotations of a consistently wound triangle.
- Check multiple samples along the diagonal shared by two adjacent triangles.
- Require exactly one triangle to own each shared-edge sample.
- Keep tests in the existing `raster_test.go`.

## Status

- [x] Stage 2345 full-suite validation accepted from user feedback.
- [x] Add cyclic-order and shared-edge ownership regression tests.
- [x] Direct main; CI ignored.
- [ ] Await user-local validation: `go test ./... -count=1 -v -timeout 300s`.

Implementation progress: 100%; validation pending.
