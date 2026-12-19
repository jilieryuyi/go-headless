# Stage 442 — CSS border shorthand hexadecimal escape token boundaries

## Goal

Verify that hexadecimal CSS escapes in border shorthand width components obey the six-digit limit and optional whitespace terminator rules across tokenization and custom-property substitution.

## Planned changes

- Cover one-to-six hexadecimal digits and optional whitespace terminators for named width keywords and dimensions.
- Verify the terminator whitespace is consumed as part of the escape and does not split a single token.
- Verify a seventh hex digit changes the decoded code point rather than being silently ignored.
- Exercise direct declarations, custom properties, and `var()` fallback paths.
- Keep tests in root `css_test.go`; modify implementation only if tests expose a real discrepancy.
- CI remains independent and does not block Stage 443.

## Progress

- [x] Audit confirms `decodeCSSIdentifier` and `consumeCSSEscape` implement a six-hex-digit maximum and optional CSS-whitespace terminator.
- [ ] Add classifier and computed-style regression matrix for escape boundaries.
- [ ] Fix any demonstrated tokenizer/decoder discrepancy.
- [ ] Record focused/full tests and vet when execution evidence is available.
- [ ] Record exact-head Go CI and CSS fuzz results independently.

## Status

PLANNED.
