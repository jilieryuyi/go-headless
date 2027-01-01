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
- [x] Add `TestCSSVarBorderShorthandRejectsMixedCSSWideKeywords` in root `css_test.go` (`7c577f4`), covering mixed `inherit`, `initial`, `unset`, nested substitution, and a valid control case.
- [x] Reproduced a gap: mixed CSS-wide keyword tokens were not rejected before border width extraction. Add `isCSSWideKeywordComponent` and conservatively leave the original shorthand unexpanded when any of `inherit`, `initial`, `unset`, `revert`, or `revert-layer` appears (`e0d728e`).
- [ ] Go CI for implementation commit is pending/awaiting latest Actions listing. Local Go tests/vet have not been run. CI does not block Stage 436.

## Status

IMPLEMENTED; VALIDATION PENDING.
