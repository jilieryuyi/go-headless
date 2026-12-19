# Stage 411 — CSS empty var() substitution in shorthand consumers

## Goal

Verify that an empty custom-property substitution remains an invalid-at-computed-value result for shorthand declarations and does not accidentally expand to initial shorthand components or activate a fallback that should not apply.

## Planned changes

- Cover a present empty custom property consumed by a shorthand with a non-empty fallback.
- Cover an absent custom property with an explicitly empty fallback in a shorthand.
- Verify invalid shorthand declarations preserve the modeled initial values and do not overwrite competing longhand declarations.
- Keep tests in root css_test.go; modify css.go only if a regression demonstrates an implementation defect.

## Progress

- [x] Stage 410 added resolver and longhand computed-style coverage for explicit empty fallback and present-empty custom-property values (49e39b7).
- [x] Audited deferred shorthand expansion: it occurs after substitution and skips empty/invalid resolved values; add direct integration coverage for this boundary.
- [ ] Add root css_test.go regression tests for margin/padding and longhand cascade interactions.
- [ ] Fix any demonstrated defect and record exact-head Go CI/CSS fuzz status independently. CI does not block Stage 412.

## Status

PLANNED.
