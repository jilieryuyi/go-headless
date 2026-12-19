# Stage 604 — Namespaced Unicode attribute round-trips

## Goal
Verify Unicode attribute local names retain exact identity when combined with CSS attribute namespace selectors and canonical serialization.

## Scope
- Named, wildcard, and empty namespace selectors.
- Literal and hexadecimal-escaped Unicode local names.
- Multiple namespace URIs with the same local name.
- Nested functional selector lists.
- Matching, specificity, and computed-style cascade invariance.
- Keep tests in root `css_test.go`; production changes require a demonstrated regression.

## Progress
- [x] Plan archived before implementation.
- [ ] Add colocated namespaced Unicode attribute round-trip matrix tests.
- [ ] Verify namespace URI identity and empty-namespace behavior.
- [ ] Verify matching, specificity, and computed-style cascade before/after serialization.
- [ ] Correct production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI; failures or queue delays do not block Stage 605.

## Acceptance
- Unicode local names survive literal and escaped selector forms.
- Named, wildcard, and empty namespace matching remain distinct.
- Nested functional selectors preserve namespace and Unicode semantics.
- Specificity and computed-style winners remain stable.

## Status
PLANNED.
