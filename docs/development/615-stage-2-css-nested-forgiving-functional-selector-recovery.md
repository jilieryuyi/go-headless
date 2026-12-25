# Stage 615 — Nested forgiving functional selector recovery

**Status: IMPLEMENTED; VALIDATION PENDING**

## Goal
Lock down nested selector-list recovery when an invalid unforgiving functional pseudo-class appears as one branch inside an outer forgiving `:is()` or `:where()` list.

## Changes
- Added `TestCSSNestedForgivingSelectorListsDiscardInvalidFunctionalBranches` in root `css_test.go`.
- Covered nested malformed `:not()` selector lists and malformed relative selector lists inside `:has()`.
- Verified the invalid nested branch is discarded while a valid sibling branch remains matchable.
- Asserted `:is()` takes the surviving branch's class specificity and `:where()` remains zero-specificity.
- Verified stylesheet parsing and computed-style application for each case.
- No production-code change was made; the stage adds regression coverage around the existing forgiving-list boundary.

## Files
- `css_test.go` — CSS functional selector regression tests remain colocated.

## Validation
- Test commit: `ebf5d07911b95a7479ff382f6c83a0db41063593`.
- Exact-head Go tests/vet and CSS Fuzz status: pending inspection.
- Local Go execution is not available through the GitHub repository interface; no local success is claimed.
- CI failures or queue delays do not block the next development increment.

## Handoff
Continue with another independently scoped CSS selector edge case while exact-head CI runs. Revisit this stage's validation markers when Go and CSS Fuzz results complete.
