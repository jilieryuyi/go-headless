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
- [x] Added `TestCSSAttributeValueEscapesAndMatchingFlags` in root `css_test.go` for escaped plus signs and literal comment-like content in quoted values.
- [x] Covered ASCII-insensitive `i` success, exact `s` success, and `s` mismatch failure.
- [x] No production change indicated; existing string escape decoding and flag matching satisfy these cases.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 576.

## Acceptance
- Escapes decode to the intended attribute value.
- Comment-like text in strings remains literal.
- `i` performs ASCII-insensitive matching; `s` remains case-sensitive.

## Status
IMPLEMENTED; VALIDATION PENDING.


## CI snapshot
- Go [50450038550](https://github.com/jilieryuyi/go-headless/actions/runs/50450038550): queued.
- CSS relative-selector Fuzz [50450038542](https://github.com/jilieryuyi/go-headless/actions/runs/50450038542): queued.
- Exact-head validation remains pending; CI delay does not block Stage 576.
