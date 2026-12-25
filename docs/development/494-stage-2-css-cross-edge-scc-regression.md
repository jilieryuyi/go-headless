# Stage 494 — Pin a minimal cross-edge strongly connected component regression

## Goal

Preserve a small, readable regression for the exact graph shape that exposed the previous DFS defect: one branch closes a cycle first, then another branch reaches an already-completed vertex but is itself part of the same strongly connected component.

## Planned changes

- Add a three-node cycle graph where A references B and C, B references A, and C references B.
- Assert all three nodes are cyclic and an incoming acyclic predecessor is not.
- Keep the regression beside `css.go` in root `css_test.go`.
- Verify the test on the post-fix CI head; do not wait for unrelated CI failures before continuing.

## Progress

- [x] Confirmed the defect with the exhaustive four-node reachability oracle and replaced the detector with iterative Kosaraju SCC decomposition in Stage 492.
- [x] Added `TestCSSCustomPropertyCycleGraphIncludesCrossEdgeReachableMembers` to root `css_test.go`; repeats the minimal graph to exercise varying map traversal roots.
- [x] Recorded exact-head Go [50433573000](https://github.com/jilieryuyi/go-headless/actions/runs/50433573000) and CSS Fuzz [50433573005](https://github.com/jilieryuyi/go-headless/actions/runs/50433573005); Latest exact-head Go [50433666719](https://github.com/jilieryuyi/go-headless/actions/runs/50433666719) and CSS Fuzz [50433666683](https://github.com/jilieryuyi/go-headless/actions/runs/50433666683) are queued/running; final test/vet and fuzz conclusions are pending.

## Status

PLANNED.
