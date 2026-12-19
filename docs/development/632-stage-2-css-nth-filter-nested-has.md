# Stage 632 — Nested :has() selectors inside nth filter lists

**Status: PLANNED**

## Goal
Verify that relative selector matching through `:has()` remains correct when `:has()` appears inside the selector list of an `:nth-child()` or `:nth-last-child()` `of` clause.

## Plan
- [ ] Add colocated regression tests in root `css_test.go`.
- [ ] Build siblings where only a subset matches a nested `:has()` filter.
- [ ] Cover forward and reverse filtered indexing.
- [ ] Cover nested relative selectors with direct-child and descendant relationships.
- [ ] Assert specificity, selector round-trip, and computed-style application.
- [ ] Inspect exact-head Go/vet/CSS Fuzz CI; failures or queue delays do not block Stage 633.

## Validation policy
CI failures and queue delays are recorded but do not block continued development.
