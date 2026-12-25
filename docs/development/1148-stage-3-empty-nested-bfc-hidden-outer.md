# Stage 1148 — Empty nested BFC margins inside visibility-hidden BFC

**Status: GROUPED REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

## Scope

Verify that an empty nested BFC remains a zero-height formatting boundary inside a visibility-hidden outer BFC, and that its own margins collapse with adjacent in-flow BFC sibling margins without escaping the outer formatting context.

## Changes

- Add one regression to the existing `layout_test.go`.
- Cover a preceding BFC, an empty nested BFC with mixed-sign margins, and a following BFC.
- Assert the independent adjoining sibling gaps (30px and 15px).
- Assert the empty nested BFC remains zero-height and the outer BFC content height is 65px.
- No production layout changes and no new test source file.

## Verification

- [ ] Run the focused Stage 1148 regression with a 10-second timeout.
- [ ] Run focused hidden-BFC and nested-BFC margin tests with a 10-second timeout.
- [ ] Run broader layout tests and record actual results.
- [ ] Continue development regardless of CI status.
