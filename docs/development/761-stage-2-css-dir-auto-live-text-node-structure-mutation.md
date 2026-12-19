# Stage 761 — CSS `:dir(auto)` live text-node insertion, removal, and replacement

**Status: IMPLEMENTED — verification pending**

## Context
Stages 757–760 cover sibling ordering and text mutation while preserving much of the existing tree shape. This increment exercises structural text-node changes inside an automatic-direction host: insertion, removal, replacement, empty text nodes, and multiple neutral nodes must preserve first-strong preorder semantics.

## Acceptance criteria
- [ ] Start with an auto-direction host whose first child is neutral and whose later candidate is LTR; verify LTR.
- [x] Insert an RTL text node before the LTR candidate; verify the host switches to RTL.
- [x] Remove the inserted RTL text node; verify LTR is restored.
- [x] Replace the original neutral text node with an RTL text node; verify RTL.
- [x] Replace it with an empty text node followed by multiple neutral text nodes; verify the later LTR candidate wins.
- [x] Insert a new LTR text node before the existing later RTL candidate; verify first-strong preorder selects LTR.
- [x] Remove all strong text candidates; verify default LTR.
- [x] Verify `:dir()`, `:is()`, `:not()`, and ancestor `:has()` after structural mutations.
- [ ] Keep tests in root `css_test.go`; modify production code only for a reproduced mismatch.
- [ ] Track Go Test/Vet and CSS fuzz independently; CI failure/delay must not stop later stages.

## Implementation plan
1. Archive this plan before code changes.
2. Add a focused text-node structure mutation regression using existing DOM operations.
3. Update master plan and roadmap.
4. Record exact-head Go Test/Vet and CSS fuzz when available.

## Progress
- [x] Plan archived before implementation.
- [x] Add text-node insertion/removal/replacement regression in test commit `a0cb74b2e08bad53582e2fee18870d4b9c054c58`.
- [ ] Go Test/Vet [50498868397](https://github.com/jilieryuyi/go-headless/actions/runs/50498868397) queued; CSS fuzz [50498868407](https://github.com/jilieryuyi/go-headless/actions/runs/50498868407) queued.
