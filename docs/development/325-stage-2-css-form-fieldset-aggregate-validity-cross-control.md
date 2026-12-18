# Stage 325 — Form and fieldset aggregate validity cross-control regression

## Goal

Exercise aggregate validity when multiple control kinds coexist and ownership differs. Form aggregation follows form ownership, while fieldset aggregation follows eligible descendant controls. A barred control must not poison either aggregate; one invalid eligible control makes its owning form and containing fieldset invalid.

## Plan and progress

- [x] Review existing aggregate tests for checkbox, radio, select, textarea, explicit form owner, and datalist barredness.
- [x] Add colocated cross-control aggregate test in `css_validity_container_test.go`.
- [x] Verify a form with mixed valid checkbox/radio/select/textarea controls is valid.
- [x] Verify an invalid explicit-owner checkbox invalidates its owner form without invalidating the unrelated ancestor form.
- [x] Verify explicit form ownership does not remove a control from its ancestor fieldset's descendant aggregation.
- [x] Verify controls barred by datalist or disabled fieldset do not invalidate the form or fieldset.
- [x] Verify unrelated forms and fieldsets remain unaffected.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions results independently; CI does not gate Stage 326.

## Status

PLAN RECORDED; REGRESSION TESTS COMMITTED; VALIDATION PENDING.
