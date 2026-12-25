# Stage 757 — CSS `:dir(auto)` live sibling reorder and first-strong precedence

**Status: IMPLEMENTED — verification pending**

## Context
Stages 748–756 cover text/subtree insertion, removal, boundary changes, and reparenting. This increment isolates child-order changes without changing text content: automatic directionality must follow the first strong character in the current DOM tree order after siblings are reordered or moved.

## Acceptance criteria
- [ ] Parse a `dir=auto` container with an RTL-first child and an LTR-second child; verify initial RTL direction.
- [x] Reorder the existing LTR child before the RTL child with DOM insertion; verify the container changes to LTR.
- [x] Reorder the RTL child before the LTR child; verify the container changes back to RTL.
- [x] Insert a neutral sibling before both candidates; verify it does not affect first-strong precedence.
- [x] Move the first strong child into a nested subtree with valid `dir=ltr`; verify it is excluded from the ancestor scan and the next eligible sibling determines direction.
- [x] Change the nested boundary dir to invalid; verify its text participates again and first-strong precedence follows current tree order.
- [x] Verify `:dir()`, `:is()`, `:not()`, and ancestor `:has()` after order/boundary mutations.
- [ ] Keep tests in root `css_test.go`; modify production code only for a reproduced mismatch.
- [ ] Track Go Test/Vet and CSS fuzz independently; CI failure/delay must not stop later stages.

## Implementation plan
1. Archive this plan before code changes.
2. Add one focused sibling reorder regression using existing DOM nodes.
3. Update master plan and roadmap.
4. Record exact-head Go Test/Vet and CSS fuzz when available.

## Progress
- [x] Plan archived before implementation.
- [x] Add sibling reorder / first-strong precedence regression in test commit `d8c3d76eb1b1011b939ac9d70013c0a430e59b35`.
- [ ] Go Test/Vet [50497948783](https://github.com/jilieryuyi/go-headless/actions/runs/50497948783) queued; CSS fuzz [50497948704](https://github.com/jilieryuyi/go-headless/actions/runs/50497948704) queued.
