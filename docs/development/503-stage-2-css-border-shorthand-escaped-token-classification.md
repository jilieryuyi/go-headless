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
- [ ] Reproduce and isolate the border shorthand token-classification mismatch.
- [ ] Implement the smallest shared token-decoding correction and add/adjust colocated tests.
- [ ] Record exact-head validation and next-stage handoff.

## Status

PLANNED.
