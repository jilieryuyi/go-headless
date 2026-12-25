# Stage 623 — Wildcard and empty namespace nth-child filters

**Status: IMPLEMENTED; GO TESTS/VET PASSED; CSS FUZZ PENDING**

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

## CI follow-up — test selector correction

- CI exposed that the original test used `:is(*|href)` and `:is(|href)`, which are type selectors, not namespaced attribute selectors.
- Corrected the fixtures to `:is([*|href])` and `:is([|href])` so they actually test wildcard/empty-namespace attributes.
- Correction commit: `52b3842b1a58f7f0b56df3103ded3171b196b249`.
- The previous Go CI failure was a test-fixture syntax issue; exact-head rerun is pending.


## Validation update

- Go test and `go vet` passed on Ubuntu, Windows, and macOS in cumulative commit `52b3842b1a58f7f0b56df3103ded3171b196b249`; this commit includes this stage's tests and subsequent CSS test additions through Stage 634.
- CSS relative-selector fuzz workflow for that commit was still running at the last status check; no pass is claimed yet.
