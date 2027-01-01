# Stage 2345 — Differential edge-sign testing with deterministic float bit patterns (2026-12-24)

## Goal

Broaden edge-function numerical validation with reproducible finite float64 values spanning the complete exponent range.

## Coverage

- Generate finite IEEE-754 values with deterministic xorshift64* state.
- Exercise 512 independently generated edge/sample combinations.
- Compare edge signs with the exact rational determinant.
- Verify reversing endpoints negates the result.
- Keep the test in the existing `raster_test.go`.

## Status

- [x] Stage 2344 full-suite validation accepted from user feedback.
- [x] Add deterministic differential regression coverage.
- [x] Direct main; CI ignored.
- [ ] Await user-local validation: `go test ./... -count=1 -v -timeout 300s`.

Implementation progress: 100%; validation pending.
