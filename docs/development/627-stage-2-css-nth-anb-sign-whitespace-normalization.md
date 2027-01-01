# Stage 627 — CSS An+B sign and whitespace normalization

**Status: IMPLEMENTED; VALIDATION PENDING**

## Goal
Verify valid An+B syntax variants normalize consistently when signs and optional whitespace appear in their permitted positions, without changing structural matching or specificity.

## Plan
- [x] Added `TestCSSNthAnBSignWhitespaceNormalization` in root `css_test.go`.
- [x] Covered omitted/explicit coefficients (`n`, `+n`, `-n`) and signed offsets.
- [x] Covered whitespace around positive and negative An+B offset boundaries.
- [x] Covered zero coefficients and integer-only formulas.
- [x] Asserted matching, canonical serialization, specificity, and computed-style cascade.
- [ ] Inspect exact-head Go/vet/CSS Fuzz CI; CI failures or queue delays do not block Stage 628.

## Implementation
- Test commit: `89ccb34f5c6d7ba12dc875fbf5830dfaca7fd1c6`.
- No production change was needed; current normalization handles the covered valid forms.
- Tests remain colocated in root `css_test.go`.

## Validation policy
CI failures and queue delays are recorded but do not block continued development.
