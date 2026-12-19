# Stage 579 — Invalid attribute branches in `:has()`

## Goal
Verify malformed attribute-selector branches are discarded by `:has()` forgiving relative-selector list parsing without suppressing valid sibling branches.

## Scope
- Invalid attribute branch plus valid relative sibling.
- All-invalid `:has()` relative lists are rejected.
- Following CSS rules remain parseable after invalid `:has()` selectors.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed attribute-selector failure handling inside `parseCSSRelativeSelectorList`.
- [x] Archived this plan before implementation.
- [ ] Add and validate invalid-branch recovery cases.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 580.

## Acceptance
- A malformed attribute branch does not suppress a valid sibling relative branch.
- All-invalid `:has()` is rejected.
- Later valid stylesheet rules remain available.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
