# Stage 424 — CSS variable-backed shorthand CSS-wide token invalidation

## Goal

Ensure CSS-wide keywords that appear as components of a multi-token custom-property substitution do not gain CSS-wide semantics on individual longhands produced by shorthand expansion.

## Planned changes

- Add regressions for substituted `inherit`, `initial`, and `unset` tokens mixed with ordinary components in supported box-model shorthands.
- Verify invalid substituted shorthand values are rejected before any longhand candidates are expanded.
- Preserve authored standalone CSS-wide keyword behavior and valid shorthand expansion.
- Keep tests in root `css_test.go`; make the smallest shared computed-candidate validation fix.
- Track Go CI and CSS fuzz independently. CI does not block Stage 425.

## Progress

- [x] Stage 423 added post-substitution component-count validation for supported box-model shorthands.
- [ ] Add mixed CSS-wide-token shorthand regressions.
- [ ] Validate shorthand before expanding substituted values.
- [ ] Record CI status; local tests/vet status must be explicit.

## Status

PLANNED.
