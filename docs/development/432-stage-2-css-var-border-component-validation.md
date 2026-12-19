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
- [ ] Inspect existing token classifier and add focused repeated-component tests.
- [ ] Record CI status; local tests/vet status must be explicit.

## Status

PLANNED.
