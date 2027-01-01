# Stage 483 — Recognize var() identifiers across embedded CSS comments

## Goal
CSS comments are removed during tokenization and do not themselves create identifier boundaries. The var() recognizer currently accepts comments between a complete function identifier and its opening parenthesis, but scans identifier bytes only up to the first comment. Verify and correct the case where a comment occurs inside the function name, such as `v/**/ar(--tone)`, so dependency discovery and runtime substitution agree.

## Planned changes

- Add regression tests for `v/**/ar(...)`, `va/**/r(...)`, and comments between the identifier and opening parenthesis.
- Cover direct `findCSSVarFunctionOpen` recognition, `containsCSSVarFunction`, dependency reference discovery, and runtime substitution.
- Update the shared function-token scanner to skip comments while assembling the identifier without treating them as identifier characters or separators.
- Preserve escaped identifier handling and ensure comments that actually separate distinct tokens are not incorrectly merged where CSS tokenization requires separation.
- Keep implementation in root `css.go` and tests in root `css_test.go`.
- Record exact-head Go and CSS fuzz CI independently; CI does not block Stage 484.

## Progress

- [x] Confirmed scanner mismatch: `findCSSVarFunctionOpen` stopped at the first comment inside an identifier, although CSS comments are removed before tokenization and therefore do not split the identifier.
- [x] Added `TestCSSVarFunctionIdentifiersIgnoreEmbeddedComments` for `v/**/ar`, `va/**/r`, and comments before `(`; verifies function recognition, `containsCSSVarFunction`, dependency discovery, and runtime substitution.
- [x] Updated `findCSSVarFunctionOpen` to elide comments while assembling the identifier, retaining CSS escape decoding and requiring the resulting identifier to be `var`.
- [ ] Focused/full tests and vet not independently run in this environment; the local container previously could not resolve `github.com` for cloning.
- [ ] Go [50431606380](https://github.com/jilieryuyi/go-headless/actions/runs/50431606380) remains queued on exact implementation/test head `e46e801e5677c5082c4cf3de76be14a72fb82293`.
- [x] CSS fuzz [50431606372](https://github.com/jilieryuyi/go-headless/actions/runs/50431606372) passed on that exact head.

## Status

IMPLEMENTED; VALIDATION PENDING.
