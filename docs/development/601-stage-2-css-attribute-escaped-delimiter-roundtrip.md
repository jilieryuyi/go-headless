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
- [x] Added `TestCSSAttributeEscapedDelimiterRoundTrip` in root `css_test.go` for escaped `]`, `)`, and quotes in attribute names, escaped delimiters/backslashes in quoted values, and malformed trailing escapes.
- [x] Asserted original and serialized/reparsed selectors preserve matching; malformed trailing escapes fail closed.
- [x] No new delimiter serialization defect demonstrated.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 602.

## Acceptance
- Escaped delimiters remain part of attribute names/values.
- Serialized selectors reparse with identical branch structure and matching.
- Malformed trailing escapes fail closed.

## Status
IMPLEMENTED; VALIDATION PENDING.


## CI snapshot
- Go [50453383799](https://github.com/jilieryuyi/go-headless/actions/runs/50453383799): queued.
- CSS relative-selector Fuzz [50453383619](https://github.com/jilieryuyi/go-headless/actions/runs/50453383619): in progress.
- Exact-head validation remains pending; CI delay does not block Stage 602.
