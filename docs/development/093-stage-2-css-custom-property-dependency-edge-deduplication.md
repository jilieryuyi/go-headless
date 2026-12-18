# Stage 093 — Deduplicate CSS custom-property dependency edges

## Goal

Reduce dependency-graph size and traversal work when custom-property declarations repeatedly reference the same names or reference properties that are not declared.

## Findings

Cycle detection depends on graph reachability, not on the number of times an edge appears. Repeated `var()` references to one declared custom property therefore add no semantic information. References to names absent from the computed custom-property set cannot participate in a cycle.

## Changes

- Filter missing custom-property targets while building the dependency graph.
- Deduplicate repeated edges per source property while preserving first-seen order.
- Avoid allocating a per-property deduplication map when a declaration contains at most one parsed reference.
- Preserve the iterative DFS and existing fallback/cycle semantics.
- Add regressions for repeated references, missing targets, and real cycles with duplicate edges.
- Add a repeated-edge benchmark with 512 properties and 32 references per declaration.
- Keep all CSS tests and benchmarks in root `css_test.go`.

## Verification

- Stage 093 exact-head `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, macOS, and Windows are pending.

## Scope

This stage optimizes the graph representation only. It does not change CSS parsing, variable substitution, fallback semantics, or the supported custom-property name grammar.
