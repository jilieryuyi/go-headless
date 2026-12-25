# Stage 441 — CSS border shorthand malformed escaped-token rejection

## Goal

Verify that malformed CSS escapes and escaped punctuation cannot be misclassified as supported border width components or CSS-wide keywords, including after custom-property substitution.

## Planned changes

- Add focused classifier tests for trailing backslashes, escaped newlines, invalid UTF-8, and escaped punctuation.
- Add computed-style regression cases for malformed width candidates supplied directly and through `var()` fallback.
- Confirm valid escaped width keywords and dimensions from Stages 439–440 remain recognized.
- Preserve original authored tokens when valid candidates are expanded.
- Keep tests in root `css_test.go`; modify implementation only if a regression demonstrates a defect.
- Track CI independently; CI does not block Stage 442.

## Progress

- [x] Audit current escape decoder and Stage 439–440 border classifiers.
- [x] Add `TestCSSBorderShorthandClassifiersRejectMalformedEscapedTokens` for trailing escapes, escaped LF/CR/form-feed, invalid UTF-8, and escaped punctuation; also confirm valid escaped width and CSS-wide keyword spellings remain recognized.
- [x] Add `TestCSSVarBorderShorthandMalformedEscapesDoNotExpandWidth` for direct and fallback malformed tokens plus a valid escaped fallback.
- [x] No `css.go` change was justified: the existing decoder rejects malformed escapes and the classifiers reject the decoded non-width/non-keyword values.
- [ ] Focused/full tests and vet: not independently run in this environment.
- [ ] Exact test-head Go CI [50424950164](https://github.com/jilieryuyi/go-headless/actions/runs/50424950164) and CSS fuzz [50424950256](https://github.com/jilieryuyi/go-headless/actions/runs/50424950256) are queued for test commit `ab3fb3717429f9feb96a5fd25c22c11d48171ec3`. CI does not block Stage 442.

## Status

IMPLEMENTED; VALIDATION PENDING.
