# Stage 331 — Form-state pseudo-class selector-list interaction regression

## Goal

Verify selector-list branches combining form-state pseudo-classes remain independent: a matching branch should select only its own control, while unsupported or barred controls must not leak into another branch.

## Plan and progress

- [x] Review existing compound selector tests and selector-list parser coverage.
- [ ] Add colocated tests in `css_validity_container_test.go` combining required/invalid and optional/valid branches.
- [ ] Verify selector-list matching includes only controls satisfying one complete branch.
- [ ] Verify unsupported requiredness types and disabled controls are excluded from inappropriate branches.
- [ ] Verify Form and Fieldset aggregates remain invalid when any eligible required control is invalid, even if optional controls match the other branch.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions status; CI does not gate Stage 332.

## Status

PLAN RECORDED; IMPLEMENTATION NOT STARTED.
