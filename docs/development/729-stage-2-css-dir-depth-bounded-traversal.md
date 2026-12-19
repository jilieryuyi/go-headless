# Stage 729 — Bound CSS `:dir(auto)` traversal memory by DOM depth

**Status: PLANNED**

## Context

Stage 728 removed recursion by using an explicit LIFO stack, but it pushes every child of a visited node at once. On a very wide element this makes auxiliary memory proportional to sibling count, even though depth-first traversal only needs to remember the next sibling at each ancestor. This stage changes the traversal to an explicit stack of parent frames, bounding auxiliary state by DOM depth while preserving preorder.

## Scope and acceptance criteria

- [ ] Replace the pending-node stack with traversal frames containing the parent node and its next unvisited child.
- [ ] Keep auxiliary traversal memory O(depth), not O(width).
- [ ] Preserve preorder/document order and return on the first strong bidi character.
- [ ] Preserve root-vs-descendant behavior, HTML subtree exclusions, valid descendant `dir` boundaries, and foreign namespace traversal.
- [ ] Add a wide-sibling regression in root `css_test.go` (at least 30,000 siblings) proving the earliest strong character wins.
- [ ] Retain the existing 12,000-level deep-tree regression.
- [ ] Keep CSS implementation and tests in `css.go` and `css_test.go`.
- [ ] Track exact-head Go Test/Vet and CSS fuzz separately; CI failures/delays must not stop subsequent work.

## Implementation plan

1. Archive this plan before changing implementation.
2. Implement iterative parent frames, advancing one child at a time and pushing a frame only when descending.
3. Add a 30,000-sibling ordering regression and retain all prior directionality boundary tests.
4. Verify current CI state for Stage 727/728, then exact-head CI for Stage 729.
5. Update the master plan, roadmap, and this stage record.

## Progress

- [x] Stage plan archived before implementation.
- [ ] Implement depth-bounded traversal frames and colocated regression.
- [ ] Verify exact-head CI and update validation status.
