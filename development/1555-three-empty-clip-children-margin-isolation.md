# Stage 1555 — three empty overflow:clip children preserve outer margin extrema

## Goal

Extend the multi-child `overflow:clip` margin-isolation regression from two empty children to three, including nested `display:contents` wrappers and hidden siblings.

## Changes

- Added `TestLayoutOverflowClipThreeEmptyChildrenKeepInteriorMarginsInternal` to the existing `layout_test.go`.
- Covers three empty visible block children with deliberately dominant interior positive and negative margins.
- Verifies the clip's top edge remains (+5px,-11px), bottom edge (+6px,-23px), and combined outer-edge strut (+6px,-23px).
- Verifies hidden nodes with +700px/-700px margins are ignored and all three LayoutBoxes map to their source DOM nodes.
- No production change and no new test file.

## Status

Regression test committed directly to `main` in `9348fa6bc9e282019e17e7545827424e5dc99672`. Focused and full local validation pending. CI ignored.

## Validation

```sh
go test ./... -run '^TestLayoutOverflowClipThreeEmptyChildrenKeepInteriorMarginsInternal$' -count=1 -v
go test ./... -count=1 -v -timeout 10s
```
