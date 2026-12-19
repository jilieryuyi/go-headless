# Stage 619 — Namespace-aware nth-child functional filters

**Status: IMPLEMENTED; VALIDATION PENDING**

## Changes
- Added TestCSSNthChildNamespaceAwareFunctionalFiltersRoundTrip in root css_test.go.
- Covered namespace-qualified attributes inside nested :is() and :where() filters used by :nth-child().
- Exercised the same namespace-aware nth-child filter nested inside :has().
- Asserted sibling matching, namespace propagation, specificity (including :where() zero specificity), and computed-style cascade.
- Serialized each selector and verified the matching behavior survives parse/serialize/parse.
- No production change was required; the stage adds integration coverage.

## Validation
- Test commit: a2b9d8fee243a79622753bd90f0a34382ccf4b10.
- Exact-head Go/CSS Fuzz runs: pending inspection.
- CI failure or queue delay does not block Stage 620.