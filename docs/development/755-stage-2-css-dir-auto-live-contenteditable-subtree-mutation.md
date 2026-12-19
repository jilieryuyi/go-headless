# Stage 755 — CSS `:dir(auto)` live contenteditable subtree mutation

**Status: PLAN ARCHIVED — implementation in progress**

## Context
Existing coverage tests contenteditable inheritance and functional selectors, but live directionality mutation within an editable host has not been specifically exercised. This increment verifies dynamic text/subtree changes under a `contenteditable` element carrying `dir=auto`, and checks how that subtree contributes to an outer automatic-direction scan.

## Acceptance criteria
- [ ] Parse nested `dir=auto` outer and contenteditable hosts with neutral initial text; verify both initially resolve LTR.
- [ ] Dynamically append an RTL text node to the editable host; verify host and outer auto-direction ancestor update to RTL.
- [ ] Dynamically remove the RTL text node; verify both return to LTR.
- [ ] Insert a nested element with valid `dir=ltr` containing RTL text; verify it is a scan boundary for both auto-direction computations.
- [ ] Change that nested dir value to invalid and verify the RTL text participates in direction scanning.
- [ ] Move the RTL text-bearing subtree between the editable host and an outer sibling; verify direction recalculates after detach/append.
- [ ] Verify `:is()`, `:not()`, and ancestor `:has()` observe the updated direction.
- [ ] Keep tests in root `css_test.go`; modify production code only for a reproduced mismatch.
- [ ] Track Go Test/Vet and CSS fuzz independently; CI failure/delay must not stop later stages.

## Implementation plan
1. Archive this plan before code changes.
2. Add a focused DOM mutation regression for a contenteditable host.
3. Update master plan and roadmap.
4. Record exact-head CI results when available and continue.

## Progress
- [x] Plan archived before implementation.
- [ ] Add and run contenteditable subtree mutation regression.
- [ ] Record exact-head Go Test/Vet and CSS fuzz.
