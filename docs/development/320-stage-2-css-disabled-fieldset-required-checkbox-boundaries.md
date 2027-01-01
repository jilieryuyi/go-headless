# Stage 320 — Disabled fieldset and required-checkbox validity boundaries

## Goal

Verify that required checkbox validity and aggregate propagation respect disabled-fieldset rules. A required checkbox outside the first legend is barred and excluded from form/fieldset aggregate invalidity; a required checkbox inside the first legend remains eligible. Include a nested disabled fieldset boundary to ensure the exception is scoped correctly.

## Plan and progress

- [x] Review disabled-fieldset descendant classification and first-legend exception.
- [x] Add colocated tests in `css_validity_container_test.go` for required unchecked checkboxes inside and outside the first legend.
- [x] Verify barred checkbox matches neither `:valid` nor `:invalid` and does not invalidate its form/fieldset.
- [x] Verify first-legend checkbox remains `:invalid` and propagates to aggregates.
- [x] Cover nested disabled fieldset where an inner first-legend checkbox is still disabled by the outer fieldset.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions results independently; CI does not gate Stage 321.

## Status

PLAN RECORDED; REGRESSION TESTS COMMITTED; VALIDATION PENDING.
