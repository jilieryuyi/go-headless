# Stage 1033 — Nested resource-budget ancestor accounting

**Status: regression committed; runtime validation and exact-head CI pending.**

## Finding

ResourceBudget.Reserve supports a parent pointer, so child budgets may be nested. Previous concurrency coverage covered siblings sharing a parent, but did not explicitly assert that a nested reservation is reflected at every ancestor or that rejection at an intermediate/outer limit leaves all descendant usage unchanged.

## Changes

- [x] Add TestNestedChildResourceBudgetsAccountForEveryAncestor beside the existing ResourceBudget tests in page_pipeline_test.go.
- [x] Verify a successful reservation updates nested, intermediate, and navigation budgets.
- [x] Verify intermediate-budget rejection leaves all usage counters unchanged.
- [x] Verify navigation-budget rejection leaves nested and intermediate counters unchanged.
- [x] Reuse the existing test file; no new test file.
- [ ] Run focused ResourceBudget tests repeatedly and under the race detector.
- [ ] Run CGO_ENABLED=0 go test ./... and CGO_ENABLED=0 go vet ./....
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.

## Change record

- Test commit: 2928da5ff4b75b523d283f6d547c1d52fe219003.
- No production change was made: the reservation chain's existing parent-first accounting correctly rejects without publishing child usage; this stage adds regression protection.

## Next increments

- Continue auditing fetcher budget enforcement and custom ResourceFetcher contract boundaries.
- Recheck queued Actions runs; queued jobs are not validation results.
