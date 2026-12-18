# Stage 314 — Datalist-barred select and textarea aggregate validity

## Goal

Extend datalist constraint-validation exclusion coverage beyond input elements. Required select and textarea descendants inside a datalist must be barred from constraint validation, match neither `:valid` nor `:invalid`, and must not invalidate enclosing fieldset or form aggregates.

## Plan and progress

- [x] Inspect shared datalist exclusion in `isCSSConstraintValidationCandidate` and aggregate traversal.
- [x] Add colocated tests in `css_validity_container_test.go` for required select and textarea descendants inside datalist elements.
- [x] Assert barred descendants match neither validity pseudo-class.
- [x] Assert forms and fieldsets containing only barred select/textarea descendants remain valid.
- [x] Include eligible invalid select/textarea controls outside datalist as positive aggregate-invalid controls.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions results independently; CI does not gate Stage 315.

## Status

PLAN RECORDED; REGRESSION TESTS COMMITTED; VALIDATION PENDING.
