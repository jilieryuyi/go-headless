# Stage 318 — Required checkbox independence and aggregate ownership

## Goal

Verify that required checkboxes are validated independently rather than as a shared group (unlike radio buttons), and that checkedness—not the submitted value attribute—determines each checkbox's value-missing state. Confirm form-owner and fieldset-descendant aggregation remain distinct for explicitly associated checkboxes.

## Plan and progress

- [x] Review required checkbox checkedness handling and existing radio-group aggregate tests.
- [x] Add colocated tests in `css_validity_container_test.go` for multiple required checkboxes where one is checked and another is not.
- [x] Verify a checked checkbox with no explicit value is valid and an unchecked checkbox remains invalid even with a non-empty value.
- [x] Verify explicitly form-associated checkbox contributes to its form owner but not an unrelated ancestor form, while still contributing to its containing fieldset.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions results independently; CI does not gate Stage 319.

## Status

PLAN RECORDED; REGRESSION TESTS COMMITTED; VALIDATION PENDING.
