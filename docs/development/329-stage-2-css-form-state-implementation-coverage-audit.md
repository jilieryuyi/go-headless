# Stage 329 — CSS form-state pseudo-class implementation coverage audit

## Goal

Audit the implementation paths for form-state pseudo-classes against colocated regression tests, identify concrete uncovered branches, and record a prioritized follow-up backlog. This is an audit stage: add a focused test only when the source and current tests demonstrate a real coverage gap.

## Plan and progress

- [x] Refresh main, roadmap, CSS implementation, test inventory, and Actions status.
- [x] Inventory constraint-validation, requiredness, disabled-fieldset, readonly, radio-group, select, and aggregate-validity helpers.
- [x] Trace each implementation helper to direct and aggregate regression coverage.
- [x] Identify remaining boundaries and distinguish genuine gaps from runtime-only state that static markup cannot represent.
- [x] No confirmed implementation gap justified a new test in this audit; existing dedicated test modules cover the reviewed static branches.
- [x] Record audit findings and prioritized Stage 330+ work in this document and the roadmap.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions status; CI does not gate subsequent work.

## Audit findings

| Implementation area | Existing regression coverage |
|---|---|
| Disabled Fieldset / first Legend | `css_disabled_state_test.go`, `css_fieldset_test.go`, validity-container tests |
| Constraint-validation candidacy / datalist / readonly | `css_validity_container_test.go`, `css_editability_test.go` |
| Form and Fieldset aggregation / explicit Form Owner | `css_validity_container_test.go`, `css_radio_validity_test.go` |
| Required Checkbox / Radio group semantics | `css_validity_container_test.go`, `css_radio_validity_test.go` |
| Select placeholder / selected disabled options | `css_validity_container_test.go` |
| Number / Range bounds and step mismatch | `css_validity_container_test.go` |
| Readonly / Readwrite / contenteditable | `css_editability_test.go`, `css_validity_container_test.go` |
| Placeholder-shown | `css_placeholder_test.go` |
| Indeterminate / Radio groups | `css_indeterminate_test.go`, `css_radio_validity_test.go` |

### Findings and limitations

- The validity helpers have direct regression coverage for candidate eligibility, requiredness applicability, static invalidity, radio grouping, select placeholder handling, and Form / Fieldset aggregation.
- Pseudo-class families are intentionally distributed across focused module test files; validity-container tests remain colocated in `css_validity_container_test.go`.
- Static markup cannot represent live DOM property mutations such as script-set checkbox indeterminacy, dynamically changed checkedness/value, or user interaction. Tests correctly avoid inferring these runtime-only states from attributes.
- No confirmed uncovered branch with a reliable static expected result was found in this pass; adding a speculative test would reduce audit quality.
- Follow-up priority: cross-family interactions representable in markup, especially required select placeholder behavior under explicit Form Owner and nested Fieldset ownership; then broader selector-list / compound pseudo-class coverage.

## Status

AUDIT COMPLETE; NO SPECULATIVE TESTS ADDED; VALIDATION PENDING.
