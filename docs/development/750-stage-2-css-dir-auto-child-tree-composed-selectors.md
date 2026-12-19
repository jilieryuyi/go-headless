# Stage 750 — CSS `:dir(auto)` child-tree mutation with composed selectors

**Status: IMPLEMENTED — Go Test/Vet passed; CSS fuzz in progress**

## Context
Stages 748–749 cover text-node and nested-element child-tree mutations. Stage 750 combines those live structural changes with selector composition so matching is verified through the actual :is(), :not(), :has(), and filtered :nth-child() paths.

## Acceptance criteria
- [x] Appending RTL text to a neutral `dir=auto` element updates direct and inherited `:dir()` matching.
- [x] Verify `:is()` and `:not()` on the mutated element.
- [x] Verify ancestor `:has()` sees the updated child match.
- [x] Verify filtered `:nth-child(... of ...)` order changes as the mutated element enters/leaves the matching set.
- [x] Removing the RTL text restores neutral LTR matching and filtered sibling order.
- [ ] Keep regression in root `css_test.go`; modify production code only for a reproduced defect.
- [ ] Run and record Go Test/Vet and CSS fuzz independently; never block later development on CI.

## Implementation plan
1. Archive this plan before code changes.
2. Add one focused composed-selector regression for structural mutation.
3. Update master plan and roadmap immediately after implementation.
4. Record exact-head CI results when available, then continue with next stage.

## Progress
- [x] Plan archived before implementation.
- [x] Add composed-selector child-tree mutation regression in commit `308babea67ce728902c5a76300d50c2457dff1ca`.
- [x] Go Test/Vet [50496463437](https://github.com/jilieryuyi/go-headless/actions/runs/50496463437) passed on Ubuntu/macOS/Windows.
- [ ] CSS fuzz [50496463392](https://github.com/jilieryuyi/go-headless/actions/runs/50496463392) in progress.
