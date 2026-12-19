# Stage 756 — nested contenteditable `:dir(auto)` host reparenting

**Status: IMPLEMENTED — verification pending**

## Context
Stage 755 covers mutations inside one editable host and moving a direction-bearing subtree between that host and an outer sibling. This increment focuses on nested editing hosts: moving text-bearing descendants between nested `contenteditable` hosts whose own `dir=auto` values create independent directionality contexts.

## Acceptance criteria
- [ ] Parse an outer auto-direction editable host containing a nested auto-direction editable host and neutral text.
- [x] Insert RTL text into the nested host and verify nested host and outer host direction.
- [x] Move the RTL text node from nested host to outer host; verify both direction contexts update independently.
- [x] Add a valid `dir=ltr` boundary inside the outer host, move RTL text beneath it, and verify outer scan excludes that subtree.
- [x] Change boundary dir to invalid and verify outer direction incorporates the moved text.
- [x] Remove the boundary and verify direction remains correct after reparenting.
- [x] Verify `:dir()`, `:is()`, `:not()`, and ancestor `:has()` matching after each meaningful move.
- [ ] Keep tests in root `css_test.go`; modify production code only for a reproduced mismatch.
- [ ] Track Go Test/Vet and CSS fuzz independently; CI failure/delay must not stop later stages.

## Implementation plan
1. Archive this plan before code changes.
2. Add a focused nested-editing-host reparenting regression.
3. Update master plan and roadmap.
4. Record exact-head Go Test/Vet and CSS fuzz when available.

## Progress
- [x] Plan archived before implementation.
- [x] Add nested editing host reparenting regression in test commit `a6732356dcf7e4b9fcb3c8babceff1f3d1e314f9`.
- [ ] Go Test/Vet [50497545829](https://github.com/jilieryuyi/go-headless/actions/runs/50497545829) queued; CSS fuzz [50497545862](https://github.com/jilieryuyi/go-headless/actions/runs/50497545862) queued.
