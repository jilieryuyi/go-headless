# Stage 291 — Enabled/disabled pseudo-class applicability boundaries

## Goal

Verify `:enabled` and `:disabled` applicability only on disable-capable elements and distinguish an element's own disabled state from inherited disabledness.

## Plan and progress

- [x] Audit the `:enabled` / `:disabled` matcher and disabled-fieldset/select helpers.
- [x] Review existing option/optgroup and fieldset regression coverage.
- [ ] Add a positive/negative applicability matrix for form-associated disable-capable elements versus ordinary elements.
- [ ] Verify direct disabled attributes and disabled fieldset inheritance, including first-legend exception.
- [ ] Verify option inherits disabledness from disabled optgroup, but not merely from disabled select.
- [ ] Verify optgroup state is not incorrectly inherited from its containing select.
- [ ] Fix implementation only where regressions demonstrate incorrect state propagation.
- [ ] Run focused/full CGO-disabled tests, vet, and exact-head CI; record platform results.

## Scope

Static markup matching only. Runtime form-control state changes are out of scope.

## Status

- Plan recorded; regression tests pending.
