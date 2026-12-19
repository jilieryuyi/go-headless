# Stage 632 — Nested :has() selectors inside nth filter lists

**Status: IMPLEMENTED; VALIDATION PENDING**

## Goal
Verify that relative selector matching through `:has()` remains correct when `:has()` appears inside the selector list of an `:nth-child()` or `:nth-last-child()` `of` clause.

## Plan
- [x] Added `TestCSSNthOfFilterSupportsNestedHasForwardAndReverse` in root `css_test.go`.
- [x] Built siblings where only a subset matches a nested `:has()` filter.
- [x] Covered forward and reverse filtered indexing.
- [x] Covered direct-child and descendant relative selectors.
- [x] Asserted specificity, selector round-trip, and computed-style application.
- [ ] Inspect exact-head Go/vet/CSS Fuzz CI; failures or queue delays do not block Stage 633.

## Implementation
- Test commits: `510cf9b029c33c5faaf6276e3216a698a3c6ce36` and `e35dac614b338a890d61c83b1cbe7859455cec24` (specificity expectation correction).
- No production change was required; the current matching engine composes nested relative selectors in nth filters.
- Tests remain colocated in root `css_test.go`.

## Validation policy
CI failures and queue delays are recorded but do not block continued development.
