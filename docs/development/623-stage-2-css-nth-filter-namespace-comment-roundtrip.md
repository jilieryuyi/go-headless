# Stage 623 — Namespace comments in nth-child filters

## Goal
Verify CSS comment removal preserves namespace-qualified attribute selector token boundaries inside `nth-child()` and `nth-last-child()` `of` filters.

## Scope
- Comments adjacent to namespace separators.
- Comment-like text inside quoted attribute values.
- Direct nth filters and nested `:has()` relative matching.
- Sibling filtering, specificity, and computed-style cascade invariance.
- Keep tests in root `css_test.go`; production changes require a demonstrated regression.

## Progress
- [x] Plan archived before implementation.
- [x] Added `TestCSSNthFilterNamespaceCommentRoundTrip` in root `css_test.go`.
- [x] Verified comments around `|` preserve namespace-qualified attribute matching.
- [x] Verified quoted comment-like text remains literal.
- [x] Verified sibling indices, matching, specificity, and cascade after serialization.
- [x] No production defect was demonstrated; this stage adds regression coverage.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI; failures or queue delays do not block later stages.

## Acceptance
- Comments are removed only where CSS tokenization requires.
- Namespace-qualified attributes retain their URI binding through nth-filter serialization.
- Quoted comment-like value text remains unchanged.
- Sibling filtering, specificity, and computed-style winners remain stable.

## Status
IMPLEMENTED; VALIDATION PENDING.

Test coverage commit: `f75300b73a171c28fa2b88bea0cbb831971ddcf6`.
