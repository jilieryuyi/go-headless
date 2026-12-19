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
- [ ] Add and validate delimiter round-trip cases.
- [ ] Fix serialization only if a demonstrated regression exists.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 601.

## Acceptance
- Escaped commas in identifiers do not split selector lists.
- Commas and parentheses inside quoted values remain literal.
- Nested selector-list branch counts and matching remain stable after round trips.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
