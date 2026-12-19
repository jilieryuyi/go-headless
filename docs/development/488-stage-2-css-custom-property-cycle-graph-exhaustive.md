# Stage 488 — Exhaustively verify small custom-property dependency graphs

## Goal

Validate the directed-cycle detector against an independent reachability oracle over every directed graph on three named custom properties. This checks self-loops, disconnected components, one-way links between cycles, tails entering cycles, and cross edges without relying on hand-picked traversal order.

## Planned changes

- Enumerate all 512 directed graphs over three nodes, including self-edges and the empty graph.
- Encode each graph as custom-property `var()` references and invoke `findCSSCustomPropertyCycles`.
- Independently determine whether each node belongs to a directed cycle by checking whether one of its outgoing neighbors can reach it.
- Compare exact cycle membership for every node and graph; include stable failure diagnostics with graph mask and node name.
- Keep the test in root `css_test.go`; modify `css.go` only if the exhaustive oracle finds a mismatch.
- Record validation and exact-head CI independently; CI does not block Stage 489.

## Progress

- [ ] Add exhaustive three-node directed graph coverage.
- [ ] Compare cycle membership against an independent reachability oracle.
- [ ] Fix any demonstrated production defect.
- [ ] Record validation and exact-head CI.

## Status

PLANNED.
