# Stage 487 — Stress custom-property cycle graph traversal on long chains

## Goal

Strengthen regression coverage for the iterative custom-property dependency-graph traversal. A long acyclic prefix feeding a large strongly connected cycle must not overflow the call stack, misclassify prefix nodes as cycle members, or omit any member of the cycle.

## Planned changes

- Add a deterministic graph-level test with 2,048 custom properties: an acyclic prefix leading into a cycle that begins at a known index.
- Assert every node in the cycle is marked, every prefix node is not marked, and an unrelated component remains isolated.
- Include repeated references and a missing reference in selected values to verify edge deduplication and missing-target filtering do not alter cycle membership.
- Keep the test in root `css_test.go` beside the CSS implementation.
- Change production code only if the stress case exposes a concrete traversal defect.
- Record focused/full tests, vet, and exact-head CI independently; CI does not block Stage 488.

## Progress

- [ ] Add deterministic long-chain/cycle graph stress coverage.
- [ ] Verify exact cycle membership, prefix exclusion, and disconnected component isolation.
- [ ] Fix any demonstrated traversal defect.
- [ ] Record validation and exact-head CI.

## Status

PLANNED.
