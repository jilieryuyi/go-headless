# Stage 332 — Required, readonly, disabled, and validity state cross-family regression

## Goal

Verify the independence of requiredness pseudo-classes from constraint-validation candidacy across readonly and disabled controls, including input types where readonly does not apply.

## Plan and progress

- [x] Review prior readonly applicability and requiredness-versus-barredness regression stages.
- [x] Add colocated cross-family tests in `css_validity_container_test.go`.
- [x] Verify readonly text and textarea controls remain required but are barred from `:valid` and `:invalid`.
- [x] Verify readonly checkbox controls do not become readonly validation barriers when readonly is inapplicable.
- [x] Verify disabled controls remain required/optional according to the attribute while matching neither validity pseudo-class.
- [x] Verify aggregate Form and Fieldset validity ignores barred controls but still reflects eligible invalid controls.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions status; CI does not gate Stage 333.

## Status

PLAN RECORDED; REGRESSION TESTS COMMITTED; VALIDATION PENDING.
