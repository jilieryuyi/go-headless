# Stage 598 — Attribute name punctuation round-trips

## Goal
Verify canonical attribute-name encoding can serialize every decoded attribute name back into a valid CSS identifier, including punctuation and non-identifier initial characters.

## Scope
- Attribute names beginning with digits.
- Names containing brackets, parentheses, dots, hashes, and colons.
- Parse/serialize/parse matching and specificity stability.
- Keep tests in root `css_test.go`; production changes require a demonstrated round-trip regression.

## Progress
- [x] Reviewed `encodeCSSAttributeName` handling for punctuation and identifier-start rules.
- [x] Archived this plan before implementation.
- [ ] Add and validate punctuation/name-start round-trip cases.
- [ ] Fix serialization only if a demonstrated regression exists.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 599.

## Acceptance
- Canonical encoding escapes all code points invalid at the identifier position.
- Reparsed selectors match the original attribute names.
- Specificity remains one class-level component for each attribute selector.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
