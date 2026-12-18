# Stage 332 — Required, readonly, disabled, and validity state cross-family regression

## Goal

Verify the independence of requiredness pseudo-classes from constraint-validation candidacy across readonly and disabled controls, including input types where readonly does not apply.

## Plan and progress

- [x] Review prior readonly applicability and requiredness-versus-barredness regression stages.
- [ ] Add colocated cross-family tests in `css_validity_container_test.go`.
- [ ] Verify readonly text and textarea controls remain required but are barred from `:valid` and `:invalid`.
- [ ] Verify readonly checkbox/radio controls do not become readonly validation barriers when readonly is inapplicable.
- [ ] Verify disabled controls remain required/optional according to the attribute while matching neither validity pseudo-class.
- [ ] Verify aggregate Form and Fieldset validity ignores barred controls but still reflects eligible invalid controls.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions status; CI does not gate Stage 333.

## Status

PLAN RECORDED; IMPLEMENTATION NOT STARTED.
