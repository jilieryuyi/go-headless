# Stage 305 — Explicit form-owner radio groups in fieldset aggregates

## Goal

Verify that fieldset validity aggregation evaluates descendant radios against their actual radio-group owner when the descendant uses an explicit `form` attribute. The group must include same-tree radios associated with that form even when they are outside the fieldset, while radios owned by another form or by no form must remain isolated.

## Plan and progress

- [x] Inspect `cssRadioFormOwner`, radio-group validity, and fieldset/form aggregate traversal.
- [x] Add colocated integration tests in `css_validity_container_test.go` for an explicitly associated descendant and an external required peer.
- [x] Cover both unsatisfied and externally satisfied group states.
- [x] Cover a same-name radio owned by another form and an unowned radio as isolation controls.
- [ ] Run focused and full Go tests plus `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions results independently; CI does not gate Stage 306.

## Audit findings

The current implementation resolves explicit form ownership by locating the first matching ID in the tree root, then computes radio-group membership from tree-root, name, and form-owner identity. Fieldset aggregation evaluates descendant controls through the static validity helper. Stage 304 covers ancestor-form ownership; this stage adds the complementary explicit-owner integration boundary.

## Status

PLAN RECORDED; REGRESSION TESTS COMMITTED; VALIDATION PENDING.

