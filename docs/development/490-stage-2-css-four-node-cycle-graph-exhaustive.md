# Stage 490 — Exhaustively verify four-node graphs with duplicate and missing edges

## Goal

Expand the independent cycle-membership oracle to all 65,536 directed graphs over four custom properties. Encode each present edge more than once and add missing references, ensuring dependency deduplication and missing-target filtering preserve exact strongly connected cycle membership across multiple components, shared tails, and cross edges.

## Planned changes

- Enumerate all 2^16 directed graphs over four named custom properties, including self-loops.
- Emit each valid edge twice in the source value and include a unique missing `var()` reference for every node.
- Build an independent adjacency matrix from the graph mask and use reachability to decide whether each node belongs to a directed cycle.
- Compare exact membership for every node and graph; report mask, node, and adjacency on mismatch.
- Keep coverage in root `css_test.go`; change `css.go` only if the oracle exposes a defect.
- Record focused/full tests, vet, and exact-head CI independently; CI does not block Stage 491.

## Progress

- [ ] Add exhaustive four-node graph coverage (65,536 graphs).
- [ ] Verify duplicate-edge deduplication and missing-target filtering.
- [ ] Compare exact cycle membership against the independent reachability oracle.
- [ ] Fix any demonstrated production defect.
- [ ] Record validation and exact-head CI.

## Status

PLANNED.
