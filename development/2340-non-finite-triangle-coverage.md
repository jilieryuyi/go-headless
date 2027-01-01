# Stage 2340 — Reject non-finite triangle coverage coordinates (2026-12-24)

## Goal

Ensure NaN and infinite coordinates cannot be treated as covered by triangle top-left rasterization.

## Regression coverage

- Test NaN, positive infinity, and negative infinity in sample X and Y.
- Test each of the three triangle vertices, both coordinate axes, and all three non-finite values.
- Require non-finite samples to be outside and edge determinants to resolve to NaN.
- Keep the tests in the existing `raster_test.go`.

## Status

- [x] Stage 2339 full-suite validation accepted from user feedback.
- [x] Add grouped non-finite triangle coverage regression.
- [x] Direct main; CI ignored.
- [ ] Await user-local validation: `go test ./... -count=1 -v -timeout 300s`.

Implementation progress: 100%; validation pending.
