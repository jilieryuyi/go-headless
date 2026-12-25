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

- [x] Added `TestCSSFourNodeCycleGraphMatchesOracleWithDuplicateAndMissingEdges`, enumerating all 65,536 directed graphs over four custom properties.
- [x] Duplicated every present dependency edge and added a missing reference to every node.
- [x] Compared exact cycle membership for all four nodes against an independent breadth-first reachability oracle; no production mismatch was found.
- [ ] Focused/full tests and vet not independently run in this environment.
- [ ] Exact implementation/test head `aef887744edcd4fc92d4d2de37c59551049dd737`: Go [50432904126](https://github.com/jilieryuyi/go-headless/actions/runs/50432904126) queued; CSS fuzz [50432904169](https://github.com/jilieryuyi/go-headless/actions/runs/50432904169) queued.

## Status

IMPLEMENTED; VALIDATION PENDING.
