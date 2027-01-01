# Stage 111 — Restrict `:has()` candidate traversal to relative regions

## Goal

Avoid scanning unrelated parts of the document for every `:has()` evaluation while preserving relative-selector behavior for descendants and following siblings.

## Plan

1. Inspect the first relative combinator to determine the valid candidate region.
2. Search descendants for descendant/child-relative selectors.
3. Search the next sibling subtree for `+`, and subsequent sibling subtrees for `~`.
4. Stop traversal as soon as a candidate satisfies the relative selector.
5. Add regression coverage for following-sibling matches and unrelated outside branches.

## Changes

- Added `nextElementSibling`.
- Reworked `matchesCSSHas` to traverse only the anchor's descendant subtree or the relevant following-sibling subtrees.
- Removed the document-wide candidate slice allocation and retain early exit on the first successful match.
- Added `TestCSSHasSearchesOnlyRelativeCandidateRegions` in root `css_test.go`.

## Verification

- Implementation commit: `0c81f0b7961f6785f8d63baca1aa6347db652ddf`.
- Regression-test commit: `e678a1cb5a889f0f6e7abaf72c15c29b9d4170cd`.
- Sibling helper commit: `294b92a3a8ade805597e0b8ecb4e98d58297cf15`.
- Three-platform exact-head tests and vet: pending.

## Constraints

- Preserve matching semantics for relative descendant, child, adjacent-sibling, and general-sibling selectors.
- Keep CSS regression tests in root `css_test.go`.
