# Stage 122 — Reuse the `:has()` candidate traversal stack

## Plan

- Inspect repeated candidate-region traversal in `matchesCSSHas`.
- Reuse a single explicit DFS stack across descendant and following-sibling regions.
- Preserve traversal order, early exit, and deep-tree safety.
- Add a regression spanning multiple general-sibling subtrees.
- Keep CSS tests together in root `css_test.go`.

## Implementation

- Moved the traversal stack allocation outside the subtree visitor closure.
- Reset the stack length before each region while retaining its backing storage.
- Added `TestCSSHasReusesTraversalStackAcrossGeneralSiblingRegions` to root `css_test.go`.

## Verification

- Implementation commit: `907902f3495cc20278588c9f0db8ba2892abd76c`.
- Regression test commit: `1dc37365dd10933e86e771fe2e18cc1de5cc5687`.
- Exact-head CI verification: pending.
- No local Go test run is claimed.

## Constraints

- Candidate order remains depth-first, in document order.
- The stack is empty at the start of every independent region.
- Early match termination remains unchanged.
