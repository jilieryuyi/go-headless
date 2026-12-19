# Stage 467 — Cycles discovered inside nested CSS functions

## Goal

Verify that dependency graph extraction discovers var() references nested inside ordinary CSS functions and that cycles spanning different function wrappers invalidate only the participating custom properties.

## Planned changes

- Audit scanning behavior in `cssCustomPropertyReferences` when a var() call is nested inside functions such as `calc()` and `min()`.
- Add a two-node cycle where each custom-property reference is nested under a different ordinary function; verify inherited computed values are restored.
- Add an acyclic nested-function reference control and an ordinary-property consumer.
- Add a nested fallback within an ordinary function to ensure dependency traversal continues through both nesting layers.
- Keep tests in root `css_test.go`; modify `css.go` only if a focused regression demonstrates a defect.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 468.

## Progress

- [x] Audit `cssCustomPropertyReferences`: it advances through non-var function syntax byte-by-byte and recursively scans each discovered var() body, so nested ordinary-function wrappers do not stop dependency discovery.
- [x] Add `TestCSSCustomPropertyCyclesInsideNestedFunctions` in root `css_test.go`, covering a cycle across `calc()`/`min()`, a nested fallback reference inside `calc()`, and ordinary-property consumers.
- [x] No implementation change indicated by source audit; nested function contents are scanned for var() references.
- [ ] Focused/full tests and `go vet` not independently executable through the available GitHub connector; awaiting GitHub Actions.
- [x] Test commit `8126989e39213e41b66cb28c944d5aea9658e4b8` checked; workflow runs: Go queued [50428424105](https://github.com/jilieryuyi/go-headless/actions/runs/50428424105); CSS has relative-selector fuzz queued [50428423998](https://github.com/jilieryuyi/go-headless/actions/runs/50428423998).

## Status

IMPLEMENTED; VALIDATION PENDING.
