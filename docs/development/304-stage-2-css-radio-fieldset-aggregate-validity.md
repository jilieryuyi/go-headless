# Stage 304 — Radio-group validity inside fieldset aggregates

## Goal

Verify that a fieldset aggregates the validity of descendant radio controls using the full radio group's validity, while form ownership continues to scope group membership.

## Plan and progress

- [x] Audit form and fieldset aggregate traversal and radio-group missing-value evaluation.
- [x] Add a colocated integration regression where a required radio outside a fieldset makes an optional same-group descendant invalid when the group has no checked member.
- [x] Add the inverse case: a checked same-group radio outside the fieldset satisfies the descendant radio and keeps the fieldset valid.
- [x] Add a separate-form-owner boundary case to ensure a same-name unowned radio does not contaminate a fieldset descendant's group.
- [ ] Run focused/full Go tests and vet when a checked-out Go workspace is available.
- [ ] Record exact-head CI results independently; CI does not block Stage 305.

## Findings

The aggregate implementation correctly asks `isCSSControlStaticallyInvalid` for each descendant candidate, and radio validity is computed from the full group using tree and form-owner identity. The added test in `css_validity_container_test.go` locks down both directions of this cross-boundary interaction. No implementation change was needed.

## Status

AUDIT COMPLETE; INTEGRATION REGRESSION COVERAGE ADDED. Local Go tests/vet were not run because this GitHub-only execution environment has no checked-out Go workspace. CI does not gate Stage 305.
