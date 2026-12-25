# Stage 751 — CSS `:dir(auto)` live insertion/removal of directionality boundaries

**Status: IMPLEMENTED — verification pending**

## Context
Stages 748–750 verify dynamic content and composed-selector updates. This increment verifies that inserting/removing a subtree with a valid `dir` value changes the ancestor's first-strong scan boundary immediately, while invalid values do not create a boundary.

## Acceptance criteria
- [ ] Appending RTL content to a neutral `dir=auto` ancestor makes it RTL.
- [x] Apply valid `dir=ltr` to the inserted subtree; verify it is excluded from the ancestor scan and the ancestor returns to neutral LTR.
- [x] Change that subtree's dir value to invalid; verify its RTL text participates in the ancestor scan.
- [x] Restore a valid boundary and remove it; verify ancestor direction recalculates to neutral LTR after removal.
- [x] Verify inherited descendant `:dir()` and composed `:has()` match state at each transition.
- [ ] Keep regression in root `css_test.go`; production changes only for a reproduced mismatch.
- [ ] Track Go Test/Vet and CSS fuzz independently; do not block further work on CI.

## Implementation plan
1. Archive this plan before implementation.
2. Add a focused live boundary insertion/removal regression.
3. Update master plan and roadmap.
4. Record CI results when available.

## Progress
- [x] Plan archived before implementation.
- [x] Add boundary insertion/removal regression in test commit `06ede5c07728f33e6506d782c584ca9cd251df01`.
- [x] Go Test/Vet [50496609537](https://github.com/jilieryuyi/go-headless/actions/runs/50496609537) passed on macOS, Ubuntu, and Windows; CSS fuzz [50496609496](https://github.com/jilieryuyi/go-headless/actions/runs/50496609496) passed.
