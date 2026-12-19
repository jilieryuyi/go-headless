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
- [ ] Add root `css_test.go` regressions for fallback-only cycles, nested fallback references, acyclic controls, and document-level recovery.
- [ ] Fix any demonstrated implementation defect and run focused Go tests where execution is available.
- [ ] Record exact-head Go CI and CSS fuzz outcomes separately; CI failure or delay does not block Stage 408.

## Status

PLANNED.
