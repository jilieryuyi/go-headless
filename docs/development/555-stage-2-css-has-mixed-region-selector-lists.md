# Stage 555 — Mixed-region :has() selector-list evaluation order

## Goal
Verify selector-list branches in `:has()` are evaluated consistently when they target different candidate regions (descendants versus following siblings), independent of branch order.

## Scope
- Cover a selector list combining a direct-child branch and a following-sibling descendant branch.
- Repeat the same branches in reverse order and require identical matching results.
- Include a negative case where the sibling subtree has the wrong namespace and the child branch is absent.
- Keep all CSS regressions in root `css_test.go`; change production code only if tests demonstrate a defect.

## Progress
- [x] Inspected `matchesCSSHas` region classification and confirmed descendant and sibling candidate regions are traversed separately.
- [ ] Add branch-order invariance tests spanning direct-child and following-sibling descendant regions.
- [ ] Add negative namespace and absent-branch controls.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go and CSS Fuzz runs.
- [ ] Continue Stage 556 regardless of CI queue/failure.

## Acceptance
- Reordering branches does not change `:has()` truth values.
- A matching branch in either candidate region remains discoverable.
- Wrong-namespace sibling descendants do not satisfy namespace-qualified branches.

## Status
PLANNED.
