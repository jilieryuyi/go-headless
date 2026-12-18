# Stage 163 — CSS !important ASCII keyword matching

## Goal

CSS keyword matching is ASCII case-insensitive. Ensure the trailing `!important` annotation follows CSS ASCII case-insensitive keyword matching and rejects non-ASCII lookalikes.

## Plan

1. Add direct table-driven tests for valid ASCII case variants, whitespace, and Unicode lookalikes.
2. Characterize ASCII case variants, whitespace handling, and Unicode lookalike rejection in `findCSSImportantSuffix`.
3. Replace Unicode-wide folding with ASCII-only folding.
4. Verify declaration parsing preserves importance ordering and does not strip invalid lookalike suffixes as valid annotations.
5. Keep CSS tests in root `css_test.go`; record exact-head test/vet/Fuzz evidence. CI queue/failure does not block subsequent stages.

## Progress

- [x] Audited `findCSSImportantSuffix`; it currently uses `strings.EqualFold` for the keyword comparison.
- [x] Add table-driven tests for ASCII variants, whitespace, and Unicode lookalikes in root `css_test.go` (initial test commit `b646ec5c`; declaration-level coverage `067a77e1`).
- [x] Align keyword matching with CSS ASCII-only folding and verify declaration parsing retains Unicode-lookalike text without marking it important (production commit `a2dbc347`).
- [ ] Exact-head Go tests/vet and bounded CSS Fuzz pending; workflow runs `50256289693`, `50256289764`, `50256257899`, and `50256257814` are queued. CI does not block the next increment.
