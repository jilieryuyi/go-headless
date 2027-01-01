# Stage 312 — Exact empty-value semantics for select placeholder options

## Goal

Correct required single-select placeholder detection so an explicit option `value` attribute is compared exactly with the empty string. Whitespace-only explicit values are non-empty values and must satisfy requiredness when selected; text-derived option values continue to use whitespace stripping for placeholder detection.

## Plan and progress

- [x] Inspect `isCSSSelectPlaceholderOption` and existing required-select boundary tests.
- [x] Add colocated regression tests in `css_validity_container_test.go` for selected explicit whitespace values and whitespace-only text fallback values.
- [x] Correct explicit-value handling without changing text-fallback behavior.
- [x] Assert select and form/fieldset aggregate validity.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions results independently; CI does not gate Stage 313.

## Status

PLAN RECORDED; IMPLEMENTATION AND REGRESSION TESTS COMMITTED; VALIDATION PENDING.
