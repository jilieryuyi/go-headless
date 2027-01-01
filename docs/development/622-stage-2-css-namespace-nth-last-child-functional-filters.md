# Stage 622 — Namespace-aware :nth-last-child() functional filters

**Status: IMPLEMENTED; VALIDATION PENDING**

## Goal
Verify namespace bindings survive nested forgiving selector filters inside `:nth-last-child(An+B of S)`, including when reverse sibling matching is evaluated through `:has()`.

## Changes
- Added `TestCSSNamespaceNthLastChildFunctionalFilterRoundTrip` in root `css_test.go`.
- Covers a namespace-qualified `:where([xlink|href])` filter in direct `:nth-last-child()` matching.
- Covers a namespace-qualified `:is([xlink|href])` filter nested inside `:has()`.
- Uses a mixed sibling sequence to ensure only matching namespaced elements participate in reverse indexing.
- Asserts exact specificity, matching after parse/serialize/parse, and computed-style cascade.
- No production change was made; the increment adds integration regression coverage.

## Files
- `css_test.go` — CSS tests remain colocated in the root module.

## Validation
- Test commit: `3bf5329d64bae329be59b2b8fa8a5b23fff7e7a8`.
- Exact-head Go tests/vet and CSS Fuzz status: pending inspection.
- No local Go test success is claimed.
- CI failure or queue delay does not block Stage 623.

## Handoff
Continue with another bounded selector grammar or matching edge while exact-head CI runs.


## CI snapshot
- Test commit: `3bf5329d64bae329be59b2b8fa8a5b23fff7e7a8`.
- Go [50456959657](https://github.com/jilieryuyi/go-headless/actions/runs/50456959657): queued.
- CSS relative-selector Fuzz [50456959647](https://github.com/jilieryuyi/go-headless/actions/runs/50456959647): in progress.
- Latest branch Go [50457009298](https://github.com/jilieryuyi/go-headless/actions/runs/50457009298): queued.
- Local Go tests and `go vet` unavailable because the container could not resolve `github.com`. CI queue delays do not block Stage 623.
