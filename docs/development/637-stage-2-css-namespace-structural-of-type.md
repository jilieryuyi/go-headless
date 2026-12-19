# Stage 637 — Namespace-aware first/last/only-of-type structural selectors

**Status: PLANNED**

## Goal
Verify the non-nth structural `of-type` pseudo-classes count siblings by both local element name and namespace, rather than merging HTML, SVG, and MathML elements that share a local name.

## Plan
- [ ] Add colocated regression tests in root `css_test.go`.
- [ ] Build interleaved HTML, SVG, and MathML siblings sharing the same local name.
- [ ] Assert `:first-of-type`, `:last-of-type`, and `:only-of-type` independently per namespace.
- [ ] Verify namespace-prefixed selectors, specificity, serialization round-trip, and computed-style application.
- [ ] Inspect exact-head Go/vet/CSS Fuzz CI; failures or queue delays do not block Stage 638.

## Validation policy
CI failures and queue delays are recorded but do not block continued development.
