# Stage 752 — CSS `:dir(auto)` live insertion/removal of excluded HTML subtrees

**Status: IMPLEMENTED — verification pending**

## Context
Stage 751 covers valid/invalid `dir` scan boundaries. The automatic directionality scan also excludes descendant `bdi`, `script`, `style`, and `textarea` elements. This increment verifies these exclusions remain correct when such subtrees are dynamically inserted and removed.

## Acceptance criteria
- [x] Dynamically insert each excluded element before an LTR strong text node; its RTL text must not change the ancestor's LTR direction.
- [x] Verify inserted `bdi` resolves its own direction to RTL while remaining excluded from the ancestor scan.
- [x] Remove each inserted subtree and verify the ancestor remains LTR.
- [ ] Keep regression in root `css_test.go`; modify production code only for a reproduced defect.
- [ ] Track Go Test/Vet and CSS fuzz independently; CI failures/delays do not stop further work.

## Implementation plan
1. Archive this plan before implementation.
2. Add a table-driven DOM mutation regression for the four excluded element types.
3. Update master plan and roadmap.
4. Record exact-head CI results when available.

## Progress
- [x] Plan archived before implementation.
- [x] Add table-driven excluded-subtree mutation regression in commit `870bc5396f2ec378554c62863312fcd94d9639fb`.
- [x] Go Test/Vet [50496792196](https://github.com/jilieryuyi/go-headless/actions/runs/50496792196) passed on macOS, Ubuntu, and Windows; CSS fuzz [50496792192](https://github.com/jilieryuyi/go-headless/actions/runs/50496792192) passed.
