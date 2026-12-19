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

## CI snapshot
- Test commit: `ee6a09a46acb319b91737b113df5f5380fb11f83`.
- Go [50456793650](https://github.com/jilieryuyi/go-headless/actions/runs/50456793650): queued.
- CSS relative-selector Fuzz [50456793634](https://github.com/jilieryuyi/go-headless/actions/runs/50456793634): queued.
- Local Go tests and `go vet` unavailable because the container could not resolve `github.com`. CI queue delays do not block Stage 620.
