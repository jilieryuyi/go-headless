# Stage 108 — Keep `:has()` descendant matching inside its anchor

## Goal

Prevent a relative selector's descendant combinator from satisfying an earlier compound with an ancestor outside the element whose `:has()` pseudo-class is being evaluated.

## Plan

1. Reproduce a card nested inside an `.outer` ancestor, with `.target` inside the card.
2. Verify `.card:has(.outer .target)` does not match by borrowing the outer ancestor above the card.
3. Stop the descendant-combinator ancestor search as soon as it reaches the relative-selector anchor.
4. Preserve valid direct-anchor descendant matching and existing multi-compound backtracking behavior.
5. Keep the regression in root `css_test.go` and verify tests/vet on Ubuntu, macOS, and Windows.

## Changes

- Updated `matchesCSSRelativeSelector` so descendant matching returns at the anchor boundary instead of continuing into ancestors outside the `:has()` subject.
- Added `TestCSSHasDescendantCombinatorDoesNotEscapeAnchor`, asserting that the external `.outer` ancestor cannot satisfy the relative selector.

## Verification

- Implementation commit: `733e8303a4b36c883f0531a8fcd1abc6eeb8cbbd`.
- Regression-test commit: `8c4e3b55dc3739c392d8ce183e6703aae1194d92`.
- Exact-head three-platform tests and vet: pending.

## Constraints

- CSS tests remain consolidated in root `css_test.go`.
- The change only tightens the anchor boundary for descendant combinators; child and sibling combinators retain their existing matching rules.
