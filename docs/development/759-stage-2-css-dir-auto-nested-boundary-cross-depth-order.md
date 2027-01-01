# Stage 759 — nested directionality scan boundaries and cross-depth first-strong order

**Status: IMPLEMENTED — verification pending**

## Context
Stages 757–758 cover sibling reorder and candidate text mutation at one level. This increment checks preorder scanning across several nested wrapper levels and verifies that valid `dir` boundaries at different depths exclude their descendants from an ancestor's scan while each automatic-direction descendant still resolves its own content.

## Acceptance criteria
- [ ] Parse an outer `dir=auto` element containing nested neutral wrappers, a nested `dir=auto` host with RTL text, and a later LTR candidate.
- [x] Verify the outer scan skips the nested automatic-direction host and chooses the later eligible LTR candidate, while the nested host resolves RTL independently.
- [x] Change the nested host's `dir` to invalid and verify its RTL descendant participates in the outer scan according to preorder.
- [x] Restore a valid direction boundary on an intermediate wrapper and verify its entire subtree is excluded from the outer scan.
- [x] Remove that boundary and verify the first eligible strong text at the deeper level takes precedence.
- [x] Move the nested direction boundary after the LTR candidate and verify first-strong order follows the new cross-depth DOM order.
- [x] Verify `:dir()`, `:is()`, `:not()`, and ancestor `:has()` after boundary and reparent mutations.
- [ ] Keep tests in root `css_test.go`; modify production code only for a reproduced mismatch.
- [ ] Track Go Test/Vet and CSS fuzz independently; CI failure/delay must not stop later stages.

## Implementation plan
1. Archive this plan before code changes.
2. Add one focused nested-boundary/cross-depth preorder regression.
3. Update master plan and roadmap.
4. Record exact-head Go Test/Vet and CSS fuzz when available.

## Progress
- [x] Plan archived before implementation.
- [x] Add nested boundary / cross-depth order regression in test commit `2495312f2c5afb096a129a53f362638df0385da6`.
- [ ] Go Test/Vet [50498459369](https://github.com/jilieryuyi/go-headless/actions/runs/50498459369) queued; CSS fuzz [50498459393](https://github.com/jilieryuyi/go-headless/actions/runs/50498459393) queued.
