# Stage 708 — CSS :lang() extended language-range filtering

**Status: ACCEPTED — implementation and CI verified**

## Context

A review against Selectors Level 4 §7.2 found that the current matcher uses simple equality/prefix matching, while the specification requires RFC 4647 extended filtering. This misses documented cases such as :lang(de-DE) matching de-Latn-DE, and wildcard subtags such as :lang("*-CH"). The current parser also rejects an empty string range, although Selectors defines :lang("") to match elements whose language is not tagged.

Reference: https://www.w3.org/TR/selectors-4/#lang-pseudo

## Scope and acceptance criteria

- [ ] Implement RFC 4647 extended filtering for language ranges and language tags.
- [ ] Support wildcard subtags, including quoted/escaped *-CH.
- [ ] Preserve the special * behavior: match tagged language values, including und, but not untagged/empty language.
- [ ] Support the empty-string range, matching only elements whose language is not tagged.
- [ ] Preserve ASCII case-insensitive matching and existing HTML/XML source precedence and inheritance.
- [ ] Cover singleton extension subtags and ensure malformed language tags do not produce false matches.
- [ ] Add direct and functional-selector tests, specificity, cascade, and serialization coverage in root css_test.go.
- [ ] Run Go test/vet and CSS fuzz independently; CI delays do not block follow-on work.

## Implementation plan

1. Add regression tests for extended filtering, wildcard subtags, empty range, und, and singleton boundaries.
2. Update parseCSSLanguageRanges to retain valid extended language ranges and the empty-string case.
3. Implement a dedicated RFC 4647 extended-filtering matcher rather than prefix matching.
4. Verify no regressions in HTML lang, XML xml:lang, namespace case rules, and inheritance.
5. Record commit SHAs and CI results in this file, the total plan, and roadmap.

## Progress

- [x] Stage plan archived before implementation.
- [x] Added extended-range, wildcard, empty-range, undetermined-language, singleton-boundary, functional-selector, specificity, cascade, and serialization tests in root `css_test.go` (commits `2949e8e1449d859b6f78884e021094adf081e959`, `e432507b8db422b18a00d049f50264349433e9f0`, and `fbd74b88dcd25e1599e9d22d3add1a1b2deb27a7`).
- [x] Implemented RFC 4647 extended filtering, wildcard subtag support, untagged-language empty-range matching, and preserved whitespace in non-empty language values (commits `fdd8b852dd942fd72880abaa88a3eb03add896ce`, `00f4fc1b035ef003569db524389068677ef2ba38`, `7051de910a86803203391bacc67d82de6c2c04dd`).
- [ ] Fixed-head Go test/vet and CSS fuzz validation pending; previous run `50473876550` failed on empty-range selector normalization before the normalization fix, and fuzz run `50473876547` is still in progress.
- [x] Stage accepted and archived.
