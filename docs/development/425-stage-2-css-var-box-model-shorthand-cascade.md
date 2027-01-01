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
- [x] Add `TestCSSVarBoxModelShorthandPreservesCascadeMetadata` in root `css_test.go` (`d31267e`), covering shorthand/longhand source order and both directions of `!important` precedence across margin, padding, and border-width.
- [x] Reviewed candidate expansion: substituted longhands carry the source shorthand's original importance, specificity, and declaration order; no implementation change was required.
- [ ] Go CI [50422499726](https://github.com/jilieryuyi/go-headless/actions/runs/50422499726) and CSS fuzz [50422499665](https://github.com/jilieryuyi/go-headless/actions/runs/50422499665) are queued for test commit `d31267e`. Local Go tests/vet have not been run. CI does not block Stage 426.

## Status

IMPLEMENTED; VALIDATION PENDING.
