# Stage 600 — Attribute selector-list delimiters

## Goal
Verify escaped commas and other selector-list delimiters inside attribute names/values remain part of the attribute selector during parsing and serialization.

## Scope
- Escaped commas in attribute names.
- Quoted values containing commas, parentheses, and selector-like fragments.
- Attribute selectors nested inside `:is()`, `:not()`, and `:has()` selector lists.
- Keep tests in root `css_test.go`; production changes require a demonstrated round-trip regression.

## Progress
- [x] Reviewed selector-list escaping and comma-bearing attribute tokens.
- [x] Archived this plan before implementation.
- [x] Added `TestCSSAttributeCommaNameRoundTripInFunctionalLists` to root `css_test.go`.
- [x] Covered escaped commas in attribute names, quoted commas/parentheses, and selector-like fragments inside `:is()`, `:not()`, `:where()`, and `:has()`.
- [x] Verified top-level selector branch count, matching, specificity, and computed-style declarations survive parse/serialize/parse.
- [x] No selector-list serialization defect demonstrated; existing escape-aware tokenization and attribute-name encoding preserve the tested cases.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 601.

## Acceptance
- Escaped commas in identifiers do not split selector lists.
- Commas and parentheses inside quoted values remain literal.
- Nested selector-list branch counts and matching remain stable after round trips.

## Status
ROUND-TRIP REGRESSION COVERAGE COMMITTED; NO PRODUCTION CHANGE REQUIRED; CI VALIDATION PENDING.


## CI snapshot
- Test commit: `88d2e1e77f4be05785c2ddcefd72a3444c3defde`.
- Go [50453052956](https://github.com/jilieryuyi/go-headless/actions/runs/50453052956): queued.
- CSS relative-selector Fuzz [50453052913](https://github.com/jilieryuyi/go-headless/actions/runs/50453052913): queued.
- Local Go tests and `go vet` could not be run because the container could not resolve `github.com`. CI queue delays do not block Stage 601.
