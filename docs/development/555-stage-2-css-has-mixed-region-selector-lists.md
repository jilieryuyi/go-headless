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
- [x] Added `TestCSSHasMixedRegionSelectorListOrder` to compare direct-child and following-sibling descendant branches in both orders.
- [x] Added negative controls for a missing child branch and a sibling subtree containing only a wrong-namespace target.
- [x] No production-code defect demonstrated; existing region traversal is retained.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go and CSS Fuzz runs.
- [ ] Continue Stage 556 regardless of CI queue/failure.

## Acceptance
- Reordering branches does not change `:has()` truth values.
- A matching branch in either candidate region remains discoverable.
- Wrong-namespace sibling descendants do not satisfy namespace-qualified branches.

## Status
IMPLEMENTED; VALIDATION PENDING.

## CI snapshot

- CSS relative-selector Fuzz run [50447398736](https://github.com/jilieryuyi/go-headless/actions/runs/50447398736), on test commit `7bb442dfecda2e8b8da991c2f56ce031bb0dc4bc`: **in progress**.
- Go run [50447398759](https://github.com/jilieryuyi/go-headless/actions/runs/50447398759), same test commit: **queued**.
- Latest documentation commit `352d9f3c816ed25f450f2a2d59777192673954b2` has Go run [50447448761](https://github.com/jilieryuyi/go-headless/actions/runs/50447448761): **queued**.
- Stage validation remains pending.
