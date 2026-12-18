# Stage 324 — Requiredness pseudo-classes versus disabled validation barredness

## Goal

Ensure `:required`/`:optional` reflect the required attribute on supported controls independently from constraint-validation candidacy. Disabled controls and controls barred by a disabled fieldset may still carry requiredness metadata even though they are excluded from `:valid`/`:invalid` evaluation.

## Plan and progress

- [x] Review the separation between required-attribute applicability and constraint-validation candidacy.
- [x] Add colocated tests in `css_validity_container_test.go` for disabled required controls and disabled-fieldset descendants.
- [x] Verify disabled supported controls remain `:required` and not `:optional`.
- [x] Verify disabled controls match neither `:valid` nor `:invalid`.
- [x] Verify non-required disabled controls remain `:optional` where the required attribute applies.
- [x] Verify barred input types remain neither required nor optional regardless of disabled state.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions results independently; CI does not gate Stage 325.

## Status

PLAN RECORDED; REGRESSION TESTS COMMITTED; VALIDATION PENDING.
