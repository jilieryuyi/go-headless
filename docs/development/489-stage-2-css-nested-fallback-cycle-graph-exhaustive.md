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
- [x] Initial CSS fuzz [50432656922](https://github.com/jilieryuyi/go-headless/actions/runs/50432656922) exposed a Go syntax error in the test's ordinary string literal (`v\\61/**/r` was not escaped for Go).
- [x] Corrected the Go string literal in follow-up commit `a0087236ae48812d272815339b8b30e0edb9cafa`; CSS source text now contains the intended CSS escape.
- [ ] Revalidation on corrected exact head: Go [50432835232](https://github.com/jilieryuyi/go-headless/actions/runs/50432835232) queued; CSS fuzz [50432835330](https://github.com/jilieryuyi/go-headless/actions/runs/50432835330) in progress.

## Status

IMPLEMENTED; VALIDATION PENDING.
