# Stage 2344 — Sweep exact edge signs across the float exponent range (2026-12-24)

## Goal

Exercise triangle edge determinant classification systematically across the finite float64 exponent range, rather than relying only on selected hand-crafted scales.

## Coverage

- Sweep representative subnormal, normal, and near-maximum finite exponents.
- Compare computed edge signs against the exact rational determinant.
- Verify endpoint reversal produces the exact opposite result.
- Keep the regression test in the existing `raster_test.go`.

## Status

- [x] Stage 2343 full-suite validation accepted from user feedback.
- [x] Add deterministic exponent-sweep regression coverage.
- [x] Direct main; CI ignored.
- [ ] Await user-local validation: `go test ./... -count=1 -v -timeout 300s`.

Implementation progress: 100%; validation pending.
