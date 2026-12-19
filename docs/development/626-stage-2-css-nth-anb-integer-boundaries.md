# Stage 626 — CSS An+B integer-boundary matching

**Status: PLANNED**

## Goal
Exercise the overflow-safe arithmetic path in CSS structural pseudo-classes using valid An+B coefficients and offsets at the signed machine-integer boundaries.

## Plan
- [ ] Add colocated regression tests in root `css_test.go`.
- [ ] Cover minimum signed offset subtraction that overflows native int arithmetic.
- [ ] Cover positive and negative coefficients, including a no-match case.
- [ ] Exercise forward and reverse structural indexing.
- [ ] Assert parser acceptance, matching, specificity, serialization round-trip, and computed-style cascade.
- [ ] Run Go tests/vet and inspect exact-head Go/CSS Fuzz CI; CI failures or queue delays do not block Stage 627.

## Validation policy
CI failures and queue delays are recorded but do not block continued development.
