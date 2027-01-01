# Stage 315 — Selected disabled options and required-select validity

## Goal

Keep option disabledness distinct from select-control disabledness during required-select validity. An explicitly selected non-empty option remains a selected value even when the option or its optgroup is disabled; a selected empty placeholder option remains value-missing. Both states must propagate consistently through fieldset and form aggregates.

## Plan and progress

- [x] Review `isCSSOptionDisabled`, required-select selectedness, and aggregate validity handling.
- [x] Add colocated tests in `css_validity_container_test.go` for explicitly selected non-empty disabled options and disabled-optgroup options.
- [x] Cover an explicitly selected disabled empty placeholder option as the invalid comparison.
- [x] Assert select, fieldset, and form aggregate states without treating option disabledness as control disabledness.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions results independently; CI does not gate Stage 316.

## Status

PLAN RECORDED; REGRESSION TESTS COMMITTED; VALIDATION PENDING.
