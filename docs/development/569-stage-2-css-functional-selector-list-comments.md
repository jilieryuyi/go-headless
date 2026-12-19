# Stage 569 — Functional selector-list comments

## Goal
Verify comments are ignored as CSS tokens around selector-list separators and inside nested functional pseudo-class arguments.

## Scope
- Comments around commas in `:is()`, `:where()`, and `:not()` selector lists.
- Comments containing commas, parentheses, or pseudo-like text do not create or remove selector branches.
- Nested functional pseudo-classes retain their selector matching and specificity semantics.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed selector-list parsing and comment handling for `:is()`, `:where()`, and `:not()`.
- [x] Archived this plan before implementation.
- [ ] Add and validate selector-list comment cases.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 570.

## Acceptance
- Comments do not alter selector-list branch count or comma splitting.
- Nested pseudo-class parsing remains valid.
- Matching and specificity are unchanged by comment insertion.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
