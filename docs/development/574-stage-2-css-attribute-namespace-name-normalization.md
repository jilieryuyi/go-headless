# Stage 574 — Attribute namespace name normalization

## Goal
Verify namespace-qualified attribute selectors preserve HTML/foreign-content name-case rules when comments and escaped local-name characters are present.

## Scope
- Mixed-case local attribute names in HTML and foreign-content namespaces.
- Escaped local-name punctuation adjacent to namespace separators/comments.
- Ensure case-insensitive handling does not leak across namespace boundaries.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed namespace-qualified attribute matching and existing namespace-sensitive case behavior.
- [x] Archived this plan before implementation.
- [ ] Add and validate mixed-case/escaped local-name cases.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 575.

## Acceptance
- HTML attribute matching retains its defined case behavior.
- Foreign-content attribute names retain case sensitivity.
- Escaped local-name characters and comment boundaries do not corrupt namespace parsing.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
