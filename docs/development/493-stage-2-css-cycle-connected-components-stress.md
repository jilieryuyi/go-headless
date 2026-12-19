# Stage 493 — Stress cycle classification across a long chain of connected components

## Goal

Exercise the custom-property dependency graph with hundreds of distinct strongly connected components connected in a one-way chain. Confirm every component is classified as cyclic while acyclic prefix/suffix nodes remain excluded, demonstrating that traversal handles many connected components without recursion-depth dependence or cross-component contamination.

## Planned changes

- Build 256 two-property cyclic components, each connected to the next by a one-way dependency edge.
- Add an acyclic prefix leading into the first component and an acyclic suffix leaving the last component.
- Assert exact cycle membership for every node.
- Keep the regression in root `css_test.go`; modify `css.go` only if the stress test demonstrates a defect.
- Record CI independently and continue to Stage 494 even if CI is queued or fails.

## Progress

- [x] Reviewed existing long-chain and exhaustive small-graph tests to avoid duplicating their coverage.
- [x] Added `TestCSSCustomPropertyCycleGraphFindsLongChainOfConnectedComponents` to root `css_test.go`; covers 256 two-node cycles and acyclic prefix/suffix nodes (514 properties total).
- [ ] Run focused/full Go tests and vet when execution is available.
- [ ] Record exact-head Go and CSS Fuzz CI status.

## Status

IMPLEMENTED; VALIDATION PENDING.
