# Stage 575 — Attribute value escapes and comments

## Goal
Verify CSS attribute value parsing preserves escaped and comment-like content while applying the optional ASCII-insensitive and case-sensitive flags correctly.

## Scope
- Escaped delimiters in quoted attribute values.
- Literal `/* ... */` text inside quoted values.
- Matching behavior with `i` and `s` flags.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed attribute value parsing, CSS string decoding, and matching flag handling.
- [x] Archived this plan before implementation.
- [ ] Add and validate escaped-value and comment-like string cases.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 576.

## Acceptance
- Escapes decode to the intended attribute value.
- Comment-like text in strings remains literal.
- `i` performs ASCII-insensitive matching; `s` remains case-sensitive.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
