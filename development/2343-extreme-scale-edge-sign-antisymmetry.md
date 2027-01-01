# Stage 2343 — Verify edge-sign antisymmetry at extreme finite scales (2026-12-24)

## Goal

Ensure reversing a finite triangle edge negates its determinant consistently when ordinary float64 arithmetic overflows, underflows, or loses precision.

## Regression coverage

- Opposite large endpoints whose subtraction overflows.
- Subnormal coordinates whose determinant products underflow.
- Large translated near-collinear coordinates.
- Compare against the exact rational determinant and assert exact endpoint-reversal antisymmetry.
- Keep tests in the existing `raster_test.go`.

## Status

- [x] Stage 2342 full-suite validation accepted from user feedback.
- [x] Add grouped extreme-scale edge tests.
- [x] Direct main; CI ignored.
- [ ] Await user-local validation: `go test ./... -count=1 -v -timeout 300s`.

Implementation progress: 100%; validation pending.
