# Stage 502 — Preserve empty custom properties and invalidate empty var() substitutions

## Goal

Correct the distinction between a missing custom property and a present custom property whose computed value is empty. Preserve empty custom-property declarations, suppress var() fallbacks for present-empty values, and treat an empty substituted value as invalid at computed-value time for ordinary declarations and shorthands.

## Planned changes

- Audit declaration parsing for empty values on custom properties versus ordinary properties.
- Verify custom-property inheritance and fallback behavior for missing, present-empty, and explicit empty-fallback cases.
- Ensure an empty substitution does not overwrite an ordinary property's initial/inherited value or expand a shorthand into empty components.
- Keep all CSS regressions in root `css_test.go` beside `css.go`.
- Run exact-head Go and CSS Fuzz CI; failures do not block Stage 503.

## Progress

- [x] Stage 501 fixed map-order-dependent variable-backed shorthand expansion and added repeated-computation regression coverage.
- [x] Go [50436770602](https://github.com/jilieryuyi/go-headless/actions/runs/50436770602) still reports `TestCSSVarEmptyFallbackAndPresentEmptyCustomProperty` and `TestCSSVarEmptySubstitutionDoesNotExpandShorthandsOrOverrideLonghands` on Ubuntu/Windows, isolating empty-value semantics as the next coherent defect.
- [ ] Implement present-empty custom-property parsing and empty substitution invalidation.
- [ ] Add/adjust focused tests for inline and stylesheet declarations, inheritance, fallback suppression, and shorthand behavior.
- [ ] Record exact-head Go and CSS Fuzz outcomes.

## Status

PLANNED.
