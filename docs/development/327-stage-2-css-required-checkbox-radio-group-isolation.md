# Stage 327 — Required checkbox and radio group isolation

## Goal

Verify that checkbox checkedness and radio-group checkedness never satisfy each other's requiredness. Matching names do not merge controls of different input types: each required checkbox is independent, while radios share requiredness only within their own radio group.

## Plan and progress

- [x] Review checkbox requiredness and radio-group missing-value implementation.
- [x] Add colocated tests in `css_validity_container_test.go` using identical names across checkbox and radio controls.
- [x] Verify a checked checkbox does not satisfy an unchecked required radio group.
- [x] Verify a checked radio does not satisfy an unchecked required checkbox.
- [x] Verify a checked checkbox satisfies only itself and a checked radio satisfies its own radio group.
- [x] Verify form and fieldset aggregate validity reflects the remaining invalid controls.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions results independently; CI does not gate Stage 328.

## Status

PLAN RECORDED; REGRESSION TESTS COMMITTED; VALIDATION PENDING.
