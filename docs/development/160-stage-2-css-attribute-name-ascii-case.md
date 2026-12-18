# Stage 160 — CSS attribute-name ASCII case matching

## Goal

Audit HTML attribute-name matching for the CSS attribute selector implementation. HTML attribute names are ASCII case-insensitive; non-ASCII code points must not be folded into ASCII letters through Unicode-wide case equivalence.

## Plan

1. Add direct matcher regressions for ASCII case variants and Unicode lookalikes (including Kelvin sign versus ASCII K).
2. Reproduce the behavior against manually constructed DOM nodes so parser normalization cannot hide the matcher contract.
3. If reproduced, replace Unicode-wide name folding with ASCII-only case folding and retain case-sensitive attribute values unless the selector has the `i` flag.
4. Keep all CSS tests in root `css_test.go`; validate and record CI independently without blocking later stages.

## Progress

- [x] Inspected `parseCSSAttributeSelector` and `matchesCSSAttributeSelector`; attribute names currently use `strings.EqualFold`, which applies Unicode case folding.
- [ ] Add regression tests for ASCII and non-ASCII attribute names in root `css_test.go`.
- [ ] Fix the matcher only if the regression reproduces the incorrect Unicode fold.
- [ ] Run full tests/vet, cross-platform CI, and bounded CSS Fuzz; record exact-head evidence.

## Test organization

Keep all CSS tests in the existing root `css_test.go`.
