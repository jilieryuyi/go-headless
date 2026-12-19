# Stage 587 — Functional attribute specificity in cascade

## Goal
Verify nested attribute-selector specificity in functional pseudo-classes is correctly honored by computed-style cascade winner selection.

## Scope
- `:is()` and `:not()` maximum argument specificity.
- `:where()` zero specificity.
- `:has()` relative selector specificity.
- Compare nested selectors against direct ID/class/type selectors.
- Include source-order ties and `!important` where useful.
- Keep tests in root `css_test.go`; production changes require a demonstrated regression.

## Progress
- [x] Plan archived before implementation.
- [ ] Add colocated computed-style cascade regression tests.
- [ ] Verify expected winning declarations and independent cascade dimensions.
- [ ] Correct production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results; failures or queue delays do not block Stage 588.

## Acceptance
- Functional pseudo-class specificity contributes according to CSS rules during cascade selection.
- `:where()` contributes zero, while `:is()`, `:not()`, and `:has()` use the maximum argument specificity.
- Cascade importance and source-order rules remain independent of selector specificity.

## Status
PLANNED.
