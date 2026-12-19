# Stage 601 — Attribute escaped delimiter round-trips

## Goal
Verify escaped closing brackets, parentheses, and quotes in attribute names/values survive normalization and serialization without changing selector boundaries.

## Scope
- Escaped `]`, `)`, and quote characters in attribute names/values.
- Quoted values containing escaped quote and backslash sequences.
- Malformed trailing escapes remain invalid.
- Keep tests in root `css_test.go`; production changes require a demonstrated round-trip regression.

## Progress
- [x] Reviewed serializer handling for escaped delimiters and nested functional arguments.
- [x] Archived this plan before implementation.
- [ ] Add and validate escaped delimiter round-trip cases.
- [ ] Fix serialization only if a demonstrated regression exists.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 602.

## Acceptance
- Escaped delimiters remain part of attribute names/values.
- Serialized selectors reparse with identical branch structure and matching.
- Malformed trailing escapes fail closed.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
