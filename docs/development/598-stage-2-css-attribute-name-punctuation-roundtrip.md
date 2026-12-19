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
- [x] Added `TestCSSAttributeNamePunctuationRoundTrip` in root `css_test.go` for digit-leading names and names containing brackets, parentheses, dots, hashes, and colons.
- [x] Asserted matching and one class-level specificity component after canonical serialization/reparsing.
- [x] No new encoder defect demonstrated; the Stage 591 identifier-position escaping fix handles these cases.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 599.

## Acceptance
- Canonical encoding escapes all code points invalid at the identifier position.
- Reparsed selectors match the original attribute names.
- Specificity remains one class-level component for each attribute selector.

## Status
IMPLEMENTED; VALIDATION PENDING.


## CI snapshot
- Go [50452643613](https://github.com/jilieryuyi/go-headless/actions/runs/50452643613): queued.
- CSS relative-selector Fuzz [50452643589](https://github.com/jilieryuyi/go-headless/actions/runs/50452643589): queued.
- Exact-head validation remains pending; CI delay does not block Stage 599.
