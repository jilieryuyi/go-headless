# Stage 435 — CSS variable-backed border shorthand invalid CSS-wide keyword components

## Goal

Verify that substituted border shorthand values containing CSS-wide keywords mixed with other components do not produce border-width longhands, while standalone valid width tokens continue to expand.

## Planned changes

- Cover mixed `inherit`, `initial`, and `unset` with width/style/color tokens.
- Cover nested variable substitution that introduces a CSS-wide keyword.
- Confirm valid single-width shorthand behavior remains unchanged.
- Keep tests in root `css_test.go`; fix only demonstrated defects.
- Track Go CI and CSS fuzz independently. CI does not block Stage 436.

## Progress

- [x] Stages 426–434 cover width-token recognition, ambiguity, cascade, and fallback boundaries.
- [ ] Add CSS-wide keyword substitution regressions for border shorthand.
- [ ] Record CI status; local tests/vet status must be explicit.

## Status

PLANNED.
