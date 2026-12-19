# Stage 763 — CSS `:dir(auto)` dynamic element replacement and subtree candidate continuity

**Status: IMPLEMENTED — verification pending**

## Context
Stages 761–762 cover text-node and comment-node structure. This increment focuses on replacing complete element candidates while preserving or changing their DOM position: the auto-direction host must derive direction from the current eligible subtree, not stale references to removed nodes.

## Acceptance criteria
- [ ] Parse an auto-direction host with a first neutral wrapper and a later LTR wrapper; verify LTR.
- [x] Replace the neutral wrapper with a new RTL wrapper at the same position; verify RTL.
- [x] Remove the RTL wrapper and verify the later LTR wrapper takes over.
- [x] Replace the later LTR wrapper with a neutral wrapper; verify default LTR when no strong candidates remain.
- [x] Insert a new RTL wrapper before the neutral wrapper and verify RTL.
- [x] Move that RTL wrapper under a valid nested `dir=ltr` boundary; verify the outer host skips it.
- [x] Change the nested boundary to invalid and verify the RTL candidate participates again.
- [x] Verify `:dir()`, `:is()`, `:not()`, and ancestor `:has()` after replacements and moves.
- [ ] Keep tests in root `css_test.go`; modify production code only for a reproduced mismatch.
- [ ] Track Go Test/Vet and CSS fuzz independently; CI failure/delay must not stop later stages.

## Implementation plan
1. Archive this plan before code changes.
2. Add a focused element replacement / stale candidate regression using existing DOM operations.
3. Update master plan and roadmap.
4. Record exact-head Go Test/Vet and CSS fuzz when available.

## Progress
- [x] Plan archived before implementation.
- [x] Add element replacement / subtree continuity regression in test commit `78e55fe52000d644a7c1bb21513605c574a135d8`.
- [ ] Go Test/Vet [50499161352](https://github.com/jilieryuyi/go-headless/actions/runs/50499161352) queued; CSS fuzz [50499161232](https://github.com/jilieryuyi/go-headless/actions/runs/50499161232) queued.
