# Stage 112 — Share candidate traversal across `:has()` selector lists

## Goal

Avoid traversing the same descendant or following-sibling regions once per selector branch when a `:has()` argument contains a selector list.

## Plan

1. Keep descendant/child-relative selectors separate from sibling-relative selectors.
2. Traverse the anchor's descendant subtree once and test all descendant-region branches against each candidate.
3. Traverse following sibling subtrees once and test all sibling-region branches against each candidate.
4. Preserve early exit when any selector branch matches.
5. Add mixed-branch regression cases in root `css_test.go`.

## Changes

- Refactored `matchesCSSHas` to share one descendant traversal across all descendant/child branches and one pass over following sibling subtrees across all sibling branches.
- Retained `matchesCSSRelativeSelector` as the source of truth for combinator matching and anchor-boundary checks.
- Added `TestCSSHasSelectorListSharesCandidateTraversal` for multiple branches, mixed combinators, positive matches, and negative matches.

## Verification

- Traversal refactor commit: `7596e94487c857d2b54c63091e9bf8e4e991102c`.
- Regression-test commit: `0fb967f47d31e92b95dfc9aff233dd953fdcc09d`.
- Exact-head three-platform tests and vet: pending.

## Constraints

- This is a traversal optimization; selector semantics must remain unchanged.
- CSS regression tests remain consolidated in root `css_test.go`.
