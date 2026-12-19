# Stage 568 — Functional pseudo argument comments

## Goal
Verify comments are consistently removed before parsing CSS functional pseudo-class arguments that use selector lists, nth formulas, or language ranges.

## Scope
- Comments inside `:nth-child(... of ...)` and `:nth-last-child(... of ...)` do not alter formula or selector-list parsing.
- Comments inside `:lang()` do not alter comma-separated language ranges.
- Comment contents containing commas, parentheses, and pseudo-like text are ignored as comment tokens.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Inspected comment removal in nth-argument normalization and language-range parsing.
- [x] Archived this plan before implementation.
- [ ] Add and validate functional-argument comment cases.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 569.

## Acceptance
- Comments do not split nth formulas or `of` selector lists.
- Comments do not create extra `:lang()` ranges.
- Resulting selectors parse and match with expected specificity.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
