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
- [ ] Regression tests committed.
- [ ] Production fix committed (if required).
- [ ] Go test/vet and CSS fuzz results recorded.
- [ ] Stage accepted.
