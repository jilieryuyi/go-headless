# Stage 306 — Fieldset aggregate validity and barred descendants

## Goal

Audit how fieldset aggregate validity treats descendant controls that are barred from constraint validation by disabled/readonly state, with particular attention to the disabled fieldset first-legend exception and nested fieldsets. Ensure fieldset aggregation reflects each descendant's own validation candidacy rather than treating all required descendants as invalid.

## Plan and progress

- [x] Review existing validity-candidacy and fieldset aggregate regression coverage.
- [x] Add colocated tests in `css_validity_container_test.go` for required controls in the first legend, ordinary disabled descendants, and later legends.
- [x] Cover readonly-capable versus readonly-inapplicable input types; nested disabled-fieldset follow-up remains open.
- [ ] Confirm form and fieldset aggregate results remain consistent with descendant `:valid` / `:invalid` states.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions results independently; CI does not gate Stage 307.

## Status

PLAN RECORDED; REGRESSION TESTS COMMITTED; VALIDATION PENDING.
