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

- [x] Added `TestCSSCustomPropertyCycleGraphMatchesExhaustiveReachabilityOracle`, enumerating all 512 directed graphs over three custom properties.
- [x] Compared every node's cycle membership against an independent breadth-first reachability oracle, covering self-loops, disconnected components, tails, and cross edges.
- [x] No mismatch was exposed; production code remains unchanged.
- [ ] Focused/full tests and vet not independently run in this environment.
- [ ] Go [50432565348](https://github.com/jilieryuyi/go-headless/actions/runs/50432565348) remains queued on exact implementation/test head `140908ba594c525b3ab35d9bc4990d80a1df2bdd`.
- [ ] CSS fuzz [50432565671](https://github.com/jilieryuyi/go-headless/actions/runs/50432565671) is in progress on that exact head.

## Status

IMPLEMENTED; VALIDATION PENDING.
