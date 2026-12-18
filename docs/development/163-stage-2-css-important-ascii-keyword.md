# Stage 163 — CSS !important ASCII keyword matching

## Goal

CSS keyword matching is ASCII case-insensitive. Ensure the trailing `!important` annotation accepts ASCII case variants but does not accept Unicode characters that Unicode case folding equates with ASCII letters.

## Plan

1. Add direct table-driven tests for valid ASCII case variants, whitespace, and Unicode lookalikes.
2. Reproduce the current `strings.EqualFold` behavior in `findCSSImportantSuffix`.
3. Replace Unicode-wide folding with ASCII-only folding.
4. Verify declaration parsing preserves importance ordering and does not strip invalid lookalike suffixes as valid annotations.
5. Keep CSS tests in root `css_test.go`; record exact-head test/vet/Fuzz evidence. CI queue/failure does not block subsequent stages.

## Progress

- [x] Audited `findCSSImportantSuffix`; it currently uses `strings.EqualFold` for the keyword comparison.
- [ ] Add regression coverage for ASCII variants and Unicode dotless-i lookalikes in root `css_test.go`.
- [ ] Fix keyword matching with ASCII-only folding and verify declaration/cascade behavior.
- [ ] Run full tests/vet and bounded CSS Fuzz; record platform results independently.
