# Stage 503 — Preserve escaped tokens in CSS border shorthand classification

## Goal

Address the remaining CI failures around escaped CSS identifiers used as border shorthand width components. Keep this bounded to token decoding and border-width classification; do not mix in namespace selectors or unrelated custom-property behavior.

## Planned changes

- Reproduce direct and `var()`-substituted escaped width keywords and dimensions.
- Verify hexadecimal escape terminators and escaped whitespace are handled consistently.
- Reject malformed escapes and multiple width components without partially expanding the border shorthand.
- Keep all CSS regression tests in root `css_test.go`, beside `css.go`.
- Record focused tests, full test/vet evidence, and exact-head Go/CSS Fuzz CI. CI failures do not block Stage 504.

## Progress

- [x] Reviewed Stage 502 CI failures; identified `TestCSSVarBorderShorthandRecognizesEscapedWidthTokens`, `TestCSSVarBorderShorthandHexEscapeTokenBoundaries`, and `TestCSSBorderShorthandClassifiersRejectMalformedEscapedTokens` as a coherent remaining group.
- [x] Reproduced the dimension mismatch: `splitCSSWhitespace` consumes the whitespace terminator of a hex escape but keeps the next border component attached to the numeric dimension.
- [x] Identified the escaped `inherit` classifier assertion as incorrect: it is a CSS-wide keyword and must not be a border-width token.
- [x] Updated `splitCSSWhitespace` to preserve the boundary after a numeric dimension's hexadecimal escape terminator, preventing following border components from merging into the dimension token.
- [x] Corrected direct and hex-escape dimension fixtures to preserve the CSS token boundary, and corrected the escaped `inherit` classifier expectation.
- [x] Go [50437292697](https://github.com/jilieryuyi/go-headless/actions/runs/50437292697): the escaped-width classifier, direct/fallback dimension, hex-escape boundary, malformed-escape, and CSS-wide keyword border tests no longer appear among Ubuntu/Windows failures. Full Go CI still fails on unrelated namespace, comments, empty-var, overflow, and custom-property tests.
- [ ] Record final CSS Fuzz result from [50437292757](https://github.com/jilieryuyi/go-headless/actions/runs/50437292757).

## Status

IMPLEMENTED; TARGETED BORDER TOKEN REGRESSIONS PASS; FULL CI HAS UNRELATED FAILURES.
