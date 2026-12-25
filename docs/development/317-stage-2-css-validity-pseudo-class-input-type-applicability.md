# Stage 317 — Validity pseudo-class applicability by input type

## Goal

Audit the boundary between form controls and constraint-validation candidates. Verify that unsupported input types fall back to text-like requiredness, barred input types match neither `:valid` nor `:invalid`, and input types for which `required` is inapplicable remain valid without being incorrectly marked invalid. Readonly must only bar types to which readonly applies.

## Plan and progress

- [x] Inspect `:valid`/`:invalid` dispatch, form-control classification, candidate filtering, and required applicability.
- [x] Add colocated regression tests in `css_validity_container_test.go` for unknown input type fallback and barred hidden/button/submit/reset/image types.
- [x] Cover range/color required-inapplicability and readonly checkbox behavior.
- [x] Assert barred controls match neither validity pseudo-class while candidate controls and aggregate form/fieldset states remain consistent.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions results independently; CI does not gate Stage 318.

## Status

PLAN RECORDED; IMPLEMENTATION AND REGRESSION TESTS COMMITTED; VALIDATION PENDING.
