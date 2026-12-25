# Stage 624 — Default and wildcard namespace of-type selectors

**Status: IMPLEMENTED; VALIDATION PENDING**

## Goal
Verify default-namespace and wildcard-namespace type selectors interact correctly with `:nth-of-type()` and `:nth-last-of-type()`, while sibling indexing remains scoped to the candidate element's expanded type.

## Plan
- [x] Added `TestCSSDefaultAndWildcardNamespaceNthOfType` in root `css_test.go`.
- [x] Covered `*|rect` with mixed SVG/MathML siblings sharing the local name.
- [x] Covered unprefixed type selectors under a default `@namespace` declaration.
- [x] Exercised reverse indexing through nested `:has()`.
- [x] Asserted matching, specificity, parse/serialize/parse stability, and computed style.
- [ ] Inspect exact-head Go and CSS Fuzz CI; record results without blocking Stage 625.

## Implementation
- Test commit: `60f2df615e964cf9a7967d31f1b9718f718fa65e`.
- Tests remain colocated in root `css_test.go`; no production change was needed.

## Follow-up
- Corrected the wildcard namespace test fixture to omit an unnecessary namespace declaration; `*|rect` is self-contained.
- Follow-up test commit: `8eb2f4610733891c94658b59261788de9d6f9b7a`.

## Validation policy
CI failures and queue delays do not block continued development.
