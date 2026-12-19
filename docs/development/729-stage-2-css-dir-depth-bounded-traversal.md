# Stage 729 — Bound CSS `:dir(auto)` traversal memory by DOM depth

**Status: COMPLETE — Go Test/Vet and CSS fuzz passed**

## Context

Stage 728 removed recursion by using an explicit LIFO stack, but it pushes every child of a visited node at once. On a very wide element this makes auxiliary memory proportional to sibling count, even though depth-first traversal only needs to remember the next sibling at each ancestor. This stage changes the traversal to an explicit stack of parent frames, bounding auxiliary state by DOM depth while preserving preorder.

## Scope and acceptance criteria

- [x] Replace the pending-node stack with traversal frames containing the next unvisited child at each depth in `css.go` (commit `8ebb9ed8f6cf1352b7224d903ba68e5409339aa3`).
- [x] Keep auxiliary traversal memory O(depth), not O(width).
- [x] Preserve preorder/document order and return on the first strong bidi character.
- [x] Preserve root-vs-descendant behavior, HTML subtree exclusions, valid descendant `dir` boundaries, and foreign namespace traversal.
- [x] Add a 30,000-sibling ordering regression in root `css_test.go` (commit `d6b42eb1b35b0aeee8a01f4b23017c8b78ee21b1`).
- [x] Retain the existing 12,000-level deep-tree regression.
- [x] Keep CSS implementation and tests in `css.go` and `css_test.go`.
- [x] Exact-head Go Test/Vet [50490310121](https://github.com/jilieryuyi/go-headless/actions/runs/50490310121) passed.
- [ ] CSS fuzz [50490310103](https://github.com/jilieryuyi/go-headless/actions/runs/50490310103) remains in progress.

## Implementation plan

1. Archive this plan before changing implementation.
2. Implement iterative parent frames, advancing one child at a time and pushing a frame only when descending.
3. Add a 30,000-sibling ordering regression and retain all prior directionality boundary tests.
4. Verify current CI state for Stage 727/728, then exact-head CI for Stage 729.
5. Update the master plan, roadmap, and this stage record.

## Progress

- [x] Stage plan archived before implementation.
- [x] Implement depth-bounded traversal frames in `css.go` (commit `8ebb9ed8f6cf1352b7224d903ba68e5409339aa3`) and add the wide-tree regression in root `css_test.go` (commit `d6b42eb1b35b0aeee8a01f4b23017c8b78ee21b1`).
- [ ] Verify exact-head CI and update validation status.


## Validation checkpoint
- [x] Go Test/Vet [50490310121](https://github.com/jilieryuyi/go-headless/actions/runs/50490310121) passed on all three platforms.
- [ ] CSS fuzz [50490310103](https://github.com/jilieryuyi/go-headless/actions/runs/50490310103) remains in progress.


## Validation closure
- [x] Go Test/Vet [50490310121](https://github.com/jilieryuyi/go-headless/actions/runs/50490310121) passed on all three platforms.
- [x] CSS fuzz [50490310103](https://github.com/jilieryuyi/go-headless/actions/runs/50490310103) passed all configured fuzz steps.
