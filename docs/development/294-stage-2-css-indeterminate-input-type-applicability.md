# Stage 294 — Indeterminate pseudo-class input-type applicability

## Goal

Verify that `:indeterminate` applies only to supported static states: progress elements without a value attribute and named radio groups with no checked member. Other input types—including missing, empty, and unknown type fallbacks—must not match.

## Plan and progress

- [x] Audit the `:indeterminate` matcher and existing progress/radio-group coverage.
- [x] Add an input-type applicability matrix to the colocated `css_checked_state_test.go`.
- [x] Cover unchecked named radio groups, checked groups, checkbox/text/hidden controls, missing/empty/unknown type fallback, and determinate/indeterminate progress.
- [ ] Run focused and full CGO-disabled Go tests and `go vet`.
- [ ] Record exact-head cross-platform CI results independently; CI does not block the next increment.

## Scope

Static markup state only. Runtime checkbox indeterminacy and script-driven radio state changes remain out of scope.

## Status

COLOCATED REGRESSION TEST COMMITTED; LOCAL TEST/VET AND EXACT-HEAD CI VALIDATION PENDING. No CI success is claimed.
