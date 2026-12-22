# Stage 1553 — hidden-node transparency in multi-child overflow:clip geometry

## Goal

Verify that `display:none` descendants nested before, between, and after visible children do not alter the actual sibling geometry inside an `overflow:clip` box after `display:contents` flattening.

## Changes

- Added `TestLayoutOverflowClipMultipleChildrenIgnoreHiddenContentsGeometry` to the existing `layout_test.go`.
- Covered hidden nodes before, between, and after two visible block children through nested `display:contents` wrappers.
- Verified exact source-node/LayoutBox identity for both visible children.
- Verified the visible sibling gap remains 13px from the adjoining +25px/-12px margins; hidden +900px/-800px margins do not participate.
- Verified the clip content height remains 33px.
- No production changes and no new test file.

## Status

Regression test committed on `main` in `c9e58890b429cf3a8965bba1aeaf4102e93d3e47`; nil-safe source-node lookup and gofmt-style formatting hardened in `5b92c00f910847859f051b289a844d863b777d5f`. Focused and full local validation pending. CI ignored.

## Validation

```sh
go test ./... -run '^TestLayoutOverflowClipMultipleChildrenIgnoreHiddenContentsGeometry$' -count=1 -v
go test ./... -count=1 -v -timeout 10s
```
