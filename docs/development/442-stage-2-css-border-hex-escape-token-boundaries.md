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
- [x] Add `TestCSSBorderShorthandHexEscapeTokenBoundaries` for one- and six-digit escapes, optional tab/CRLF terminators, and seventh-digit behavior.
- [x] Add `TestCSSVarBorderShorthandHexEscapeTokenBoundaries` for direct declarations, custom properties, fallback substitution, and rejection of the seventh-digit token.
- [x] No implementation change was needed: the existing decoder and token splitter already honor the six-digit limit and consume the optional whitespace terminator.
- [ ] Focused/full tests and vet: not independently run in this environment.
- [ ] Exact test-head Go CI and CSS fuzz: [Go 50425070758](https://github.com/jilieryuyi/go-headless/actions/runs/50425070758) queued; [CSS has relative-selector fuzz 50425070808](https://github.com/jilieryuyi/go-headless/actions/runs/50425070808) queued for test commit `814fb7fa48d18b5cfc4a008a165e40b8e5ddc01f`. CI does not block Stage 443.

## Status

IMPLEMENTED; VALIDATION PENDING.
