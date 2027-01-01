# Stage 598 — Attribute namespace snapshot round-trips

## Goal
Verify parse/serialize/parse preserves per-rule namespace binding snapshots and escaped prefix/local-name identity.

## Scope
- Escaped namespace prefixes and aliases bound to the same URI.
- Prefix redeclarations between qualified rules.
- Default namespace changes across rules.
- Ensure default element namespaces never implicitly qualify unprefixed attribute selectors.
- Matching, specificity, and computed-style cascade invariance.
- Keep tests in root `css_test.go`; production changes require a demonstrated regression.

## Progress
- [x] Plan archived before implementation.
- [ ] Add colocated namespace snapshot round-trip matrix tests.
- [ ] Verify escaped aliases and redeclarations retain URI identity.
- [ ] Verify default namespace changes do not affect unprefixed attribute matching.
- [ ] Verify cascade and specificity before/after serialization.
- [ ] Correct production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI; failures or queue delays do not block Stage 599.

## Acceptance
- Each rule retains its namespace binding snapshot through serialization.
- Escaped aliases resolve to the same namespace URI as their decoded identifiers.
- Unprefixed attribute selectors remain in no namespace despite default element namespace declarations.
- Matching, specificity, and computed-style cascade remain stable.

## Status
PLANNED.
