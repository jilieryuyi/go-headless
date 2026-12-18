# Stage 323 — Read-only and read-write pseudo-class applicability regression

## Goal

Exercise the distinct applicability rules for `:read-only` and `:read-write`: editable text-entry controls, readonly-capable input types, input types where readonly is inapplicable, disabled controls, textarea, and contenteditable inheritance.

## Plan and progress

- [x] Inspect current readonly applicability and text-entry classification helpers.
- [ ] Add colocated tests in `css_validity_container_test.go` for supported and unsupported input types.
- [ ] Verify readonly/disabled text controls match `:read-only` but not `:read-write`.
- [ ] Verify checkbox/radio/range/color/file and other readonly-inapplicable inputs are not treated as read-write merely because readonly is absent.
- [ ] Verify textarea and contenteditable inheritance, including explicit contenteditable=false.
- [ ] Verify disabled-fieldset controls do not match `:read-write`.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions results independently; CI does not gate Stage 324.

## Status

PLAN RECORDED; IMPLEMENTATION NOT STARTED.
