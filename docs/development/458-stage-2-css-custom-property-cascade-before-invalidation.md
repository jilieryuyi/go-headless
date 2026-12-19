# Stage 458 — CSS custom-property cascade before computed-value invalidation

## Goal

Verify that the cascade selects the winning custom-property declaration before var() substitution, and that an invalid winning declaration falls back to inherited/initial custom-property behavior rather than exposing a lower-priority declaration.

## Planned changes

- Audit custom-property candidate selection in `computeNodeStyleCached` and `applyCandidate`.
- Add a specificity regression: a higher-specificity invalid custom-property declaration must not reveal a lower-specificity valid declaration; the effective value should inherit from the parent.
- Add an importance regression: an invalid `!important` custom-property declaration must beat a normal valid declaration, then become invalid at computed-value time and use the inherited value.
- Add a valid winning declaration control to ensure normal cascade selection remains intact.
- Keep tests in root `css_test.go`; modify `css.go` only if a focused regression demonstrates a defect.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 459.

## Progress

- [ ] Audit custom-property candidate cascade and computed-value invalidation order.
- [ ] Add specificity, importance, and valid-winner regression tests in root `css_test.go`.
- [ ] Fix implementation only if a regression demonstrates a defect.
- [ ] Run focused/full tests and vet, or record why execution is unavailable.
- [ ] Record exact test-head CI and update roadmap.

## Status

PLANNED.
