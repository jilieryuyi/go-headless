# Stage 336 — Numeric constraint validity across Form Owner and Fieldset boundaries

## Goal

Verify numeric step-mismatch validity participates in the same ownership rules as other constraint failures: explicit Form Owner controls Form aggregation, ancestor Fieldsets aggregate eligible descendants, and disabled numeric controls are barred from validity aggregation.

## Plan and progress

- [x] Review numeric step-mismatch, numeric aggregate, disabled range, and explicit-owner regression coverage.
- [x] Add colocated tests in `css_validity_container_test.go` for numeric step mismatch with explicit Form Owner and ancestor Fieldset.
- [x] Verify a step-mismatched number invalidates its explicit Form owner but not the ancestor Form.
- [x] Verify the ancestor Fieldset still aggregates the explicitly owned invalid number.
- [x] Verify a disabled step-mismatched number does not independently invalidate its Form or Fieldset.
- [x] Verify a step-aligned control remains valid and does not affect aggregate validity.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions status; CI does not gate Stage 337.

## Status

PLAN RECORDED; REGRESSION TESTS COMMITTED; VALIDATION PENDING.
