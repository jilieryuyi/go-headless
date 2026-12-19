# Stage 581 — Attribute operator round-trip

## Goal
Verify canonical attribute selector serialization preserves operator tokens, quoted values, and optional matching flags across parse/serialize/parse cycles.

## Scope
- `~=`, `|=`, `^=`, `$=`, and `*=` operators.
- `i` and `s` flags.
- Empty-value edge cases remain rejected or non-matching as appropriate.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed attribute operator serialization and matching flag normalization.
- [x] Archived this plan before implementation.
- [ ] Add and validate operator round-trip cases.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 582.

## Acceptance
- Canonical serialization reparses to equivalent operator and flag semantics.
- Matching outcomes remain stable across round trips.
- Empty-value edge cases retain their current behavior.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
