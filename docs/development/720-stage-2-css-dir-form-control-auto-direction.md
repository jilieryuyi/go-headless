# Stage 720 — CSS :dir() form-control auto direction

**Status: IN PROGRESS — plan archived before implementation**

## Context

The directionality resolver already reads the `value` attribute for `input dir=auto` and excludes nested textarea content from an ancestor's first-strong scan. A focused audit shows the root textarea itself is currently excluded from scanning too, even though a textarea with `dir=auto` derives its own directionality from its text value. This stage closes that distinction and expands regression coverage for form-control directionality.

## Scope and acceptance criteria

- [ ] Resolve `textarea dir=auto` from its own text content.
- [ ] Continue excluding nested textarea content from an ancestor `dir=auto` first-strong scan.
- [ ] Resolve `input dir=auto` from its `value` attribute, not surrounding text nodes.
- [ ] Cover first-strong RTL/LTR, neutral-only fallback, inherited direction, and cascade.
- [ ] Keep all CSS tests in root `css_test.go`; production changes require a reproduced defect.
- [ ] Track exact-head Go Test/Vet and bounded CSS fuzz independently; CI failures do not block further work.

## Implementation plan

1. Audit `cssFirstStrongDirection` root-vs-descendant handling for input and textarea.
2. Add colocated tests for input value, textarea text, nested textarea exclusion, and neutral-only fallback.
3. Make the smallest production correction demonstrated by the new tests.
4. Verify matching through `:dir()`, functional composition, and computed style.
5. Update master plan, roadmap, and this stage record with commit and CI outcomes.

## Progress

- [x] Audited existing input value handling and nested textarea exclusion.
- [x] Archived Stage 720 plan before implementation.
- [ ] Add form-control directionality regressions to root `css_test.go`.
- [ ] Correct root textarea auto-direction resolution if confirmed by tests.
- [ ] Record exact-head Go Test/Vet and CSS fuzz outcomes.
