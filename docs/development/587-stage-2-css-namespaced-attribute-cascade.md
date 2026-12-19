# Stage 587 — Namespaced attribute cascade

## Goal
Verify namespaced and escaped attribute selectors contribute correct specificity and matching behavior in the cascade.

## Scope
- Namespaced attribute selectors with `@namespace` bindings.
- Escaped attribute local names.
- Foreign-content case-sensitive attribute names and HTML attribute-name matching.
- Competing ID/type/class declarations and source order.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed namespace-aware attribute matching and specificity behavior.
- [x] Archived this plan before implementation.
- [ ] Add and validate namespace/escape cascade cases.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 588.

## Acceptance
- Namespace prefixes add no specificity.
- Escaped local names match the same attribute as their decoded spelling.
- Namespace-sensitive case behavior is retained in cascade resolution.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
