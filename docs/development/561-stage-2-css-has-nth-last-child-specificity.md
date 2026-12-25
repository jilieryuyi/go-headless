# Stage 561 — `:nth-last-child()` specificity with nested `:has()`

## Goal
Complete the adjacent nth-child specificity coverage by checking the reverse sibling index variant and nested selector-list arguments.

## Scope
- Nested `:has()` inside `:nth-last-child(... of ...)`.
- Maximum specificity through nested `:is()` within the `of` selector list.
- Zero specificity from nested `:where()`.
- Verify nth-last-child contributes one class-level component, independently of its `of` selector.
- Keep CSS tests colocated in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed Stages 559–560 and the current nth-child specificity implementation.
- [x] Archived this plan before implementation.
- [ ] Add and validate regression cases.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 562.

## Acceptance
- Nested `:has()` specificity inside nth-last-child `of` selectors is included.
- Nested `:is()` contributes its maximum argument specificity.
- Nested `:where()` contributes zero.
- nth-last-child adds exactly one class-level contribution.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
