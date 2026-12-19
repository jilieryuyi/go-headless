# Stage 584 — Nested attribute-selector specificity round-trip

## Goal
Ensure selector serialization and reparsing preserve nested attribute-selector specificity.

## Scope
- `:is()`, `:not()`, and `:where()` with attribute-selector arguments.
- Nth-child/nth-last-child `of` filters containing attributes.
- `:has()` relative selector lists containing attributes, including namespace-qualified forms.
- Assert specificity tuples and relevant matching semantics before and after serialization.
- Keep tests in root `css_test.go`; production changes require a demonstrated regression.

## Progress
- [x] Plan archived before implementation.
- [ ] Add round-trip regression cases in root `css_test.go`.
- [ ] Verify specificity and selector semantics remain stable after parse/serialize/parse.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results; CI failures or queue delays do not block Stage 585.

## Acceptance
- Nested attribute-selector specificity is unchanged by canonical serialization.
- `:where()` remains zero-specificity after round-trip.
- `:is()`, `:not()`, `:has()`, and nth-child filters retain their expected specificity composition.

## Status
PLANNED.
