# Stage 597 — Namespace alias round-trips

## Goal
Verify attribute selector serialization preserves namespace URI identity when source selectors use different prefixes bound to the same namespace URI.

## Scope
- Multiple `@namespace` aliases bound to one URI.
- Aliases used inside `:is()`, `:not()`, nth-child `of`, and `:has()`.
- Escaped local names and canonical serialization.
- Keep tests in root `css_test.go`; production changes require a demonstrated round-trip regression.

## Progress
- [x] Reviewed nested namespace binding serialization and escaped local names.
- [x] Archived this plan before implementation.
- [ ] Add and validate multiple-alias round-trip cases.
- [ ] Fix serialization only if a demonstrated defect exists.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 598.

## Acceptance
- Different aliases bound to the same URI remain semantically equivalent.
- Canonical serialization may normalize prefixes only if the resulting namespace binding is preserved.
- Matching, specificity, and computed-style results remain stable.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
