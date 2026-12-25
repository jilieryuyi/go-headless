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
- [x] Add `TestCSSVarBorderShorthandWideKeywordComponentsAreCaseInsensitive` in root `css_test.go` (`c2b79f4`), covering mixed-case `inherit`, `initial`, `unset`, `revert`, `revert-layer`, nested substitution, and a valid mixed-case width control.
- [x] Existing `asciiLower`-based component classifier handles all cases; no further source change was needed.
- [ ] Go CI for test commit is pending/awaiting latest Actions listing. Local Go tests/vet have not been run. CI does not block Stage 437.

## Status

IMPLEMENTED; VALIDATION PENDING.
