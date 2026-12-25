# Stage 1554 — pairwise sibling margin collapse in multi-child overflow:clip

## Goal

Verify that a multi-child `overflow:clip` container preserves independent adjoining margin struts for each consecutive visible block sibling pair after nested `display:contents` flattening.

## Changes

- Added `TestLayoutOverflowClipThreeChildSiblingMarginsRemainPairwise` to the existing `layout_test.go`.
- Covers three non-empty visible blocks separated by hidden nodes inside nested `display:contents` wrappers.
- Verifies the first pair collapses +25px/-12px to a 13px gap.
- Verifies the second pair collapses +40px/-5px to a 35px gap, without leaking margins from the earlier sibling pair.
- Verifies the clip content height is 78px and each promoted LayoutBox maps to its source DOM node.
- No production change and no new test file.

## Status

Regression test committed directly to `main` in `c63c0275146aaa749cfd1fbff11a20e08fe9e236`. Focused and full local validation pending. CI ignored.

## Validation

```sh
go test ./... -run '^TestLayoutOverflowClipThreeChildSiblingMarginsRemainPairwise$' -count=1 -v
go test ./... -count=1 -v -timeout 10s
```
