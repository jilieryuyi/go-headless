# Stage 309 — Fieldset aggregate intrinsic input constraints

## Goal

Verify fieldset aggregate validity includes statically observable intrinsic constraints beyond requiredness: numeric step mismatch, malformed email values, and malformed URL values. Keep a valid comparison fieldset to ensure the aggregate does not over-report invalidity.

## Plan and progress

- [x] Audit existing form aggregate coverage for numeric step, email, and URL constraints.
- [x] Add colocated fieldset aggregate tests in `css_validity_container_test.go` for invalid number/email/URL controls.
- [x] Add valid comparison controls and assert fieldset plus descendant validity states.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head CI results independently; CI does not gate Stage 310.

## Status

PLAN RECORDED; REGRESSION TESTS COMMITTED; VALIDATION PENDING.
