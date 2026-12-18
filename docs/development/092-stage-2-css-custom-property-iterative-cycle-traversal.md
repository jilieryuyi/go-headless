# Stage 092 — Iterative CSS custom-property cycle traversal

## Goal

Make custom-property dependency-cycle analysis safe for long dependency chains and strengthen its fuzz and performance coverage.

## Findings

Stage 091 correctly identified cycles with depth-first search, but used recursive Go calls. A stylesheet can contain a long acyclic chain of custom-property references; recursion makes traversal stack depth proportional to the chain length even though the graph algorithm itself needs only linear auxiliary storage.

## Changes

- Replace recursive DFS with an explicit frame stack while preserving three-state visitation and cycle-member marking.
- Keep references inside fallback arguments in the dependency graph.
- Add a long-chain regression with 12,000 properties, checking both the acyclic case and a cycle closed at the tail.
- Add `FuzzCSSCustomPropertyCycleGraph` with bounded generated dependency graphs and deterministic-result assertions.
- Add `BenchmarkCSSCustomPropertyCycleGraph` for a representative 512-node cycle.
- Keep all CSS regression, fuzz, and benchmark tests in root `css_test.go`.

## Verification

- Stage 092 exact-head `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, macOS, and Windows are pending.
- The fuzz target has deterministic seed coverage in normal `go test`; extended fuzz campaigns and benchmark measurements are not claimed unless separately run.

## Scope

This stage changes traversal mechanics and validation coverage, not the supported CSS token grammar or cycle semantics established in Stage 091.
