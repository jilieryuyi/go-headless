# Stage 583 — Nested attribute-selector specificity

## Goal
Verify attribute-selector specificity when nested in functional pseudo-classes and relative-selector constructs.

## Scope
- Attribute selectors inside `:is()`, `:not()`, and `:where()`.
- Attribute selectors inside `:nth-child(... of ...)` and `:nth-last-child(... of ...)`.
- Attribute selectors inside `:has()` relative-selector lists.
- Verify max-argument specificity, zeroing behavior, and class-level contributions.
- Keep tests in root `css_test.go`; production changes require a demonstrated regression.

## Progress
- [x] Reviewed the existing specificity rules for functional pseudo-classes and attribute selectors.
- [x] Plan archived before implementation.
- [ ] Add colocated tests for attribute selectors inside each listed functional context.
- [ ] Verify nested selector specificity and cascade-facing tuples, including forgiving-list recovery where applicable.
- [ ] Correct production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results; failures or queue delays do not block Stage 584.

## Acceptance
- `:is()`, `:not()`, and `:has()` use the maximum argument specificity.
- `:where()` contributes zero specificity, including for nested attributes.
- Nth-child `of` filters add their pseudo-class component plus the filter-list specificity.
- Each attribute selector contributes one class-level component; namespace prefixes do not add specificity.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
