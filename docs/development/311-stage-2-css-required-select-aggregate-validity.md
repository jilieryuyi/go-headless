# Stage 311 — Required select validity in form and fieldset aggregates

## Goal

Cross-check required single-select placeholder-label handling and default option selection through aggregate validity. A selected first empty-value option must invalidate a required single select; an explicit non-placeholder selection must satisfy it; implicit selection must skip disabled options and use the first enabled option. Multiple selects must retain their distinct selected-option semantics.

## Plan and progress

- [x] Inspect select placeholder detection, disabled option handling, and aggregate validity traversal.
- [x] Add colocated tests in `css_validity_container_test.go` for placeholder-selected and explicitly selected required single-select controls.
- [x] Cover implicit default selection when the first option is disabled directly and through a disabled optgroup.
- [x] Cover required multiple-select selection independently of single-select placeholder rules.
- [x] Assert descendant select and enclosing fieldset/form aggregate states.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions results independently; CI does not gate Stage 312.

## Status

PLAN RECORDED; REGRESSION TESTS COMMITTED; VALIDATION PENDING.
