# Stage 584 — Compound attribute specificity

## Goal
Verify attribute selector specificity adds correctly to other components in a compound selector, including namespaced and escaped attribute names.

## Scope
- ID + class + type + attribute combinations.
- Named namespace and escaped attribute local names.
- Matching flags do not add extra specificity.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed specificity addition across IDs, classes, type selectors, and attributes.
- [x] Archived this plan before implementation.
- [ ] Add and validate compound specificity cases.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 585.

## Acceptance
- Specificity components add exactly once for each ID/class/type/attribute.
- Namespace prefixes and matching flags add no extra components.
- Escaped attribute names preserve the same specificity as their decoded form.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
