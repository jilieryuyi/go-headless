# Stage 265 — Numeric input step-mismatch validity

## Goal

Extend static constraint validation to include HTML numeric `step` mismatch for number/range controls, so the same state is reflected by control, form, and fieldset `:valid` / `:invalid` matching.

## Plan and progress

- [x] Audit `isCSSInputInRange` and `isCSSControlStaticallyInvalid`; range constraints are modeled but `step` is not.
- [ ] Implement exact decimal step-mismatch evaluation for number/range controls.
- [ ] Apply default step, `step=any`, invalid-step fallback, and step-base precedence (`min`, `value`, zero).
- [ ] Add colocated control/form/fieldset regression tests in `css_validity_container_test.go`.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Status

- Plan recorded; implementation pending.
