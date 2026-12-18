# Stage 307 — Form and fieldset aggregate ownership cross-check

## Goal

Lock down the intentional difference between aggregate validity ownership: a form aggregates controls by their resolved form owner (including external controls and excluding descendants reassigned elsewhere), while a fieldset aggregates its descendant controls regardless of form owner. Exercise the same invalid control through both containers and include radio-group validity so aggregate results cannot accidentally share the wrong ownership predicate.

## Plan and progress

- [x] Inspect aggregate-validity traversal and recent radio/fieldset boundary coverage.
- [x] Add colocated tests in `css_validity_container_test.go` for descendants explicitly reassigned to another form and external controls explicitly assigned to a form.
- [x] Assert each affected fieldset and form independently reports the expected `:valid` / `:invalid` state.
- [x] Include a required radio group whose members are split across a fieldset boundary but share the external form owner.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head CI results independently; CI does not gate Stage 308.

## Status

PLAN RECORDED; REGRESSION TESTS COMMITTED; VALIDATION PENDING.
