# Stage 330 — Required select placeholder with explicit owner and nested fieldsets

## Goal

Exercise the boundary where a required single-select's placeholder-label option changes with display size, while explicit Form Owner and nested Fieldset aggregation remain independent.

## Plan and progress

- [x] Review existing required-select placeholder tests and explicit Form Owner aggregate tests.
- [x] Add colocated tests in `css_validity_container_test.go` for required single-selects with `size=2` and nested fieldsets.
- [x] Verify the empty first selected option is a placeholder for a display-size-one required single-select, but not for a size-two select.
- [x] Verify the size-two select with an explicitly selected empty-value option remains valid.
- [x] Verify explicit Form Owner determines Form aggregation while every ancestor Fieldset still aggregates descendant controls.
- [x] Verify control, owner Form, and both nested Fieldset aggregates expose the expected validity.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions status; CI does not gate Stage 331.

## Status

PLAN RECORDED; REGRESSION TESTS COMMITTED; VALIDATION PENDING.
