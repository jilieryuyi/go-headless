# Stage 603 — Attribute invalid UTF-8 handling

## Goal
Verify malformed UTF-8 in selector source fails safely and valid escaped replacement-rune values/names retain consistent matching semantics.

## Scope
- Invalid UTF-8 byte sequences in attribute selector names and quoted values.
- Valid CSS escapes resolving to U+FFFD.
- Parse/serialize/parse behavior and panic resistance.
- Keep tests in root `css_test.go`; production changes require a demonstrated invalid-UTF8 regression.

## Progress
- [x] Reviewed selector parsing and serialization behavior for invalid UTF-8 and replacement runes.
- [x] Archived this plan before implementation.
- [ ] Add and validate malformed-source and replacement-rune cases.
- [ ] Fix parser behavior only if a demonstrated regression exists.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 604.

## Acceptance
- Invalid UTF-8 input does not panic or produce corrupted selector state.
- Valid replacement-rune escapes match expected attribute values.
- Serialization preserves valid escaped replacement-rune semantics.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
