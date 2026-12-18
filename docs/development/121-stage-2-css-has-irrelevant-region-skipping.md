# Stage 121 — Skip irrelevant `:has()` candidate regions

## Plan

- Use the branch partitions introduced in Stage 120 to decide which candidate regions can contain matches.
- Skip the anchor's descendant subtree when there are no descendant/child-relative branches.
- Skip following-sibling subtrees when there are no sibling-relative branches.
- Preserve the existing adjacent-sibling bound and general-sibling traversal behavior.
- Add focused positive and negative regressions for descendant-only and sibling-only selector lists.
- Keep CSS regression tests together in root `css_test.go`.

## Implementation

- Guarded descendant traversal with the presence of descendant/child branches.
- Guarded following-sibling traversal with the presence of sibling branches.
- Added `TestCSSHasSkipsIrrelevantCandidateRegions` to root `css_test.go`.

## Verification

- Implementation commit: `1fb30b8658b91e56057358b0cf079cd51511c03f`.
- Regression test commit: `69bcb547873dee53b83797b7a5958265c00f1e83`.
- Exact-head CI verification: pending.

## Constraints

- Preserve selector matching semantics.
- A descendant-only list must not inspect following siblings.
- A sibling-only list must not inspect the anchor's descendants.
- Keep adjacent (`+`) branches bounded to the immediate next sibling subtree.
