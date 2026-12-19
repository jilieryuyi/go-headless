# Stage 462 — Deep CSS custom-property dependency chains

## Goal

Protect custom-property dependency graph traversal against deep acyclic chains and verify that a long chain resolves to its terminal value without being misclassified as a cycle.

## Planned changes

- Audit the explicit-stack DFS in `findCSSCustomPropertyCycles` and recursive value substitution in `resolveCSSVariablesWithCycle`.
- Add a generated stylesheet with a long acyclic chain of custom properties ending in a concrete value.
- Assert the first and intermediate properties resolve correctly and the ordinary-property consumer receives the terminal value.
- Add a long chain with a terminal missing reference and fallback to verify invalid propagation and recovery do not become false cycles.
- Keep tests in root `css_test.go`; modify `css.go` only if a focused regression demonstrates a defect.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 463.

## Progress

- [x] Audit `findCSSCustomPropertyCycles`: it uses an explicit DFS frame stack; `resolveCSSVariablesWithCycle` recursively substitutes values and shares cycle state.
- [x] Add `TestCSSDeepCustomPropertyDependencyChains` in root `css_test.go`, generating 256-node acyclic chains ending in a concrete value and in a missing-reference fallback.
- [x] No implementation change indicated by the audit; the explicit-stack graph walk and current substitution handled the designed boundary at source-review level.
- [ ] Focused/full tests and `go vet` not independently executable through the available GitHub connector; awaiting GitHub Actions.
- [x] Corrected test-head `91644f9c4e5143706295b74a726fed2d13e25ded` (uses established color values): CSS has relative-selector fuzz queued [50428036766](https://github.com/jilieryuyi/go-headless/actions/runs/50428036766); Go queued [50428036787](https://github.com/jilieryuyi/go-headless/actions/runs/50428036787).

## Status

IMPLEMENTED; VALIDATION PENDING.
