# Stage 492 — Verify custom-property cycle detection is independent of graph construction order

## Goal

Strengthen the CSS custom-property dependency graph regression suite by proving that cycle membership is invariant under different property insertion orders and dependency-reference orders. This guards against accidental dependence on Go map iteration, traversal start order, or edge construction order.

## Planned changes

- Construct a fixed directed dependency graph containing a cyclic strongly connected component, an acyclic prefix, an outgoing dependent node, and a disconnected self-loop.
- Enumerate all property insertion permutations and reverse/rotate dependency reference order where applicable.
- Compare every result from `findCSSCustomPropertyCycles` with a small independent reachability oracle.
- Keep all regression coverage beside `css.go` in root `css_test.go`; modify production code only if a reproducible mismatch is found.
- Record exact-head Go and CSS Fuzz CI independently; continue to Stage 493 regardless of queue or failure.

## Progress

- [x] Reviewed Stage 491 implementation, roadmap, and existing graph-oracle tests.
- [x] Added `TestCSSCustomPropertyCycleGraphOrderInvariantAcrossInsertionAndEdgeOrders` to root `css_test.go`; covers all 120 property insertion permutations and both orders of the multi-edge dependency list.
- [x] Investigated pre-fix Go CI failures: the prior active-path back-edge detector missed SCC members reached through already-completed cross-edge targets; the existing exhaustive four-node graph oracle exposed this.
- [x] Replaced the detector with iterative Kosaraju SCC decomposition using forward/reverse graphs, preserving stack safety for long graphs.
- [ ] Re-run focused/full Go tests and vet on the post-fix exact head; pre-fix Go run [50433302455](https://github.com/jilieryuyi/go-headless/actions/runs/50433302455) failed on Ubuntu/Windows in the existing exhaustive four-node oracle and a pre-existing computed-style expectation. The fix is committed; post-fix validation is pending.
- [ ] Record exact-head CI results without treating pending/failing CI as a development gate.

## Status

IMPLEMENTED; VALIDATION PENDING.
