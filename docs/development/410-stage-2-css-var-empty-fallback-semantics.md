# Stage 410 — CSS var() empty fallback and empty custom-property values

## Goal

Lock down the distinction between an absent custom property with an explicitly empty `var()` fallback and a present custom property whose computed token stream is empty. The latter must not activate the fallback.

## Planned changes

- Add resolver table coverage for `var(--missing,)`, nested empty fallbacks, and a present empty custom property with a non-empty fallback.
- Add computed-style integration coverage to ensure empty substitution is invalid for a value-bearing ordinary property without retroactively applying CSS-wide semantics.
- Verify that a custom property with an empty value remains present and suppresses the fallback when consumed.
- Keep all tests in root `css_test.go`; change `css.go` only if tests expose a defect.

## Progress

- [x] Reviewed `splitCSSVarArguments` and `resolveCSSCustomPropertyWithCycle`; both preserve the distinction between a missing name and a present empty-string value in the resolver path.
- [ ] Add resolver and document-level regression tests in root `css_test.go`.
- [ ] Fix any demonstrated defect; run focused tests where available.
- [ ] Record exact-head Go CI and CSS fuzz outcomes independently. CI does not block Stage 411.

## Status

PLANNED.
