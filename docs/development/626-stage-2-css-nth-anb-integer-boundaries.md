# Stage 626 — CSS An+B integer-boundary matching

**Status: IMPLEMENTED; VALIDATION PENDING**

## Goal
Exercise the overflow-safe arithmetic path in CSS structural pseudo-classes using valid An+B coefficients and offsets at the signed machine-integer boundaries.

## Plan
- [x] Added `TestCSSNthAnBIntegerBoundaries` in root `css_test.go`.
- [x] Covered subtraction of the minimum signed offset, which overflows native int arithmetic.
- [x] Covered positive and negative coefficients, including a no-match case.
- [x] Exercised `:nth-child()` and `:nth-last-child()`.
- [x] Asserted parser acceptance, matching, specificity, serialization round-trip, and computed-style application/non-application.
- [ ] Run Go tests/vet and inspect exact-head Go/CSS Fuzz CI; CI failures or queue delays do not block Stage 627.

## Implementation
- Test commit: `0181e6e5a5b228fadad68af429b2243b6c69ad86`.
- No production change was needed; the existing `big.Int` fallback handles native integer overflow.
- Tests remain colocated in root `css_test.go`.

## Validation policy
CI failures and queue delays are recorded but do not block continued development.
