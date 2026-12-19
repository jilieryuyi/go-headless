# Stage 749 — CSS `:dir(auto)` nested element insertion and removal

**Status: IMPLEMENTED — Go Test/Vet passed; CSS fuzz in progress**

## Context
Stage 748 covers direct text-node insertion and first-strong reordering. This increment checks that dynamically inserted and removed element subtrees participate in the same recursive first-strong scan, with direction inherited by existing descendants.

## Acceptance criteria
- [x] Append a nested element subtree containing RTL text; verify ancestor and inherited descendant become RTL.
- [x] Insert an earlier nested element containing LTR text; verify tree-order first-strong selection becomes LTR.
- [x] Remove the earlier subtree; verify RTL returns.
- [x] Remove the RTL subtree; verify neutral fallback returns to LTR.
- [ ] Keep tests in root `css_test.go`; production changes only for a reproduced defect.
- [ ] Track Go Test/Vet and CSS fuzz independently; do not wait for Stage 748 CI to proceed.

## Implementation plan
1. Archive this plan before code changes.
2. Add one focused nested-element mutation regression to root `css_test.go`.
3. Update the master plan and roadmap; record CI independently.

## Progress
- [x] Plan archived before implementation.
- [x] Add nested-element structural mutation regression in commit `6ebce210f9c939026c0326306ea84bbd098f08ab`.
- [ ] Record exact-head Go Test/Vet and CSS fuzz.
