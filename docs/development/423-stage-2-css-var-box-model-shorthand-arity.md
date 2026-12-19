# Stage 423 — CSS variable-backed box-model shorthand component limits

## Goal

Validate the supported box-model shorthand arity after custom-property substitution so invalid five-component `margin`, `padding`, and `border-width` values are discarded at computed-value time rather than retained as raw shorthand values.

## Planned changes

- Add focused regressions for five-component substituted values in each supported shorthand.
- Cover valid one-to-four component substitution to protect normal expansion.
- Keep tests in root `css_test.go`.
- Extend `validCSSPropertyValue` only for the supported shorthand component-count constraints; avoid broad CSS grammar changes.
- Record Go CI and CSS fuzz independently. CI does not block Stage 424.

## Progress

- [x] Stages 420–422 hardened overflow shorthand/longhand computed-value validation and fallback handling.
- [ ] Add box-model shorthand arity regressions.
- [ ] Implement the smallest validation fix supported by the tests.
- [ ] Record CI status; local tests/vet status must be explicit.

## Status

PLANNED.
