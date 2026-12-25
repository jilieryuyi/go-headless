# Stage 328 — Compound form-state pseudo-class selector regression

## Goal

Verify that multiple form-state pseudo-classes compose correctly in a single selector, including requiredness, optionality, disabledness, and validity. Ensure compound selectors preserve each pseudo-class's independent applicability rules.

## Plan and progress

- [x] Review current tests for individual form-state pseudo-classes and identify missing compound-selector coverage.
- [x] Add colocated tests in `css_validity_container_test.go` for `:required:invalid`, `:disabled:required`, and `:optional:valid`.
- [x] Verify compound selectors match the expected controls and reject inverse combinations.
- [x] Verify unsupported requiredness controls do not match compound selectors merely because the attribute is present.
- [x] Verify form and fieldset aggregate states remain consistent with the compound control matches.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions results independently; CI does not gate Stage 329.

## Status

PLAN RECORDED; REGRESSION TESTS COMMITTED; VALIDATION PENDING.
