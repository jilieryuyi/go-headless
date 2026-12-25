# Stage 120 — Preclassify `:has()` relative-selector branches

## Plan

- Partition parsed relative selectors by their leading combinator before candidate traversal.
- Keep descendant/child branches separate from adjacent/general-sibling branches.
- Determine once whether a general-sibling (`~`) branch requires scanning all following sibling subtrees.
- Preserve the rule that leading adjacent-sibling (`+`) branches are considered only in the immediate next sibling subtree.
- Add a combined regression covering descendant, adjacent-sibling, general-sibling, and negative candidate regions.
- Keep CSS regression tests together in root `css_test.go`.

## Implementation

- Preclassified relative selector branches once in `matchesCSSHas`, avoiding repeated leading-combinator classification for each candidate node.
- Reused the precomputed general-sibling flag to bound following-sibling traversal.
- Added `TestCSSHasPreclassifiedDescendantAndSiblingRegions` to root `css_test.go`.

## Verification

- Implementation commit: `caa1c13db79f592eede8d5ee6627e36a96f5ce5a`.
- Regression test commit: `acac343685dd1f55ad708a497eff85d03c8fd489`.
- Latest exact-head CI run for Stage 120: `50216359327`, commit `a379843808013fd98345bbb96c8d7711ec8c1cd4` (includes the Stage 120 implementation, regression, and documentation).
  - Ubuntu: `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` passed.
  - Windows: `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` passed.
  - macOS: job remains queued.

## Constraints

- Do not change relative-selector matching semantics.
- Do not evaluate sibling-relative branches in the anchor's descendant region.
- Do not evaluate descendant/child branches in following-sibling regions.
- Do not evaluate leading `+` branches in non-adjacent sibling subtrees.
