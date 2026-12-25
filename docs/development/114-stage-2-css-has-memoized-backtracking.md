# Stage 114 — Memoize `:has()` relative-selector backtracking

## Goal

Avoid repeating the same relative-selector match state when descendant and sibling combinators create overlapping backtracking paths.

## Plan

1. Identify the relative matcher state by candidate node and selector compound index.
2. Cache completed true/false results for each state during one relative-selector match.
3. Preserve the anchor boundary and the existing combinator traversal order.
4. Add mixed descendant, child, and general-sibling regression coverage in root `css_test.go`.

## Changes

- Added per-match memoization to `matchesCSSRelativeSelector`, keyed by DOM node pointer and selector-part index.
- Cached both successful and unsuccessful states, preventing repeated evaluation of overlapping backtracking subproblems.
- Kept memoization local to one selector/candidate match so results cannot leak across DOM mutations or selector branches.
- Added `TestCSSHasMemoizedBacktrackingAcrossMixedCombinators` with positive and negative fixtures.

## Verification

- Memoized matcher implementation: `9fa1053f73226bfb95b6331774214407d1aed136`.
- Initial regression test: `a51cb9afed6ee6acdd643104b2e1a1c6041756b3`.
- Corrected negative fixture: `ea373d6d29480b78a96829a4ca96d0e8f112c8d0`.
- Exact-head three-platform tests and vet: pending.

## Constraints

- The memo table is scoped to a single `matchesCSSRelativeSelector` call.
- The anchor boundary and selector combinator semantics must remain unchanged.
- CSS regression tests remain consolidated in root `css_test.go`.
