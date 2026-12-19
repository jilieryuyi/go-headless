# Stage 430 — CSS variable-backed border shorthand style and color token isolation

## Goal

Ensure style and color tokens in variable-backed `border` shorthand do not get mistaken for width components, and that the unique width token is extracted regardless of token order.

## Planned changes

- Cover width before and after style/color tokens.
- Cover named color, hexadecimal color, and supported style keywords.
- Ensure style/color-only declarations do not synthesize width longhands.
- Keep tests in root `css_test.go`; change implementation only for demonstrated defects.
- Track Go CI and CSS fuzz independently. CI does not block Stage 431.

## Progress

- [x] Stages 428–429 cover named width keywords, non-negative pixel lengths, unitless zero, and case-insensitive matching.
- [ ] Add token-order and color/style isolation regressions.
- [ ] Record CI status; local tests/vet status must be explicit.

## Status

PLANNED.
