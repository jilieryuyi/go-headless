# Stage 457 — Invalid var() consumers preserve inherited and initial values

## Goal

Verify that ordinary declarations invalidated at computed-value time retain the property's unset behavior: inherited computed values for inherited properties and initial values for non-inherited properties.

## Planned changes

- Audit the final ordinary-property substitution path in `computeNodeStyleCached`.
- Add a regression where a child `color: var(--missing)` remains inherited from its parent.
- Add a paired regression where a child `margin-left: var(--missing)` resolves to its initial value rather than inheriting the parent's margin.
- Verify a valid fallback overrides both inherited and initial defaults.
- Verify a higher-priority invalid declaration does not allow a lower-priority declaration to reappear.
- Keep tests in root `css_test.go`; modify `css.go` only if a focused regression demonstrates a defect.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 458.

## Progress

- [ ] Audit ordinary-property invalid-at-computed-value behavior.
- [ ] Add inherited/non-inherited, valid-fallback, and cascade regression tests in root `css_test.go`.
- [ ] Fix implementation only if a regression demonstrates a defect.
- [ ] Run focused/full tests and vet, or record why execution is unavailable.
- [ ] Record exact test-head CI and update roadmap.

## Status

PLANNED.
