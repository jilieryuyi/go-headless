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
- [ ] Add colocated nth-filter namespace/comment round-trip tests.
- [ ] Verify comments around `|` do not alter namespace binding.
- [ ] Verify quoted comment-like text remains literal.
- [ ] Verify sibling indices, matching, specificity, and cascade after serialization.
- [ ] Correct production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI; failures or queue delays do not block Stage 624.

## Acceptance
- Comments are removed only where CSS tokenization requires.
- Namespace-qualified attributes retain their URI binding through nth-filter serialization.
- Quoted comment-like value text remains unchanged.
- Sibling filtering, specificity, and computed-style winners remain stable.

## Status
PLANNED.
