# Stage 322 — Required and optional pseudo-class applicability audit

## Goal

Audit and regression-test `:required` and `:optional` matching across supported form controls, separating attribute applicability from static constraint validity. Cover input types whose required attribute is barred, ordinary text-like controls, checkbox/radio, select, textarea, and non-form elements.

## Plan and progress

- [x] Inspect current required-attribute applicability and existing pseudo-class test coverage.
- [ ] Add colocated tests in `css_validity_container_test.go` for required/optional matching on input types, select, and textarea.
- [ ] Verify barred input types do not acquire requiredness merely from a present required attribute.
- [ ] Verify optional matching is limited to elements supporting the required attribute.
- [ ] Verify required and optional are mutually exclusive for supported controls.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions results independently; CI does not gate Stage 323.

## Status

PLAN RECORDED; IMPLEMENTATION NOT STARTED.
