# Stage 620 — :nth-last-child() :where() filter specificity

**Status: IMPLEMENTED; VALIDATION PENDING**

## Goal
Verify a `:where()` selector nested in an `:nth-last-child(An+B of S)` filter contributes zero argument specificity while reverse sibling counting considers only elements matching the filter.

## Changes
- Added `TestCSSNthLastChildWhereFilterKeepsZeroSpecificity` in root `css_test.go`.
- Uses a mixed sibling sequence where a non-matching element must not participate in the filtered index.
- Verifies `:nth-last-child(2 of :where(.valid, .other))` selects the second matching sibling from the end.
- Asserts specificity is exactly the `:nth-last-child()` pseudo-class contribution; `:where()` contributes zero.
- Serializes and reparses the selector, then rechecks reverse matching and specificity.
- Verifies computed-style cascade.
- No production code change was made; the stage adds regression coverage.

## Files
- `css_test.go` — CSS tests remain colocated in the root module.

## Validation
- Test commit: `9e70f603bba91bb565035759b20d072b2f938531`.
- Exact-head Go tests/vet and CSS Fuzz status: pending inspection.
- No local Go test success is claimed.
- CI failure or queue delay does not block Stage 621.

## Handoff
Continue with the next independent CSS selector edge case while exact-head CI runs.


## CI snapshot
- Test commit: `9e70f603bba91bb565035759b20d072b2f938531`.
- Go [50456718824](https://github.com/jilieryuyi/go-headless/actions/runs/50456718824): queued.
- CSS relative-selector Fuzz [50456718814](https://github.com/jilieryuyi/go-headless/actions/runs/50456718814): in progress at last refresh.
- Local Go tests and `go vet` unavailable because the container could not resolve `github.com`. CI queue delays do not block Stage 621.
