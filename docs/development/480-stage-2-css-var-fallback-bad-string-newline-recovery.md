# Stage 480 — Resume var() fallback scanning after bad-string newlines

## Goal

Make the CSS var() function-end scanner and argument splitter follow CSS bad-string token recovery. An unescaped LF, CR, or form-feed terminates a string token; it must not make a surrounding var() function disappear or hide later fallback tokens and nested var() references.

## Planned changes

- Add focused tests for `findCSSFunctionEnd`, `splitCSSVarArguments`, `cssCustomPropertyReferences`, and `resolveCSSVariables` when a bad-string newline occurs inside a var() fallback.
- Cover LF, CR, and form-feed, including a nested var() reference after the bad string.
- Update scanner quote-state handling to terminate the bad string and resume processing the newline and subsequent component values.
- Keep implementation in root `css.go` and tests in root `css_test.go`.
- Preserve escaped-newline behavior: a backslash-escaped newline remains inside the string token.
- Record exact-head Go and CSS fuzz CI status; CI does not block Stage 481.

## Progress

- [ ] Audit current function-end and argument-splitter behavior for bad-string newlines inside var() fallbacks.
- [ ] Add focused LF/CR/form-feed regression coverage, including nested reference discovery and substitution.
- [ ] Fix scanner behavior only where the regression demonstrates a mismatch.
- [ ] Run focused/full tests and vet where available; record limitations separately from CI.
- [ ] Record exact-head Go and CSS fuzz CI results.

## Status

PLANNED.
