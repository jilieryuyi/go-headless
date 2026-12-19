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

- [ ] Add connected-cycle-component recovery and propagation coverage.
- [ ] Verify inherited recovery values and descendant-local override isolation.
- [ ] Verify dependent fallback chains and unrelated inherited properties.
- [ ] Fix any demonstrated production defect.
- [ ] Record validation and exact-head CI.

## Status

PLANNED.
