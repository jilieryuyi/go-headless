# Stage 1564 — nested wrapper preserves pairwise clip sibling margins

Date: 2026-12-23  
Branch: `main`

## Goal

Extend pairwise sibling-margin coverage from a direct `overflow:clip` parent to the same sequence nested inside an ordinary empty wrapper.

## Regression

Added `TestLayoutNestedEmptyWrapperPreservesThreeChildClipSiblingGaps` to the existing root `layout_test.go`.

The fixture includes:
- A flow-root parent, an ordinary empty wrapper, and a nested `overflow:clip`.
- Three visible 10px block children flattened through two levels of `display:contents`.
- Hidden nodes interleaved before, between, and after visible children, with extreme margins.
- Mixed-sign adjacent margins designed to produce independent sibling gaps.

Assertions:
- The flattened layout boxes map to the wrapper, clip, and three source DOM nodes.
- First-to-second sibling gap is 13px (`+25/-12`).
- Second-to-third sibling gap is 35px (`+40/-5`), independent of the preceding sibling boundary.
- Clip content height and wrapper content height are both 78px.

No production code was changed and no new test file was added.

## Commits

- Test: `12a3d18621fe26bde6347a90a421da294c148b94`.
- Plan: `3f82e51d236cde040708ef01b93a735ff23d7763`.
- Roadmap: `a867910026fa1daee93b3470e907ba06996cba60`.

## Status

- [x] Regression authored and committed directly to `main`.
- [x] Existing test file reused.
- [x] Development plan and roadmap updated.
- [ ] Focused and related test execution.
- [ ] Full local `go test ./... -count=1 -v -timeout 10s`.
- [ ] Local `go vet ./...`.
- [x] CI ignored by instruction.

**Local validation pending.** No test or vet success is claimed.
