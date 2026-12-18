# Stage 310 — Form aggregate validity with disabled fieldset descendants

## Goal

Verify form aggregate validity follows effective disabledness from ancestor fieldsets: controls in disabled descendants are barred and do not invalidate the form, while a required control in the first legend remains eligible and can invalidate both its fieldset and owning form.

## Plan and progress

- [x] Review existing form aggregate disabled-control coverage and Stage 306 first-legend tests.
- [x] Add colocated form aggregate tests in `css_validity_container_test.go` for disabled fieldset descendants and first-legend exceptions.
- [x] Assert the disabled-only form is valid and the first-legend-required form is invalid.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head CI results independently; CI does not gate Stage 311.

## Status

PLAN RECORDED; REGRESSION TESTS COMMITTED; VALIDATION PENDING.
