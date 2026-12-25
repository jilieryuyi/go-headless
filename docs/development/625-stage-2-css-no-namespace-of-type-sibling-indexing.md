# Stage 625 — Explicit no-namespace of-type sibling indexing

**Status: IMPLEMENTED; VALIDATION PENDING**

## Goal
Cover explicit no-namespace type selectors (`|name`) in of-type structural pseudo-classes, ensuring namespace-qualified siblings with the same local name are excluded from the sibling index.

## Plan
- [x] Added `TestCSSNoNamespaceNthOfTypeSiblingIndex` in root `css_test.go`.
- [x] Mixed no-namespace, SVG, and MathML elements with identical local names.
- [x] Covered forward and reverse of-type indexing, including nested `:has()`.
- [x] Asserted matching, specificity, parse/serialize/parse stability, and computed style.
- [ ] Inspect exact-head Go and CSS Fuzz CI; record failures without blocking Stage 626.

## Implementation
- Test commit: `ca2cde2ece47abb4745651681fb7d4ff7128bb9f`.
- Tests remain colocated in root `css_test.go`; no production change was needed.

## Validation policy
CI failures and queue delays do not block continued development.
