# Stage 634 — Sibling-relative :has() inside nth filter lists

**Status: PLANNED**

## Goal
Verify relative sibling combinators inside `:has()` continue to work when the `:has()` selector is itself part of an nth-child `of` filter list.

## Plan
- [ ] Add colocated regression tests in root `css_test.go`.
- [ ] Cover adjacent-sibling (`+`) and general-sibling (`~`) relative selectors.
- [ ] Verify forward and reverse filtered indices over candidates matching nested sibling-relative `:has()`.
- [ ] Assert non-matching candidates, specificity, selector round-trip, and computed-style application.
- [ ] Inspect exact-head Go/vet/CSS Fuzz CI; failures or queue delays do not block Stage 635.

## Validation policy
CI failures and queue delays are recorded but do not block continued development.
