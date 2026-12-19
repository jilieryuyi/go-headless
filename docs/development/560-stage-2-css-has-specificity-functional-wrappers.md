# Stage 560 — `:has()` specificity through functional wrappers

## Goal
Verify specificity from nested `:has()` pseudo-classes propagates correctly through outer functional pseudo-classes.

## Scope
- `:is()` and `:not()` preserve the maximum argument specificity.
- `:where()` zeroes all nested specificity.
- `:nth-child(... of ...)` adds its own pseudo-class contribution plus the maximum `of` selector specificity.
- Keep CSS regressions in root `css_test.go`; modify production code only when a test demonstrates a defect.

## Progress
- [x] Inspected `cssCompoundSpecificity` handling of `:is()`, `:not()`, `:where()`, and `:nth-child(... of ...)`.
- [x] Archived this plan before implementation.
- [ ] Add and validate colocated wrapper-composition cases.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 561.

## Acceptance
- `:is()` and `:not()` propagate nested `:has()` specificity.
- `:where()` contributes zero, including nested `:has()`.
- `:nth-child(... of ...)` combines its class-level contribution with the maximum `of` selector specificity.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
