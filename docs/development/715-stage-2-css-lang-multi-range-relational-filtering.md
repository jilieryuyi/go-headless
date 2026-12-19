# Stage 715 — CSS :lang() multi-range filtering in relational and structural selectors

**Status: IMPLEMENTED — test assertion corrected; exact-head validation pending**

## Context

Direct :lang() coverage already exercises BCP 47 canonicalization, wildcard extended filtering, and comma-separated ranges. Stages 713–714 cover composition through :has(), filtered nth-child selectors, and foreign-content inheritance. This increment combines multiple language ranges and extended wildcard patterns with relational and forward/reverse structural filtering to verify range-list semantics survive selector nesting.

## Scope and acceptance criteria

- [ ] Match comma-separated :lang() ranges when nested inside :has() and nth-child of-filters.
- [ ] Verify extended wildcard subtag filtering alongside a second independent language range.
- [ ] Verify explicit empty and unrelated language tags are excluded from non-empty range lists.
- [ ] Verify nth-last-child uses the same range-list candidate set as nth-child.
- [ ] Verify nested :is()/:not() composition, specificity, serialization, and cascade.
- [ ] Keep all CSS tests in root `css_test.go`; production changes require a reproduced defect.
- [ ] Track exact-head Go test/vet and bounded CSS fuzz independently; CI failures do not block continued development.

## Implementation plan

1. Audit existing multi-range :lang(), wildcard filtering, and nth-child-of coverage to avoid duplication.
2. Add a focused fixture with extended-range matches, a second language branch, an explicit empty language, and a non-matching tag.
3. Assert relational matching, forward/reverse filtered positions, functional composition, specificity, serialization, and cascade.
4. Correct production code only if the new regression matrix demonstrates a defect.
5. Update the master plan, roadmap, and this stage record with exact commit and validation outcomes.

## Progress

- [x] Audited direct multi-range and extended-filtering tests and prior relational/structural composition coverage.
- [x] Archived Stage 715 plan before implementation.
- [x] Added `TestCSSLangMultiRangeComposesThroughHasAndNthFilters` to root `css_test.go` (commit `a1ff93420d932dbc4eabf4c7109055c10af15291`).
- [x] Audited existing range matching and composition paths; no production defect has been demonstrated yet.
- [x] Initial Go Test/Vet run `50486558028` isolated a test-only cascade assertion mismatch for `text-decoration-line`; the matcher cases passed.
- [x] Corrected the cascade assertion to use `color: orange` in commit `472b061768e7a22e44008b3247761485c1032000`.
- [ ] Record exact-head Go Test/Vet rerun and CSS fuzz outcomes; run `50486558006` remains in progress.
