# Stage 425 — CSS variable-backed box-model shorthand cascade metadata

## Goal

Verify that the stricter pre-expansion validation from Stage 424 preserves normal cascade behavior for valid variable-backed box-model shorthands, including source order and `!important` priority against individual longhands.

## Planned changes

- Add focused `margin`, `padding`, and `border-width` shorthand/longhand cascade tests.
- Cover shorthand-before-longhand and longhand-before-shorthand source order.
- Cover important shorthand versus normal longhand and normal shorthand versus important longhand.
- Keep tests in root `css_test.go`; only change implementation if a regression is demonstrated.
- Track Go CI and CSS fuzz independently. CI does not block Stage 426.

## Progress

- [x] Stage 423 added substituted box-model shorthand component-count validation.
- [x] Stage 424 rejects invalid substituted shorthand values before longhand expansion.
- [ ] Add cascade metadata regressions for valid substitutions.
- [ ] Record CI status; local tests/vet status must be explicit.

## Status

PLANNED.
