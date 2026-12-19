# Stage 624 — Default and wildcard namespace of-type selectors

**Status: PLANNED**

## Goal
Verify default-namespace and wildcard-namespace type selectors interact correctly with `:nth-of-type()` and `:nth-last-of-type()`, while sibling indexing remains scoped to the candidate element's expanded type.

## Plan
- [ ] Add colocated tests in root `css_test.go`.
- [ ] Cover `*|rect` matching with mixed SVG/MathML siblings sharing the local name.
- [ ] Cover unprefixed type selectors under a default `@namespace` declaration.
- [ ] Exercise reverse indexing through nested `:has()`.
- [ ] Assert matching, specificity, parse/serialize/parse stability, and computed style.
- [ ] Inspect exact-head Go and CSS Fuzz CI; record results without blocking Stage 625.

## Validation policy
CI failures and queue delays do not block continued development.
