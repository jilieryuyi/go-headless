# Stage 559 — Nested `:has()` specificity composition

## Goal
Extend specificity regression coverage after forgiving relative-selector recovery, ensuring maximum branch specificity and nested functional pseudo-class contributions follow the selector model.

## Scope
- Maximum specificity across valid relative-selector branches.
- Nested `:is()` and zero-specificity `:where()` arguments.
- `:nth-child(... of ...)` selector-list contribution inside `:has()`.
- Nested `:has()` composition and exclusion of the synthetic relative anchor.
- Keep CSS tests beside `css.go` in root `css_test.go`; modify production code only when a test proves a defect.

## Progress
- [x] Inspected Stage 558, `selectorSpecificity`, and `maxCSSSelectorListSpecificityFromRelative`.
- [x] Archived this incremental plan before implementation.
- [ ] Add and validate colocated specificity regression cases.
- [ ] Fix production behavior only if demonstrated by a regression.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI queue/failures do not block Stage 560.

## Acceptance
- `:has()` contributes the maximum specificity of its valid relative branches.
- Nested `:is()` and `:nth-child(... of ...)` contribute their defined maximum argument specificity.
- `:where()` arguments contribute zero.
- Nested `:has()` contributions compose; synthetic anchors do not count.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
