# Stage 627 — CSS An+B sign and whitespace normalization

**Status: PLANNED**

## Goal
Verify valid An+B syntax variants normalize consistently when signs and optional whitespace appear in their permitted positions, without changing structural matching or specificity.

## Plan
- [ ] Add colocated regression tests in root `css_test.go`.
- [ ] Cover omitted/explicit coefficients (`n`, `+n`, `-n`) and signed offsets.
- [ ] Cover whitespace around the An+B sign/offset boundary.
- [ ] Cover zero coefficients and integer-only formulas.
- [ ] Assert matching, canonical serialization, specificity, and computed-style cascade.
- [ ] Inspect exact-head Go/vet/CSS Fuzz CI; CI failures or queue delays do not block Stage 628.

## Validation policy
CI failures and queue delays are recorded but do not block continued development.
