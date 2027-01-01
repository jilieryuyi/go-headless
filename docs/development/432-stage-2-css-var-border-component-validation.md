# Stage 432 — CSS variable-backed border shorthand duplicate component validation

## Goal

Review border shorthand token handling for repeated or conflicting non-width components and ensure width extraction does not accidentally accept malformed token sequences.

## Planned changes

- Add regressions for repeated style keywords and repeated color-like components where the current parser can reliably distinguish them.
- Preserve the existing rule that exactly one supported width component may generate border-width longhands.
- Avoid pretending the project implements full CSS border grammar; test only the supported subset.
- Keep tests in root `css_test.go`; only change implementation for demonstrated defects.
- Track Go CI and CSS fuzz independently. CI does not block Stage 433.

## Progress

- [x] Stages 426–431 cover width extraction boundaries, named widths, zero, casing, style/color ordering, and multiple width candidates.
- [x] Add `TestCSSVarBorderShorthandNonWidthTokensDoNotCountAsWidths` in root `css_test.go` (`98ee66b`), covering repeated style-like tokens, multiple color-like tokens, and style/color-only input.
- [x] Review confirms width extraction only counts supported width tokens. The project does not implement full `border` grammar validation, so these tests deliberately assert width-token isolation rather than claiming malformed repeated style/color combinations are rejected as complete declarations.
- [ ] Go CI for test commit is pending/awaiting latest Actions listing. Local Go tests/vet have not been run. CI does not block Stage 433.

## Status

IMPLEMENTED; VALIDATION PENDING.
