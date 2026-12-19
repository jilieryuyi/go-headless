# Stage 633 — Namespace context in nested :has() nth filters

**Status: PLANNED**

## Goal
Verify namespace bindings survive the complete evaluation chain when a namespace-qualified `:has()` selector is nested inside an nth-child `of` filter.

## Plan
- [ ] Add colocated regression tests in root `css_test.go`.
- [ ] Build mixed SVG/MathML sibling trees with namespace-qualified descendants.
- [ ] Cover forward and reverse filtered indexing using nested namespace-qualified `:has()`.
- [ ] Assert namespace isolation, selector specificity, serialization round-trip, and computed style.
- [ ] Inspect exact-head Go/vet/CSS Fuzz CI; failures or queue delays do not block Stage 634.

## Validation policy
CI failures and queue delays are recorded but do not block continued development.
