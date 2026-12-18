# Stage 313 — Explicit form ownership for select aggregate validity

## Goal

Extend form-versus-fieldset aggregate ownership coverage from input controls to select controls. A required select explicitly associated with a remote form must contribute to that form's aggregate even when outside it; when the same select is inside a different fieldset, it must also contribute to that fieldset's descendant aggregate.

## Plan and progress

- [x] Review shared form-owner aggregation and required-select validity coverage.
- [x] Add colocated regression tests in `css_validity_container_test.go` for an explicitly associated required select inside a fieldset but outside its owning form.
- [x] Assert the ancestor form remains valid, the explicit owner form is invalid, and the containing fieldset is invalid.
- [x] Add an external explicitly associated required select outside the fieldset to verify it affects the form but not the fieldset.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions results independently; CI does not gate Stage 314.

## Status

PLAN RECORDED; REGRESSION TESTS COMMITTED; VALIDATION PENDING.
