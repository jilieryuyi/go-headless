# Stage 586 — Functional attribute specificity cascade

## Goal
Verify specificity from functional pseudo-classes containing attribute selectors interacts correctly with competing direct selectors in the cascade.

## Scope
- `:is()` and `:not()` maximum argument specificity.
- `:where()` zero specificity.
- `:has()` relative-branch specificity.
- Competing ID/class/type/attribute selectors and source order.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed functional pseudo specificity and cascade comparison ordering.
- [x] Archived this plan before implementation.
- [ ] Add and validate functional attribute cascade cases.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 587.

## Acceptance
- `:is()` / `:not()` use maximum argument specificity in cascade comparisons.
- `:where()` remains zero-specificity.
- `:has()` uses maximum relative-branch specificity.
- Source order resolves only equal cascade priority/specificity.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
