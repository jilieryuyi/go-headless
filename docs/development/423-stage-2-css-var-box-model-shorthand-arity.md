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
- [x] Add `TestCSSVarBoxModelShorthandsValidateComponentCountAfterSubstitution` in root `css_test.go` (`5cb6fd4`), covering invalid five-component values for `margin`, `padding`, and `border-width`, a surviving independent `margin-left`, and valid four-component expansion.
- [x] Fix the demonstrated gap in `validCSSPropertyValue`: variable-substituted supported box-model shorthands now require one to four whitespace-separated components before computed values are stored (`603f55e`).
- [ ] Go CI [50422282840](https://github.com/jilieryuyi/go-headless/actions/runs/50422282840) and CSS fuzz [50422282843](https://github.com/jilieryuyi/go-headless/actions/runs/50422282843) are queued for implementation commit `603f55e`. Local Go tests/vet have not been run. CI does not block Stage 424.

## Status

IMPLEMENTED; VALIDATION PENDING.
