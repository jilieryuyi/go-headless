# Stage 580 — Attribute selector round-trip normalization

## Goal
Verify attribute selector parse/serialize/parse cycles preserve escaped names, namespace prefixes, quoted values, and matching flags.

## Scope
- Escaped attribute-name delimiters and namespace prefixes.
- Quoted values with escaped delimiters and comment-like text.
- `i` and `s` matching flags.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed attribute selector normalization and serialization helpers.
- [x] Archived this plan before implementation.
- [ ] Add and validate round-trip stability cases.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 581.

## Acceptance
- Canonical serialization reparses to equivalent selector semantics.
- Escaped names, namespace prefixes, values, and flags are preserved.
- Matching and specificity remain stable across the round trip.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
