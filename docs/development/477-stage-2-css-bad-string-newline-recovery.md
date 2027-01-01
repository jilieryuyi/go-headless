# Stage 477 — Resume var() scanning after CSS bad-string newlines

## Goal

Align top-level var() token discovery and substitution with CSS string-token behavior: an unescaped newline ends a bad-string token, so scanning must resume after the newline instead of treating the rest of the value as quoted text.

## Planned changes

- Audit quoted-string loops in dependency discovery, function detection, and runtime substitution.
- Add regression cases where an unescaped LF/CR/form-feed ends a bad string before a valid var() reference.
- Verify escaped newline continuations remain part of the string and do not expose var()-looking text.
- Keep tests in root `css_test.go`; modify implementation only where the regression demonstrates incorrect token-boundary handling.
- Record test-head CI; CI does not block Stage 478.

## Progress

- [x] Audit `cssCustomPropertyReferences`, `containsCSSVarFunction`, and `resolveCSSVariablesWithCycle`; they now stop quoted scanning before unescaped LF, CR, and form-feed, then reprocess the newline.
- [x] Add `TestCSSVarScannersResumeAfterBadStringNewlines` for LF/CR/form-feed and `TestCSSVarScannersKeepEscapedNewlineInsideString` for escaped-newline continuation in root `css_test.go`.
- [x] Fix dependency discovery, function detection, and substitution to resume after bad-string tokens; escaped newline sequences remain inside strings.
- [x] Test-head `08d0b8f50d0937ab1378f74764bfb0b3fb63c598` checked; CSS has relative-selector fuzz queued [50429909346](https://github.com/jilieryuyi/go-headless/actions/runs/50429909346); Go queued [50429909369](https://github.com/jilieryuyi/go-headless/actions/runs/50429909369).

## Status

IMPLEMENTED; VALIDATION PENDING.
