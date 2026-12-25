# Stage 321 — Disabled-fieldset checkbox behavior with explicit form owners

## Goal

Cross-check disabled-fieldset barredness against explicit form ownership for required checkboxes. A first-legend checkbox remains a validation candidate and contributes to its explicit form owner rather than its ancestor form; a checkbox outside the first legend remains barred even if its `form` attribute points to another form.

## Plan and progress

- [x] Review explicit form-owner lookup, fieldset descendant aggregation, and disabled-fieldset first-legend exception.
- [x] Add colocated tests in `css_validity_container_test.go` for first-legend checkbox explicitly associated with an external form.
- [x] Verify ancestor form exclusion, explicit owner inclusion, and containing fieldset descendant inclusion.
- [x] Verify an outside-legend checkbox with the same explicit owner is barred and does not invalidate the owner form.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions results independently; CI does not gate Stage 322.

## Status

PLAN RECORDED; REGRESSION TESTS COMMITTED; VALIDATION PENDING.
