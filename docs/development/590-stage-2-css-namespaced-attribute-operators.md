# Stage 590 — Namespaced attribute operators

## Goal
Verify attribute matching operators are constrained to the selected namespace when multiple attributes share the same local name.

## Scope
- Exact (`=`), token (`~=`), language-prefix (`|=`), prefix (`^=`), suffix (`$=`), and substring (`*=`) operators.
- Named, wildcard, and empty namespace selectors.
- Ensure no operator cross-matches same-local-name attributes from another namespace.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed attribute operator matching and namespace filtering behavior.
- [x] Archived this plan before implementation.
- [ ] Add and validate namespaced operator cases.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 591.

## Acceptance
- Operators inspect only attributes permitted by the selector's namespace prefix.
- Wildcard namespace can match any matching local-name attribute.
- Empty namespace matches only unnamespaced attributes.
- Matching flags and operator semantics remain unchanged.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
