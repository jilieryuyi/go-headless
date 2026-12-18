# Stage 289 — Required/optional applicability and barred-control boundaries

## Goal

Expand regression coverage for the distinction between `:required` / `:optional` applicability and constraint-validation candidacy (`:valid` / `:invalid`). Verify supported input types, fallback types, select/textarea, and disabled/readonly barriers without conflating the selector families.

## Plan and progress

- [x] Audit `isCSSRequiredAttributeApplicable` and `isCSSConstraintValidationCandidate`.
- [x] Review existing tests for readonly, disabled, hidden/button, range/color, and required/optional independence.
- [ ] Add a table-driven applicability matrix for input types, including empty and unknown type fallback.
- [ ] Add textarea/select required/optional and readonly/disabled validity-barrier coverage.
- [ ] Verify form aggregate validity ignores barred controls but includes eligible required controls.
- [ ] Run focused/full CGO-disabled tests, vet, and exact-head cross-platform CI.

## Scope

Static HTML attributes only. This stage does not model runtime form-control state changes.

## Status

- Plan recorded; regression tests pending.
