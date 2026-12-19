# Stage 630 — Filtered nth-child indexing with non-element siblings

**Status: PLANNED**

## Goal
Verify that filtered structural sibling indexing counts only element siblings that match the `of` selector list, ignoring comments and text nodes in both forward and reverse directions.

## Plan
- [ ] Add colocated regression tests in root `css_test.go`.
- [ ] Build mixed text/comment/element sibling fixtures with eligible and ineligible elements.
- [ ] Cover `:nth-child(... of ...)` and `:nth-last-child(... of ...)` with nested functional filters.
- [ ] Assert non-matching elements and non-element nodes do not affect filtered positions.
- [ ] Verify selector round-trip, specificity, and computed-style application.
- [ ] Inspect exact-head Go/vet/CSS Fuzz CI; failures or queue delays do not block Stage 631.

## Validation policy
CI failures and queue delays are recorded but do not block continued development.
