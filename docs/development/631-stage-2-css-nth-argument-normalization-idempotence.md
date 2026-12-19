# Stage 631 — CSS nth argument normalization idempotence

**Status: IMPLEMENTED; VALIDATION PENDING**

## Goal
Ensure canonical normalization of valid CSS nth arguments is idempotent, including comments, selector-list serialization, nested functions, and complex selector filters.

## Plan
- [x] Added colocated regression tests in root `css_test.go`.
- [x] Covered canonical An+B forms and whitespace/comment variants.
- [x] Covered nested functional filters, quoted delimiters, and complex selector lists.
- [x] Asserted normalizing an already-normalized argument produces identical output.
- [x] Added `FuzzCSSNthArgumentNormalizationIdempotence` for accepted-input normalization stability.
- [ ] Inspect exact-head Go/vet/CSS Fuzz CI; failures or queue delays do not block Stage 632.

## Implementation
- Test commit: `0403990488580e5fb06a75412e33756181f06bd7`.
- No production change was required; this stage adds a deterministic invariant and fuzz target.
- Tests remain colocated in root `css_test.go`.

## Validation policy
CI failures and queue delays are recorded but do not block continued development.
