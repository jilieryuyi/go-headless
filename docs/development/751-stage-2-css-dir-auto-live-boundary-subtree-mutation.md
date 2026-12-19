# Stage 751 — CSS `:dir(auto)` live insertion/removal of directionality boundaries

**Status: PLAN ARCHIVED — implementation in progress**

## Context
Stages 748–750 verify dynamic content and composed-selector updates. This increment verifies that inserting/removing a subtree with a valid `dir` value changes the ancestor's first-strong scan boundary immediately, while invalid values do not create a boundary.

## Acceptance criteria
- [ ] Appending RTL content to a neutral `dir=auto` ancestor makes it RTL.
- [ ] Insert an earlier subtree with valid `dir=ltr` and RTL text; verify it is excluded from the ancestor scan and the ancestor returns to neutral LTR.
- [ ] Change that subtree's dir value to invalid; verify its RTL text participates in the ancestor scan.
- [ ] Restore a valid boundary and remove it; verify ancestor direction recalculates to RTL after removal.
- [ ] Verify inherited descendant `:dir()` and composed `:has()` match state at each transition.
- [ ] Keep regression in root `css_test.go`; production changes only for a reproduced mismatch.
- [ ] Track Go Test/Vet and CSS fuzz independently; do not block further work on CI.

## Implementation plan
1. Archive this plan before implementation.
2. Add a focused live boundary insertion/removal regression.
3. Update master plan and roadmap.
4. Record CI results when available.

## Progress
- [x] Plan archived before implementation.
- [ ] Add and run boundary insertion/removal regression.
- [ ] Record exact-head Go Test/Vet and CSS fuzz.
