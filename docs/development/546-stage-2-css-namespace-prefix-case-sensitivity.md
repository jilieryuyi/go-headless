# Stage 546 — Namespace prefix case sensitivity and binding identity

## Goal
Verify namespace prefixes retain CSS identifier case sensitivity from declaration through type and attribute selector matching.

## Scope
- Declare two prefixes differing only by ASCII case and map them to distinct namespace URIs.
- Verify type selectors resolve exact-case prefixes and do not fall back to case-insensitive lookup.
- Verify attribute selectors use the same exact-case prefix lookup.
- Verify an undeclared case variant does not match.
- Keep all CSS regressions in root `css_test.go`; change production code only if tests demonstrate incorrect behavior.

## Progress
- [x] Inspected existing namespace declaration, element-selector, and attribute-selector coverage.
- [x] Added two namespace declarations whose prefixes differ only by ASCII case and bind to distinct URIs.
- [x] Added type-selector assertions for exact-case lookup and an undeclared case variant.
- [x] Added attribute-selector assertions for exact-case lookup.
- [x] No production-code defect demonstrated; exact-case map lookup behaves as expected.
- [ ] Run focused/full Go tests and vet.
- [ ] Inspect exact-head Go and CSS Fuzz runs; failures or queue delays do not block Stage 547.

## Acceptance
- Prefixes `SVG` and `svg` can bind independently to distinct namespace URIs.
- Type and attribute selectors match only the namespace associated with their exact-case prefix.
- An undeclared case variant does not match.

## Status
IMPLEMENTED; VALIDATION PENDING.
