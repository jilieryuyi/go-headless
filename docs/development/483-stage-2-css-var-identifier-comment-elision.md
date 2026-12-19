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

- [ ] Confirm CSS comment-removal semantics and current scanner mismatch with focused regression cases.
- [ ] Add tests across recognition, dependency discovery, and runtime substitution.
- [ ] Implement the smallest shared scanner correction.
- [ ] Run focused/full tests and vet where available; record limitations separately from CI.
- [ ] Record exact-head Go and CSS fuzz CI results.

## Status

PLANNED.
