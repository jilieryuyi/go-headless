# Stage 1556 — nested empty wrapper preserves multi-child clip edge extrema

## Goal

Verify that an ordinary empty block wrapper can continue an empty margin-collapse chain around a multi-child `overflow:clip` without allowing internal sibling margins to escape through either external edge.

## Changes

- Added `TestLayoutNestedEmptyWrapperPreservesThreeChildClipOuterEdges` to the existing `layout_test.go`.
- The wrapper has authored margins +13px/-17px and contains a clip with three empty visible block children.
- The clip's first/last child edge margins are -11px and -23px; deliberately larger interior sibling margins (+100px, +90px, -130px, +80px) must remain internal.
- Asserts wrapper top extrema (+13px,-11px), bottom extrema (+6px,-23px), and combined through-strut (+13px,-23px).
- Includes nested `display:contents`, hidden siblings with extreme margins, and wrapper/clip LayoutBox-to-source-node identity checks.
- No production change and no new test file.

## Status

Regression test committed directly to `main` in `8a0a47e3b126077087b0937dc9627b86643dd8bf`. Focused and full local validation pending. CI ignored.

## Validation

```sh
go test ./... -run '^TestLayoutNestedEmptyWrapperPreservesThreeChildClipOuterEdges$' -count=1 -v
go test ./... -count=1 -v -timeout 10s
```
