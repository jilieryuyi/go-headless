# Stage 263 — Aggregate form validity with numeric range constraints

## Goal

Verify that form-level static validity aggregation includes applicable numeric range failures and ignores controls barred from constraint validation.

## Plan and progress

- [x] Inspect `isCSSControlStaticallyInvalid` and `isCSSInputInRange` integration.
- [ ] Assert an enabled out-of-range number control makes its owning form `:invalid`.
- [ ] Assert an in-range number value makes the form `:valid`.
- [ ] Assert a disabled out-of-range control does not make the form invalid.
- [ ] Add tests to `css_validity_container_test.go` alongside other aggregate validity cases.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Status

- Plan recorded; integration tests pending.
