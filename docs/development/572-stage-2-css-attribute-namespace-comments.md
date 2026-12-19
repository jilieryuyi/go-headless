# Stage 572 — Attribute namespace selector comments

## Goal
Verify comment removal preserves CSS attribute namespace selector semantics, including escaped namespace prefixes and wildcard/empty namespace forms.

## Scope
- Comments adjacent to namespace separators (`|`) do not corrupt token boundaries.
- Escaped namespace prefixes remain identifiers, not comment delimiters.
- Wildcard and empty namespace matching retain their intended behavior.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed attribute namespace parsing and comment normalization from Stages 565–567.
- [x] Archived this plan before implementation.
- [ ] Add and validate namespace/comment regression cases.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 573.

## Acceptance
- Comment adjacency does not change namespace tokenization.
- Escaped prefixes are decoded correctly.
- Wildcard and empty namespace selectors retain their semantics.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
