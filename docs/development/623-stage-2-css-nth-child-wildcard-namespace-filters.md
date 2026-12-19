# Stage 623 — Wildcard and empty namespace nth-child filters

**Status: IMPLEMENTED; VALIDATION PENDING**

## Changes
- Added TestCSSNthChildWildcardAndEmptyNamespaceFiltersRoundTrip in root css_test.go.
- Covered *|href across named, empty, and other namespace attributes inside :is().
- Covered |href to select only the no-namespace attribute sibling.
- Exercised wildcard namespace filtering through :has() and :nth-child().
- Asserted matching, specificity, parse/serialize/parse stability, and computed-style cascade.
- No production change was required; this stage adds integration coverage.

## Validation
- Test commit: 5664a985da9d6bf66add3e2f7d30c679dcb36dfd.
- Exact-head Go/CSS Fuzz runs pending inspection.
- CI failures or queue delays do not block Stage 624.