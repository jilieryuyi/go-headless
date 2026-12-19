# Stage 589 — Wildcard/empty namespace attribute cascade

## Goal
Verify wildcard (`*|`) and empty (`|`) namespace attribute selectors preserve matching and cascade behavior when the same local attribute name exists in multiple namespaces.

## Scope
- Wildcard namespace selectors match attributes in any namespace.
- Empty namespace selectors match only unnamespaced attributes.
- Named namespace selectors remain isolated to their declared namespace.
- Compare specificity and cascade winners when multiple attributes share a local name.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed wildcard and empty namespace attribute matching behavior.
- [x] Archived this plan before implementation.
- [ ] Add and validate multi-namespace cascade cases.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 590.

## Acceptance
- `*|name` matches any namespace.
- `|name` matches only unnamespaced attributes.
- Namespace prefixes do not change attribute specificity.
- Cascade winners reflect the matched namespace selector and source order.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
