# Stage 471 — Ignore comment delimiters when finding CSS function boundaries

## Goal

Fix and verify function-boundary scanning when CSS comments contain delimiter characters. A closing parenthesis or other delimiter inside a comment must not close a var() function or alter its nested simple-block stack.

## Planned changes

- Audit `findCSSFunctionEnd` against the comment handling already present in `splitCSSVarArguments` and runtime substitution.
- Add direct regression coverage where comments inside nested functions contain closing parentheses, brackets, braces, commas, and quote-like characters.
- Add an end-to-end custom-property fallback case with a comment containing a closing parenthesis inside a nested function; verify the full fallback is preserved and consumed.
- Update `findCSSFunctionEnd` to skip CSS comments before interpreting delimiters, if confirmed by the regression.
- Keep tests in root `css_test.go`.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 472.

## Progress

- [x] Audit `findCSSFunctionEnd`: unlike `splitCSSVarArguments` and runtime substitution, it previously interpreted delimiter bytes inside comments.
- [x] Add `TestCSSFunctionEndIgnoresCommentedDelimiters` and `TestCSSVarFallbackPreservesNestedFunctionAcrossCommentedDelimiters` in root `css_test.go`; cases include `)`, `]`, `}`, comma, and quote-like characters inside a comment.
- [x] Update `findCSSFunctionEnd` to skip CSS comments before processing delimiter characters.
- [ ] Focused/full tests and `go vet` not independently executable through the available GitHub connector; awaiting GitHub Actions.
- [x] Test commit `f3ccf5da802da6fd0de41ab065805c22a964012b` checked; workflow runs: Go queued [50429067172](https://github.com/jilieryuyi/go-headless/actions/runs/50429067172); CSS has relative-selector fuzz queued [50429067196](https://github.com/jilieryuyi/go-headless/actions/runs/50429067196).

## Status

IMPLEMENTED; VALIDATION PENDING.
