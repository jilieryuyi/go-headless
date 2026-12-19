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

- [ ] Add exhaustive nested-fallback graph coverage.
- [ ] Verify nested dependency discovery and missing-target filtering against the oracle.
- [ ] Fix any demonstrated production defect.
- [ ] Record validation and exact-head CI.

## Status

PLANNED.
