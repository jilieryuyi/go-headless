# Stage 436 — CSS variable-backed border shorthand CSS-wide keyword casing

## Goal

Ensure CSS-wide keyword component invalidation is ASCII case-insensitive and remains consistent through nested custom-property substitution.

## Planned changes

- Cover mixed-case forms of `inherit`, `initial`, `unset`, `revert`, and `revert-layer`.
- Cover lower/mixed-case tokens introduced by nested fallback substitution.
- Confirm ordinary named border widths remain unaffected.
- Keep tests in root `css_test.go`; fix only demonstrated gaps.
- Track Go CI and CSS fuzz independently. CI does not block Stage 437.

## Progress

- [x] Stage 435 rejects mixed CSS-wide keyword components before border width expansion.
- [ ] Add case-folding and nested-substitution regressions.
- [ ] Record CI status; local tests/vet status must be explicit.

## Status

PLANNED.
