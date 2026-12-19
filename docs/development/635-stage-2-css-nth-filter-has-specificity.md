# Stage 635 — Maximum specificity of :has() branches inside nth filters

**Status: PLANNED**

## Goal
Verify a nested `:has()` filter contributes the maximum specificity of its relative selector list to the containing nth-child selector, including non-matching branches.

## Plan
- [ ] Add colocated regression tests in root `css_test.go`.
- [ ] Use a matching low-specificity `:has()` branch alongside a non-matching ID branch.
- [ ] Assert the nth-filter selector matches the target and wins the expected cascade by maximum specificity.
- [ ] Cover selector specificity directly and after serialization round-trip.
- [ ] Inspect exact-head Go/vet/CSS Fuzz CI; failures or queue delays do not block Stage 636.

## Validation policy
CI failures and queue delays are recorded but do not block continued development.
