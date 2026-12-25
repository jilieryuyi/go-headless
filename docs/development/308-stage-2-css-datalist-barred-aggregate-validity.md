# Stage 308 — Datalist-barred controls in aggregate validity

## Goal

Verify that controls inside a datalist are barred from constraint validation and therefore do not make an enclosing fieldset or owning form invalid. Keep the distinction between the control's unsupported validity pseudo-class applicability and the aggregate container's validity result explicit.

## Plan and progress

- [x] Inspect the datalist exclusion in constraint-validation candidacy and aggregate traversal.
- [x] Add colocated tests in `css_validity_container_test.go` for required empty controls inside datalist descendants of a fieldset and a form.
- [x] Assert barred controls match neither `:valid` nor `:invalid`, and do not invalidate their containers.
- [x] Include a separate invalid eligible control to prove aggregate validity still detects real invalid descendants.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head CI results independently; CI does not gate Stage 309.

## Status

PLAN RECORDED; REGRESSION TESTS COMMITTED; VALIDATION PENDING.
