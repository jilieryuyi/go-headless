# Stage 428 — CSS variable-backed border shorthand token validation

## Goal

Audit width-like token detection in substituted `border` shorthand values so malformed or unsupported tokens do not create incorrect width longhands.

## Planned changes

- Cover supported named/length width tokens and mixed style/color tokens.
- Cover function-valued width tokens such as `calc(...)` where supported by the existing length parser.
- Ensure invalid width-like tokens do not create width candidates.
- Keep tests in root `css_test.go`; change implementation only for demonstrated defects.
- Track Go CI and CSS fuzz independently. CI does not block Stage 429.

## Progress

- [x] Stage 426 prevents ambiguous multiple-width extraction.
- [x] Stage 427 verifies source-order and importance propagation.
- [ ] Add token-validation boundary regressions.
- [ ] Record CI status; local tests/vet status must be explicit.

## Status

PLANNED.
