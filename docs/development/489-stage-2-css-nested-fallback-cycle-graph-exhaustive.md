# Stage 489 — Exhaustively verify nested fallback dependency edges

## Goal

Extend the exhaustive cycle-graph oracle to dependency references nested inside `var()` fallback arguments. Every one of the 512 three-node directed graphs is encoded with a missing outer reference and a nested target reference, alternating comment-elided and escaped function identifiers. The cycle detector must include nested edges while ignoring missing outer targets.

## Planned changes

- Enumerate all 512 directed graphs over three custom properties.
- Encode each directed edge as `var(--missing, v/**/ar(--target))` or an escaped/comment-elided equivalent.
- Compare exact cycle membership with an independent reachability oracle built from the generated adjacency matrix.
- Assert missing outer references do not create phantom edges and nested fallback edges are not omitted.
- Keep the test in root `css_test.go`; change production code only if a mismatch is found.
- Record validation and exact-head CI independently; CI does not block Stage 490.

## Progress

- [x] Added `TestCSSNestedFallbackCycleGraphMatchesExhaustiveReachabilityOracle`, enumerating all 512 directed graphs over three custom properties.
- [x] Encoded each edge as a missing outer reference with a nested fallback target; alternated `v/**/ar` and escaped/comment-elided `v\\61/**/r` identifiers.
- [x] Compared exact cycle membership for every node against an independent breadth-first reachability oracle; no mismatch was exposed, so production code remains unchanged.
- [ ] Focused/full tests and vet not independently run in this environment.
- [ ] Exact implementation/test head `ec8382bfb84f8a6e8799ed7dd564d6d6064bab62`: Go [50432656944](https://github.com/jilieryuyi/go-headless/actions/runs/50432656944) queued; CSS fuzz [50432656922](https://github.com/jilieryuyi/go-headless/actions/runs/50432656922) queued.

## Status

IMPLEMENTED; VALIDATION PENDING.
