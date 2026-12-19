# Stage 625 — Explicit no-namespace of-type sibling indexing

**Status: PLANNED**

## Goal
Cover explicit no-namespace type selectors (`|name`) in of-type structural pseudo-classes, ensuring namespace-qualified siblings with the same local name are excluded from the sibling index.

## Plan
- [ ] Add colocated tests in root `css_test.go`.
- [ ] Mix no-namespace, SVG, and MathML elements with identical local names.
- [ ] Cover forward and reverse of-type indexing, including a nested `:has()` selector.
- [ ] Assert matching, specificity, parse/serialize/parse stability, and computed style.
- [ ] Inspect exact-head Go and CSS Fuzz CI; record failures without blocking Stage 626.

## Validation policy
CI failures and queue delays do not block continued development.
