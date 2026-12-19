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

- [x] Audit found both `findCSSFunctionEnd` and `splitCSSVarArguments` treated an unescaped newline inside a quoted fallback as a fatal parse failure, hiding subsequent component values.
- [x] Add `TestCSSVarFallbackScannersResumeAfterBadStringNewlines` in root `css_test.go`, covering LF, CR, and form-feed, outer function closure, fallback splitting, nested dependency discovery, and runtime substitution.
- [x] Fix `css.go`: terminate the bad-string quote state at an unescaped newline and continue scanning the surrounding function/fallback.
- [x] Preserve escaped-newline handling; existing `TestCSSVarScannersKeepEscapedNewlineInsideString` remains in the same CSS test file.
- [ ] Focused/full tests and vet not independently run in this environment.
- [ ] Exact test-head `bf8cdd0868daa40afce6d9b22c73334d84d01743`: Go [50430684218](https://github.com/jilieryuyi/go-headless/actions/runs/50430684218) queued; CSS fuzz [50430684194](https://github.com/jilieryuyi/go-headless/actions/runs/50430684194) queued.

## Status

IMPLEMENTED; VALIDATION PENDING.
