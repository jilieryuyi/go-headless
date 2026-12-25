# Stage 589 — Wildcard/empty namespace attribute cascade

## Goal
Verify wildcard (`*|`) and empty (`|`) namespace attribute selectors preserve matching and cascade behavior when the same local attribute name exists in multiple namespaces.

## Scope
- Wildcard namespace selectors match attributes in any namespace.
- Empty namespace selectors match only unnamespaced attributes.
- Named namespace selectors remain isolated to their declared namespace.
- Compare specificity and cascade winners when multiple attributes share a local name.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed wildcard and empty namespace attribute matching behavior.
- [x] Added `TestCSSWildcardAndEmptyAttributeNamespaceCascade` to root `css_test.go`.
- [x] Covered wildcard matching across unnamespaced and multiple namespaced attributes with the same local name.
- [x] Covered empty/unprefixed namespace matching only the unnamespaced attribute and rejecting namespaced-only nodes.
- [x] Covered named namespace isolation and equal specificity across wildcard, empty, and named attribute selectors.
- [x] Asserted computed-style winners and confirmed all attribute namespace forms contribute one class-level specificity component.
- [x] Test commits: `bb2c2eb6c38b131d96857771b34f460aed2d9e34` and follow-up cleanup `f8991bc65bf172a4247a8f7e44c9ad71e105d7bc`.
- [x] Exact-head Go [50451284596](https://github.com/jilieryuyi/go-headless/actions/runs/50451284596) and CSS relative-selector Fuzz [50451284664](https://github.com/jilieryuyi/go-headless/actions/runs/50451284664) queued.
- [ ] Record CI completion and local focused/full Go tests plus vet when an execution environment is available. CI failures/queue delays do not block Stage 590.

## Acceptance
- `*|name` matches attributes in any namespace.
- `|name` and unprefixed `[name]` match only unnamespaced attributes.
- Named namespace selectors remain isolated to their declared namespace.
- Namespace prefixes do not change attribute specificity.
- Cascade winners reflect matching, specificity, and source order.

## Status
REGRESSION TESTS COMMITTED; EXACT-HEAD CI QUEUED; LOCAL TEST/VET NOT RUN.


## CI snapshot
- Go [50451284596](https://github.com/jilieryuyi/go-headless/actions/runs/50451284596): queued.
- CSS relative-selector Fuzz [50451284664](https://github.com/jilieryuyi/go-headless/actions/runs/50451284664): queued.
- Exact-head validation remains pending; CI delay does not block Stage 590.
