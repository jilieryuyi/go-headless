# Stage 337 — Cross-family form-state pseudo-class regression matrix

## Goal

Add a compact integration matrix proving that requiredness, checkedness, readonly/disabled applicability, numeric range validity, and aggregate validity remain independent when composed in selectors and evaluated together across Form and Fieldset owners.

## Plan and progress

- [x] Refresh main HEAD, roadmap, validity-container tests, and exact-head Actions status.
- [x] Review current focused coverage for checkedness, range, requiredness, and compound selector composition.
- [x] Add one colocated cross-family matrix test in `css_validity_container_test.go`.
- [x] Verify valid and invalid controls retain their independent pseudo-class states in selector lists.
- [x] Verify Form / Fieldset aggregates reflect eligible invalid controls while ignoring disabled and readonly-barred controls.
- [ ] Update this stage record and roadmap with concrete coverage.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions status; CI does not gate Stage 338.

## Status

PLAN RECORDED; REGRESSION TEST COMMITTED; VALIDATION PENDING.
