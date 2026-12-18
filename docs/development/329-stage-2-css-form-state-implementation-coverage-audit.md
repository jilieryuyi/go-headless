# Stage 329 — CSS form-state pseudo-class implementation coverage audit

## Goal

Audit the implementation paths for form-state pseudo-classes against colocated regression tests, identify concrete uncovered branches, and record a prioritized follow-up backlog. This is an audit stage: add a focused test only when the source and current tests demonstrate a real coverage gap.

## Plan and progress

- [x] Refresh main, roadmap, CSS implementation, test inventory, and Actions status.
- [x] Inventory constraint-validation, requiredness, disabled-fieldset, readonly, radio-group, select, and aggregate-validity helpers.
- [ ] Trace each implementation helper to direct and aggregate regression coverage.
- [ ] Identify uncovered edge cases with exact helper/test references.
- [ ] Add at least one high-value regression test for a confirmed uncovered boundary, if feasible without speculative expectations.
- [ ] Record audit findings and prioritized Stage 330+ work in this document and the roadmap.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions status; CI does not gate subsequent work.

## Status

AUDIT IN PROGRESS.
