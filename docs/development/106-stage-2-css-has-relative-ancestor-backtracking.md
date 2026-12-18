# Stage 106 — Backtracking for nested relative-selector ancestors

## Goal

Make `:has()` relative-selector matching backtrack across descendant combinators when a nearer matching compound cannot satisfy an earlier combinator.

## Plan

1. Reproduce a selector where the nearest `.middle` is not a direct child of `.outer`, but an earlier `.middle` is.
2. Ensure the target remains a descendant of both candidates so the descendant combinator must consider the farther ancestor.
3. Implement backtracking for descendant and general-sibling paths while preserving direct-child and adjacent-sibling constraints.
4. Keep CSS regression tests in the root `css_test.go`.
5. Verify exact-head tests and vet on Ubuntu, macOS, and Windows.

## Changes

- Reworked relative-selector matching as a right-to-left recursive search.
- Added `TestCSSHasDescendantCombinatorBacktracksAcrossNestedCompounds`.

## Verification

- Pending exact-head GitHub Actions `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, macOS, and Windows.
