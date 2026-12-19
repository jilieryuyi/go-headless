# Stage 631 — CSS nth argument normalization idempotence

**Status: PLANNED**

## Goal
Ensure canonical normalization of valid CSS nth arguments is idempotent, including comments, selector-list serialization, nested functions, and complex selector filters.

## Plan
- [ ] Add colocated regression tests in root `css_test.go`.
- [ ] Cover canonical An+B forms and whitespace/comment variants.
- [ ] Cover nested functional filters, quoted delimiters, and complex selector lists.
- [ ] Assert normalizing an already-normalized argument produces identical output.
- [ ] Add a focused fuzz target that checks normalization idempotence for every accepted input.
- [ ] Inspect exact-head Go/vet/CSS Fuzz CI; failures or queue delays do not block Stage 632.

## Validation policy
CI failures and queue delays are recorded but do not block continued development.
