# Stage 583 — Nested attribute-selector specificity

## Goal
Verify attribute-selector specificity when nested in functional pseudo-classes and relative-selector constructs.

## Scope
- Attribute selectors inside `:is()`, `:not()`, and `:where()`.
- Attribute selectors inside `:nth-child(... of ...)` and `:nth-last-child(... of ...)`.
- Attribute selectors inside `:has()` relative-selector lists.
- Verify max-argument specificity, zeroing behavior, and class-level contributions.
- Keep tests in root `css_test.go`; production changes require a demonstrated regression.

## Progress
- [x] Reviewed the existing specificity rules for functional pseudo-classes and attribute selectors.
- [x] Added `TestCSSNestedAttributeSelectorSpecificity` to root `css_test.go`.
- [x] Covered `:is()` maximum argument specificity, `:not()` preservation, and `:where()` zeroing.
- [x] Covered the extra pseudo-class contribution for nth-child/nth-last-child `of` filters.
- [x] Covered relative attributes and namespace-qualified attributes inside `:has()`, including nested `:is()`.
- [x] No production change made; this is regression coverage for existing behavior.
- [x] Test commit: `6fc328790390b04cae5a59cf8cbf9e68cbe08dd0`.
- [x] Exact-head push CI: Go [50450661357](https://github.com/jilieryuyi/go-headless/actions/runs/50450661357) and CSS relative-selector Fuzz [50450661267](https://github.com/jilieryuyi/go-headless/actions/runs/50450661267) are both queued.
- [ ] Record eventual CI completion and run local focused/full Go tests and vet when an execution environment is available. Queue delays or failures do not block Stage 584.

## Acceptance
- `:is()`, `:not()`, and `:has()` use the maximum argument specificity.
- `:where()` contributes zero specificity, including for nested attributes.
- Nth-child `of` filters add their pseudo-class component plus the filter-list specificity.
- Each attribute selector contributes one class-level component; namespace prefixes do not add specificity.

## Status
TEST COMMITTED; CI QUEUED; LOCAL TEST/VET NOT RUN.


## CI snapshot
- Go [50450673068](https://github.com/jilieryuyi/go-headless/actions/runs/50450673068): queued.
- CSS relative-selector Fuzz [50450673083](https://github.com/jilieryuyi/go-headless/actions/runs/50450673083): queued.
- Exact-head validation remains pending; CI delay does not block Stage 584.
