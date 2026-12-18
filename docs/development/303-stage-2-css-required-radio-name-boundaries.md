# Stage 303 — Required radio groups with missing or empty names

## Goal

Audit required-radio validity against the HTML radio-button-group definition and lock down the non-empty-name boundary with colocated regression tests.

## Plan and progress

- [x] Inspect radio-group membership and required-value-missing evaluation.
- [x] Verify the HTML rule: group members must share a tree and form owner, and both must have the same non-empty `name`.
- [x] Add colocated tests proving required radios without `name` or with `name=""` do not join groups or invalidate their peers.
- [x] Verify the named required group remains invalid when no member is checked, including form aggregation.
- [ ] Run focused/full Go tests and vet when a checked-out Go workspace is available.
- [ ] Record exact-head CI results independently; CI does not block Stage 304.

## Findings

`isCSSRadioGroupMissingValue` already rejects absent and empty names before searching the tree, which matches the HTML Standard's radio-button-group membership conditions. No implementation change was necessary. The regression test in `css_radio_validity_test.go` now protects this boundary and ensures unnamed controls do not accidentally satisfy or contaminate a named required group.

## Status

AUDIT COMPLETE; REGRESSION COVERAGE ADDED. Local Go tests/vet were not run because this GitHub-only execution environment has no checked-out Go workspace. CI does not gate Stage 304.

## Reference

- WHATWG HTML Standard, Radio Button state: https://html.spec.whatwg.org/multipage/input.html#radio-button-state-(type=radio)
