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

- [ ] Audit comment handling in function-end scanning.
- [ ] Add direct scanner and end-to-end fallback regression tests in root `css_test.go`.
- [ ] Fix function-end scanning if the regression demonstrates premature closure.
- [ ] Run focused/full tests and vet, or record why execution is unavailable.
- [ ] Record exact test-head CI and update roadmap.

## Status

PLANNED.
