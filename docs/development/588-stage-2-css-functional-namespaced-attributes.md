# Stage 588 — Functional selectors with namespaced attributes

## Goal
Verify namespace-qualified attribute selectors nested in functional pseudo-classes preserve correct matching, specificity, and cascade behavior.

## Scope
- Namespace bindings inside `:is()`, `:not()`, `:where()`, and `:has()`.
- Nth-child/nth-last-child `of` filters containing namespace-qualified attributes.
- Default namespace propagation must not implicitly qualify attributes.
- Keep tests in root `css_test.go`; production changes require a demonstrated regression.

## Progress
- [x] Plan archived before implementation.
- [ ] Add colocated nested namespace matching/specificity/cascade tests.
- [ ] Verify namespace prefixes do not inflate specificity and `:where()` remains zero-specificity.
- [ ] Verify selector serialization round-trips preserve nested namespace behavior.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results; failures or queue delays do not block Stage 589.

## Acceptance
- Namespace resolution is preserved through functional selector parsing and matching.
- Namespace prefixes do not contribute specificity.
- Functional pseudo-class specificity follows the CSS maximum/zeroing rules.
- Attribute namespace semantics remain distinct from element default namespace semantics.

## Status
PLANNED.
