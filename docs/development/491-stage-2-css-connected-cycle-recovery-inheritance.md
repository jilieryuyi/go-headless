# Stage 491 — Verify recovery propagation across connected cycle components and inheritance

## Goal

Exercise computed custom-property recovery when multiple strongly connected components are connected by one-way dependency edges, with dependent fallback chains, inherited values, and a descendant-local override. Ensure each cyclic component recovers from its inherited value independently and successful recovered values propagate without contaminating sibling or overridden descendants.

## Planned changes

- Build a stylesheet with two distinct two-node cycles connected by a one-way edge from the first component into the second.
- Add custom properties that depend on each cycle through external fallbacks, then add another layer that depends on those recovered properties.
- Verify inherited baseline values, computed values on the cycle-bearing element, descendant propagation, and an independent local override.
- Keep the regression test in root `css_test.go`; change `css.go` only if observed computed values contradict the established semantics.
- Record exact-head Go and CSS Fuzz CI separately; continue to Stage 492 regardless of queue or failure.

## Progress

- [x] Added `TestCSSConnectedCycleComponentsRecoverAndPropagateThroughInheritance` in root `css_test.go`.
- [x] Covered two two-node cycles joined by a one-way dependency edge, with external fallback recovery and a second dependent property.
- [x] Asserted inherited baseline values, descendant propagation, local override isolation, and an unrelated inherited source.
- [x] No production mismatch was demonstrated; `css.go` remains unchanged.
- [ ] Focused/full tests and vet not independently run in this environment.
- [ ] Exact implementation/test head `c92f3fedd2123d25732fe36740dea17c86f674ae`: Go [50433135282](https://github.com/jilieryuyi/go-headless/actions/runs/50433135282) queued; CSS fuzz [50433135193](https://github.com/jilieryuyi/go-headless/actions/runs/50433135193) queued.

## Status

IMPLEMENTED; VALIDATION PENDING.
