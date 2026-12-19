# Stage 582 — Attribute selector specificity matrix

## Goal
Verify every attribute selector operator and namespace form contributes exactly one class-level specificity component.

## Scope
- Presence, exact, token, language-prefix, prefix, suffix, and substring attribute selectors.
- Optional `i` / `s` flags.
- Named, wildcard, and empty namespace prefixes.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed specificity handling for attribute selectors and namespace-qualified attributes.
- [x] Archived this plan before implementation.
- [ ] Add and validate specificity matrix cases.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 583.

## Acceptance
- Every attribute selector contributes one class-level component.
- Namespace prefixes and matching flags do not add specificity.
- Specificity remains stable after canonical serialization.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
