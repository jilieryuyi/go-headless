# Stage 417 — CSS-wide keywords produced by var() substitution

## Goal

Verify that CSS-wide keyword strings produced by variable substitution remain ordinary substituted component values and invalidate the declaration at computed-value time, rather than retroactively acquiring `inherit`, `initial`, or `unset` semantics.

## Planned changes

- Build keyword-like values through concatenation of custom properties so the source custom property itself is valid.
- Cover longhand declarations and shorthand declarations.
- Verify inherited parent values are not accidentally applied by a substituted `inherit`.
- Verify a substituted keyword does not expand a shorthand or override independently declared longhands.
- Keep tests in root `css_test.go`; modify implementation only if tests prove a behavior gap.

## Progress

- [x] Stage 416 added computed-style tests for variable-backed shorthand validity and cascade order.
- [ ] Add computed-style regressions for substituted CSS-wide keyword strings.
- [ ] Fix only demonstrated defects; record Go CI and CSS fuzz independently. CI does not block Stage 418.

## Status

PLANNED.
