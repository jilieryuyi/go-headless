# Stage 708 — CSS :lang() extended language-range filtering

**Status: PLANNED**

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
- [ ] Regression tests committed.
- [ ] Extended-filtering implementation committed.
- [ ] Go test/vet and CSS fuzz results recorded.
- [ ] Stage accepted.
