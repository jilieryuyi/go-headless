# Stage 628 — Reject malformed CSS An+B formulas

**Status: PLANNED**

## Goal
Add direct grammar regression coverage for malformed An+B expressions so invalid coefficients, signs, whitespace placement, and incomplete `of` clauses are rejected consistently.

## Plan
- [ ] Add colocated parser tests in root `css_test.go`.
- [ ] Cover missing coefficients/offsets and repeated or misplaced signs.
- [ ] Cover whitespace in forbidden positions within the An+B formula.
- [ ] Cover incomplete `of` selector clauses.
- [ ] Include valid neighboring cases to prevent over-rejection.
- [ ] Inspect exact-head Go/vet/CSS Fuzz CI; failures or queue delays do not block Stage 629.

## Validation policy
CI failures and queue delays are recorded but do not block continued development.
