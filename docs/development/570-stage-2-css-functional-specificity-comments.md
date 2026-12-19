# Stage 570 — Functional selector specificity with comments

## Goal
Prove CSS comments do not affect the specificity rules of functional selector pseudo-classes.

## Scope
- `:is()` and `:not()` use the maximum specificity among their surviving selector arguments.
- `:where()` contributes zero specificity regardless of its arguments.
- Comments containing commas or pseudo-like text do not affect branch selection or specificity.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed specificity calculation for normalized functional selector arguments.
- [x] Archived this plan before implementation.
- [ ] Add and validate specificity regression cases.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 571.

## Acceptance
- Comment insertion does not change `:is()` / `:not()` maximum argument specificity.
- `:where()` remains zero-specificity.
- Tests remain colocated in `css_test.go`.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
