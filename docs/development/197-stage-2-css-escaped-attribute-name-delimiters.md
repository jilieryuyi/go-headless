# Stage 197 — CSS escaped attribute-name delimiter preservation

## Goal

Preserve CSS attribute-name identity when escaped punctuation is decoded and the selector is normalized for matching.

## Plan and progress

- [x] Audit attribute-selector parsing, normalization, and matching boundaries.
- [x] Add a DOM-level regression for escaped attribute names containing parser delimiters and token boundaries.
- [x] Fix normalization to re-escape decoded attribute-name delimiters.
- [x] Add escaped attribute-name cases to selector parser Fuzz seeds.
- [ ] Verify focused/full tests, vet, three-platform CI, and selector fuzz; record exact-head results.

## Finding

normalizeCSSAttributeSelector decoded the attribute name and then serialized it with encodeCSSAttributeName. The previous encoder only escaped ]. Other decoded characters such as =, quotes, whitespace, and attribute-operator punctuation could be reinterpreted by parseCSSAttributeSelector as grammar delimiters on the next parse. This corrupted the attribute name and could change the parsed operator or name.

## Implementation

- Added TestCSSAttributeSelectorEscapedNamesPreserveParserDelimiters in root css_test.go. It constructs DOM attributes directly (including names not representable in ordinary HTML markup) and checks escaped selectors for =, ~, |, ^, $, *, whitespace, quotes, and ].
- Updated encodeCSSAttributeName to hex-escape every rune that can alter attribute-selector scanning: ], =, ~, |, ^, $, *, quotes, backslash, and CSS whitespace.
- Added escaped delimiter names to FuzzCSSSelectorParserDeterminism seeds.
- Kept all CSS tests together in root css_test.go.

## Commits

- Regression: b0da198b; expanded fixture: 8560dfc1.
- Production fix: 0575474e; corrected encoder implementation: 10784438; duplicate trailing fragment cleanup after CI compiler feedback: 264adc18.
- Fuzz seeds: 01f54f46.

## Verification

- CI run 50272117080 exposed a duplicated trailing source fragment introduced during an intermediate edit (Go syntax error at css.go:2799); removed the duplicate tail in `264adc18` and rechecked that the encoder/decoder each occur once and the file ends at CSSNumber.
- Exact-head Go CI and selector fuzz for `264adc18` and subsequent documentation commits pending.
- No local Go tests or go vet were run in this GitHub-only editing session.
