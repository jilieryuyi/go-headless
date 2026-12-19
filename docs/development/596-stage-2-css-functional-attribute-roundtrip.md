# Stage 596 — Functional attribute selector round-trips

## Goal
Verify attribute selector serialization preserves nested functional pseudo-class structure, namespace aliases, matching, specificity, and cascade behavior.

## Scope
- Attributes inside `:is()`, `:not()`, and `:where()`.
- Attributes inside nth-child `of` selector lists.
- Attributes inside `:has()` relative branches.
- Named and escaped namespace aliases plus literal-colon attribute names.
- Keep tests in root `css_test.go`; production changes require a demonstrated round-trip regression.

## Progress
- [x] Reviewed serialization of functional pseudo arguments containing attributes and namespace aliases.
- [x] Archived this plan before implementation.
- [ ] Add and validate nested functional round-trip cases.
- [ ] Verify matching, specificity, and computed style remain stable after serialization.
- [ ] Correct serialization only if a demonstrated regression exists.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 597.

## Acceptance
- Nested functional selector structure is preserved.
- Namespace aliases and escaped attribute names remain semantically equivalent.
- Specificity and computed-style cascade results do not change across round trips.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
