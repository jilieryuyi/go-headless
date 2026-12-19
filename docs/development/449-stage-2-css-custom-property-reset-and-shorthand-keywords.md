# Stage 449 — CSS custom-property reset semantics and shorthand keyword substitution

## Goal

Lock down the boundary between authored CSS-wide keywords and values produced by var() substitution, especially for custom-property inheritance and shorthand invalidation.

## Planned changes

- Verify custom-property `initial`, `inherit`, and `unset` through multiple ancestor levels, including absent initial custom properties and descendants consuming fallback values.
- Verify CSS-wide keyword text produced by `var()` remains ordinary substituted component data and does not gain retroactive CSS-wide semantics.
- Verify variable-backed shorthands that substitute CSS-wide keyword tokens invalidate their affected longhands with unset behavior, while importance and later longhand cascade remain respected.
- Add focused tests in root `css_test.go`; change `css.go` only if a reproducible test demonstrates incorrect behavior.
- CI failures or queueing do not block Stage 450.

## Progress

- [x] Audit current custom-property inheritance snapshots, CSS-wide keyword application, and var()-backed shorthand expansion.
- [ ] Add multilevel custom-property reset/inheritance regression coverage.
- [ ] Add substituted CSS-wide keyword and shorthand cascade regression coverage.
- [ ] Fix demonstrated implementation defects, if any.
- [ ] Record validation evidence and exact-test-head CI state.

## Status

PLANNED.
