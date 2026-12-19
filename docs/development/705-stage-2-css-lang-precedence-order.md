# Stage 705 — Deterministic HTML lang precedence in :lang()

**Status: PLANNED**

## Context

The :lang() matcher walks attributes on each element and currently accepts the first matching `lang` or `xml:lang` attribute encountered. HTML language resolution requires the HTML `lang` attribute to take precedence over `xml:lang` on the same element regardless of attribute storage order. Explicit empty `lang` also suppresses ancestor inheritance. Existing parsed-document coverage checks representative cases, but this stage adds direct attribute-order fixtures to ensure the matcher is deterministic and keeps nearest-ancestor inheritance intact.

## Scope and acceptance criteria

- [ ] Verify `lang` wins over `xml:lang` regardless of attribute order.
- [ ] Verify explicit empty `lang` suppresses same-element `xml:lang` and ancestor inheritance.
- [ ] Verify `xml:lang` remains a fallback when `lang` is absent.
- [ ] Verify nearest ancestor language and language-range prefix matching.
- [ ] Cover functional `:is()` / `:where()`, specificity, cascade, and serialization.
- [ ] Keep all CSS tests in root `css_test.go`; modify production code only for reproduced failures.
- [ ] Track Go test/vet and CSS fuzz independently; CI delay does not block follow-on work.

## Implementation plan

1. Audit `matchesCSSLanguage` and existing :lang() regressions.
2. Add manually constructed nodes with reversed `lang` / `xml:lang` attribute order.
3. Add explicit-empty and inherited-language controls, plus functional-selector and cascade coverage.
4. Fix precedence deterministically if the direct fixtures reproduce an order-dependent result.
5. Record commits and CI outcomes in this file, the total plan, and roadmap.

## Progress

- [x] Stage recorded before implementation.
- [x] Added `TestCSSLangPrecedenceIgnoresAttributeStorageOrder` in root `css_test.go` (test commit `1b95ea3b2b90e61392172a267498efaf5bd2f507`); direct fixtures cover reversed attribute order, explicit empty `lang`, ancestor inheritance, functional selectors, specificity, cascade, and serialization.
- [x] Reproduced order-dependent precedence and changed `matchesCSSLanguage` to select HTML `lang` before `xml:lang` on each element, preserving empty-value inheritance stopping (fix commit `9499a716b6bc18a6902898aab1f2484309640c96`).
- [x] Fixed-head Go test/vet run `50472616782` passed on Ubuntu, macOS, and Windows.
- [ ] Fixed-head CSS relative-selector fuzz run `50472616751` remains in progress.
- [ ] Stage accepted.
