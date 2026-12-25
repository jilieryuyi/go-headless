# Stage 333 — CSS form pseudo-class test organization and overlap audit

## Goal

Review the CSS form-state test modules for misplaced tests, duplicated assertions, and gaps between focused module suites. Preserve the repository convention that tests for the same module stay together; avoid moving tests unless the destination module is clearly the canonical home.

## Plan and progress

- [x] Refresh main HEAD, roadmap, validity-container tests, and exact-head Actions status.
- [x] Inventory CSS test files and classify form-state tests by implementation module.
- [x] Compare focused form-state suites with broad CSS selector integration tests; no clearly misplaced tests were found.
- [x] Preserve focused module suites and keep Form / Fieldset aggregation tests together in `css_validity_container_test.go`; no file moves were warranted.
- [x] No concrete test organization defect requiring code changes was identified.
- [x] Record audit findings and next-stage priorities in this document and roadmap.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions status; CI does not gate Stage 334.

## Audit findings

- CSS test inventory contains dedicated modules for checked/indeterminate, default, disabled, editability, fieldset, placeholder, radio validity, and aggregate validity.
- `css_validity_container_test.go` contains 71 focused tests for Form / Fieldset aggregation, constraint-validation candidacy, requiredness, numeric constraints, select placeholder behavior, and cross-owner boundaries.
- `css_test.go` is a broad CSS parser/selector integration suite (295 tests); its legacy pseudo-class composition tests exercise general selector integration rather than duplicating the newer detailed validity-container scenarios.
- Dedicated focused test modules remain colocated by behavior. No clearly misplaced tests or safe, high-value deduplication was identified, so no tests were moved.
- Follow-up: extend aggregate validity coverage for Form owners and Fieldset descendants when one control is barred by readonly/disabled/datalist while another eligible control remains invalid; then build a cross-module regression matrix.

## Status

AUDIT COMPLETE; NO FILE MOVES REQUIRED; VALIDATION PENDING.
