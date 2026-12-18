# Stage 333 — CSS form pseudo-class test organization and overlap audit

## Goal

Review the CSS form-state test modules for misplaced tests, duplicated assertions, and gaps between focused module suites. Preserve the repository convention that tests for the same module stay together; avoid moving tests unless the destination module is clearly the canonical home.

## Plan and progress

- [x] Refresh main HEAD, roadmap, validity-container tests, and exact-head Actions status.
- [ ] Inventory CSS test files and classify form-state tests by implementation module.
- [ ] Identify duplicate coverage and tests that belong in a more focused existing module.
- [ ] Make only evidence-based organization changes; keep validity-container aggregation tests together.
- [ ] Add a small test/documentation correction only if the audit identifies a concrete issue.
- [ ] Record audit findings and next-stage priorities in this document and roadmap.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions status; CI does not gate Stage 334.

## Status

AUDIT IN PROGRESS.
