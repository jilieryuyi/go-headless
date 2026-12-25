# Stage 760 — CSS `:dir(auto)` deep descendant text mutation precedence

**Status: IMPLEMENTED — verification pending**

## Context
Stage 758 verifies text mutation among direct sibling candidates, and Stage 759 verifies cross-depth traversal and scan boundaries. This increment combines those dimensions: mutate strong/neutral text several wrapper levels below an auto-direction host while preserving the tree shape, and verify the ancestor recomputes the earliest eligible strong direction.

## Acceptance criteria
- [ ] Parse an outer `dir=auto` host with a deeply nested neutral-first candidate and a later LTR candidate.
- [x] Verify the later LTR candidate determines the initial direction.
- [x] Mutate the deep text node to RTL and verify the ancestor switches to RTL.
- [x] Mutate the same deep node to neutral and verify the later LTR candidate takes over again.
- [x] Mutate the deep node to LTR and verify it wins by preorder over the later candidate.
- [x] Mutate the later candidate to RTL while the deep first candidate is neutral; verify RTL fallback.
- [x] Verify `:dir()`, `:is()`, `:not()`, and ancestor `:has()` after meaningful mutations.
- [ ] Keep tests in root `css_test.go`; modify production code only for a reproduced mismatch.
- [ ] Track Go Test/Vet and CSS fuzz independently; CI failure/delay must not stop later stages.

## Implementation plan
1. Archive this plan before code changes.
2. Add one focused deep-descendant text mutation regression.
3. Update master plan and roadmap.
4. Record exact-head Go Test/Vet and CSS fuzz when available.

## Progress
- [x] Plan archived before implementation.
- [x] Add deep-descendant text mutation regression in test commit `7ef61cf7e0e44c0740d5696c2b89fb4c7e467cf7`.
- [ ] Go Test/Vet [50498599954](https://github.com/jilieryuyi/go-headless/actions/runs/50498599954) queued; CSS fuzz [50498599941](https://github.com/jilieryuyi/go-headless/actions/runs/50498599941) queued.
