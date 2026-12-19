# Stage 440 — CSS variable-backed border shorthand escaped CSS-wide keyword boundaries

## Goal

Ensure escaped CSS-wide keywords remain indivisible CSS-wide components after custom-property substitution and cannot be mistaken for an ordinary border shorthand component while a width token is expanded.

## Planned changes

- Cover escaped spellings of `inherit`, `initial`, `unset`, `revert`, and `revert-layer`.
- Test direct values, custom-property values, and nested fallback substitution.
- Confirm mixed CSS-wide keyword plus width candidates do not expand border width longhands.
- Keep tests in root `css_test.go`; modify `css.go` only for a demonstrated classifier gap.
- Track Go CI and CSS fuzz independently; CI does not block Stage 441.

## Progress

- [x] Audit shows `isCSSWideKeywordComponent` compares raw source spelling, unlike the Stage 439 escaped-width classifier.
- [x] Add `TestCSSVarBorderShorthandRejectsEscapedCSSWideKeywordComponents` in root `css_test.go` for all five CSS-wide keywords across direct declarations, custom properties, and nested fallbacks.
- [x] Fix `isCSSWideKeywordComponent` to decode CSS escapes before case-insensitive keyword classification.
- [ ] Focused/full tests and vet: not independently run in this environment.
- [ ] Exact test-head Go CI [50424735954](https://github.com/jilieryuyi/go-headless/actions/runs/50424735954) and CSS fuzz [50424735878](https://github.com/jilieryuyi/go-headless/actions/runs/50424735878) are queued for test commit `8827306a0d6852db25761aef82570fd6fd1d5c2f`. CI does not block Stage 441.

## Status

IMPLEMENTED; VALIDATION PENDING.
