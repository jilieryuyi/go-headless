# Stage 407 — CSS custom-property fallback dependency-cycle integration

## Goal

Verify that custom-property dependency edges are collected from nested fallback arguments in the same way that variable substitution evaluates them, so a cycle reachable only through a fallback is still detected and invalidates every participating custom property.

## Planned changes

- Audit `cssCustomPropertyReferences`, `findCSSCustomPropertyCycles`, and `resolveCSSVariablesWithCycle` for agreement on nested fallback references.
- Add focused graph tests for cycles whose only edge occurs in a fallback argument, including nested `var()` calls and references inside simple blocks/functions.
- Verify acyclic fallback-only references are not marked as cycles and unrelated strongly connected components remain isolated.
- Add a document-level computed-style regression proving a fallback-only cycle invalidates the custom property while an outer use-site fallback can recover.
- Keep all CSS tests in root `css_test.go`; do not create a separate test file.
- Modify `css.go` only if a regression demonstrates a mismatch between dependency scanning and substitution.

## Progress

- [x] Confirmed the current `main` baseline at `e7b001723a9db614aedce0c978cbcf361ffc1b29`; Stage 406 is implemented with validation pending.
- [x] Inspected the resolver and existing tests: fallback references are intended dependency edges, but the new stage will exercise graph membership and computed-style integration specifically for fallback-only paths.
- [x] Add `TestCSSCustomPropertyCycleGraphIncludesFallbackOnlyEdges` in root `css_test.go` for nested fallback-only cycles, cycles inside simple blocks, acyclic fallback controls, and unrelated properties (`ad48c34`).
- [x] Add `TestCSSFallbackOnlyCustomPropertyCycleAllowsOuterUseSiteRecovery` in root `css_test.go` for computed-style recovery through an outer fallback and nested acyclic fallback substitution (`ad48c34`).
- [x] Existing dependency scanner, graph, and resolver paths align under these regression scenarios; no `css.go` change was justified by inspection.
- [ ] Go CI [50420297264](https://github.com/jilieryuyi/go-headless/actions/runs/50420297264) remains queued and CSS fuzz [50420297131](https://github.com/jilieryuyi/go-headless/actions/runs/50420297131) is in progress for `ad48c34`. Local Go tests/vet have not been run in this environment. CI does not block Stage 408.

## Status

IMPLEMENTED; VALIDATION PENDING.
