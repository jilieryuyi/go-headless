# Stage 094 — Skip empty and sparse CSS custom-property graphs

## Goal

Reduce cycle-analysis allocations and traversal work for computed styles with many custom properties but few or no declared-property dependencies.

## Findings

The cycle detector previously allocated traversal maps and initialized DFS frames for every custom property, including declarations with no `var()` references and references only to undeclared names. Such nodes cannot participate in a dependency cycle unless they have an edge to another declared custom property.

## Changes

- Return immediately for an empty custom-property set.
- Build the adjacency map lazily and retain only edges whose targets are declared custom properties.
- Return without allocating DFS state when no graph edges remain.
- Start DFS only from properties with outgoing edges; every member of a directed cycle necessarily has an outgoing edge, so this preserves cycle detection.
- Size traversal state from the number of adjacency-list entries rather than all custom properties.
- Add regressions for empty, edge-free, sparse acyclic, and sparse cyclic graphs.
- Add 2,048-property benchmarks for no-reference and sparse-reference workloads.
- Keep CSS tests and benchmarks together in root `css_test.go`.

## Verification

- Stage 094 exact-head `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` passed on Ubuntu, macOS, and Windows (Run 50209682434).

## Scope

This stage changes only cycle-graph construction and traversal scope. It preserves the existing cycle membership and fallback semantics.
