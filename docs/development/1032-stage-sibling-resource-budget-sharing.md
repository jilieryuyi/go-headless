# Stage 1032 — Sibling resource budgets share the navigation limit

**Status: regression committed; focused/full validation and exact-head CI pending.**

## Finding

The navigation budget can be shared by multiple independently limited child budgets. Existing coverage exercised one child alongside direct parent reservations, but did not explicitly exercise several sibling resource classes reserving concurrently against the same parent. This is an important invariant for concurrent image, stylesheet, and script fetch paths: per-class limits must not multiply the navigation-wide allowance.

## Changes

- [x] Add `TestSiblingChildResourceBudgetsShareTheNavigationLimit` beside the existing ResourceBudget concurrency tests in `page_pipeline_test.go`.
- [x] Exercise three independent child budgets with concurrent reservations against one shared parent budget.
- [x] Assert the aggregate accepted bytes equal the navigation cap, each child remains within its local cap, and child usage reconciles with parent usage.
- [x] Assert all sibling budgets reject further reservations after the shared parent is exhausted.
- [x] Keep the test in the existing pipeline test file; no new test file.
- [ ] Run focused ResourceBudget tests repeatedly and under the race detector.
- [ ] Run `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...`.
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.

## Change record

- Test commit: `514ccfdebdf1a2f37d5fbfeee560e712a4f3ebf8`.
- No production change was made: the audit did not establish a defect in the parent/child reservation lock order or accounting path.

## Next increments

- Continue auditing async/required fetch budget handoff and cancellation boundaries.
- Treat queued CI as pending, not as a passing result.
